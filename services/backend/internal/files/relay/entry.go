package relay

import (
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/relay/hub"
	"bindnet/backend/internal/files/relay/viewer"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/platform/requestip"
)

// parseRange le um unico intervalo "bytes=a-b"; qualquer outra forma serve o ficheiro inteiro.
func parseRange(header string, size int64) (start, end int64, partial bool) {
	spec, ok := strings.CutPrefix(strings.TrimSpace(header), "bytes=")
	if !ok || strings.Contains(spec, ",") {
		return 0, size, false
	}
	from, to, ok := strings.Cut(spec, "-")
	if !ok {
		return 0, size, false
	}
	if from == "" {
		n, err := strconv.ParseInt(to, 10, 64)
		if err != nil || n <= 0 {
			return 0, size, false
		}
		return max(size-n, 0), size, true
	}
	start, err := strconv.ParseInt(from, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, size, false
	}
	end = size
	if to != "" {
		last, err := strconv.ParseInt(to, 10, 64)
		if err != nil || last < start {
			return 0, size, false
		}
		end = min(last+1, size)
	}
	return start, end, true
}

func serveRelayEntry(w http.ResponseWriter, r *http.Request, svc *Service, share hub.Share, idx int, name string) {
	entry := share.Entries[idx]
	start, end, partial := parseRange(r.Header.Get("Range"), entry.Size)
	display := naming.CleanName(name)
	view := r.URL.Query().Get("view") != ""
	kind := viewer.PreviewKind(display)
	if view && kind == "" {
		http.Error(w, "sem pre-visualizacao para este tipo de ficheiro", http.StatusUnsupportedMediaType)
		return
	}
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(display)))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	disposition := "attachment"
	h := w.Header()
	if view {
		// Pre-visualizacao: tipo fixo pela extensao (texto sempre como text/plain,
		// nunca HTML) e, exceto no PDF, uma CSP que anula qualquer script do conteudo.
		contentType, disposition = viewer.ViewContentType(display, kind), "inline"
		if kind != "pdf" {
			h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; media-src 'self'; sandbox")
		}
	}
	h.Set("Content-Type", contentType)
	h.Set("Content-Length", strconv.FormatInt(end-start, 10))
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": display}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Accept-Ranges", "bytes")
	h.Set("X-Accel-Buffering", "no")
	if partial {
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end-1, entry.Size))
	}
	status := http.StatusOK
	if partial {
		status = http.StatusPartialContent
	}
	if r.Method == http.MethodHead {
		w.WriteHeader(status)
		return
	}
	if !svc.relay.Online(share.ID) {
		relayFailure(w, hub.ErrOffline)
		return
	}
	remote := requestip.ClientIP(r)
	if end == start {
		w.WriteHeader(status)
		return
	}
	t, err := svc.relay.Pull(share.ID, idx, start, end)
	if err != nil {
		relayFailure(w, err)
		return
	}
	defer svc.relay.Finish(t)
	began := false
	written, err := svc.relay.Stream(r.Context(), t, w, func() {
		began = true
		w.WriteHeader(status)
	})
	if err != nil && !began {
		for _, k := range []string{"Content-Length", "Content-Range", "Content-Disposition", "Accept-Ranges"} {
			h.Del(k)
		}
		relayFailure(w, err)
	}
	// A pre-visualizacao nao entra no historico nem conta como download (um
	// video gera um pedido por salto). Uma descarga completa conta; um Range
	// de retoma entra no historico sem contar.
	if view {
		return
	}
	state := "completed"
	if err != nil {
		state = "failed"
	} else if !partial {
		svc.relay.CountDownload(share.ID)
		svc.Emit("📤 «"+display+"» descarregado", "Por "+remote+" ("+naming.HumanSize(written)+").", "/files#send")
	}
	svc.LogHistory(storage.HistoryRow{Direction: "sent", Kind: "file", Name: display, Size: entry.Size, Items: 1, Remote: remote, Bytes: written, Status: state})
}
