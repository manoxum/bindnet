package files

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/platform/requestip"
)

// registerRelayRoutes: partilha por relay do browser (painel, com sessao) e o
// link publico `/api/files/r/<token>` que descarrega sem login.
func registerRelayRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service, aud *audit.Client, admin *auth.Administrator) {
	mux.HandleFunc("GET /api/files/relay/events", session(func(w http.ResponseWriter, r *http.Request) {
		relayEvents(w, r, svc)
	}))
	mux.HandleFunc("GET /api/files/relay/shares", session(func(w http.ResponseWriter, r *http.Request) {
		list := svc.relay.List()
		for i := range list {
			list[i].PublicURL = svc.publicURL(r.Context(), "r/"+list[i].Token, list[i].PublicLink)
		}
		respond(w, list, nil)
	}))
	mux.HandleFunc("POST /api/files/relay/shares/{id}/public", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if req.Enabled && svc.gatewayURL(r.Context()) == "" {
			http.Error(w, "configure primeiro o gateway da malha (link Pangolin) em Bindnets", http.StatusConflict)
			return
		}
		if !svc.relay.SetPublic(r.PathValue("id"), req.Enabled) {
			http.NotFound(w, r)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "file_relay_public_link_set", username, map[string]any{"id": r.PathValue("id"), "enabled": req.Enabled})
		respond(w, map[string]bool{"enabled": req.Enabled}, nil)
	}))
	mux.HandleFunc("POST /api/files/relay/shares", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ClientID string `json:"clientId"`
			// ID e Token: so para retomar uma partilha guardada pelo browser.
			ID      string       `json:"id"`
			Token   string       `json:"token"`
			Name    string       `json:"name"`
			Kind    string       `json:"kind"`
			Entries []relayEntry `json:"entries"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		share, err := svc.relay.RegisterRestore(req.ClientID, req.ID, req.Token, req.Name, req.Kind, req.Entries)
		restored := req.ID != ""
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, errRelayClaimed):
			status = http.StatusConflict
		case errors.Is(err, errRelayGone):
			status = http.StatusGone
		}
		if err == nil && !restored {
			username, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "file_relay_shared", username, map[string]any{"name": share.Name, "kind": share.Kind, "items": share.Items, "size": share.SizeBytes})
			svc.logHistory(historyRow{Direction: "sent", Kind: share.Kind, Name: share.Name, Size: share.SizeBytes, Items: share.Items, Status: "shared"})
		}
		respondStatus(w, share, err, status)
	}))
	mux.HandleFunc("DELETE /api/files/relay/shares/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		if !svc.relay.Remove(r.PathValue("id")) {
			http.NotFound(w, r)
			return
		}
		respond(w, map[string]string{"id": r.PathValue("id")}, nil)
	}))
	mux.HandleFunc("PUT /api/files/relay/transfers/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		t := svc.relay.transfer(r.PathValue("id"))
		if t == nil {
			http.Error(w, "transferencia terminada ou inexistente", http.StatusGone)
			return
		}
		offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
		if err != nil || offset < 0 {
			http.Error(w, "offset invalido", http.StatusBadRequest)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, relayMaxChunk))
		if err != nil || len(data) == 0 {
			http.Error(w, "bloco invalido", http.StatusBadRequest)
			return
		}
		if err := svc.relay.push(r.Context(), t, offset, data); err != nil {
			status := http.StatusGone
			if err.Error() == "offset inesperado" {
				status = http.StatusConflict
			}
			http.Error(w, err.Error(), status)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/files/history", session(func(w http.ResponseWriter, r *http.Request) {
		direction := r.URL.Query().Get("direction")
		if direction != "sent" && direction != "received" {
			http.Error(w, "direction deve ser sent ou received", http.StatusBadRequest)
			return
		}
		rows, err := svc.listHistory(r.Context(), direction, 200)
		respond(w, rows, err)
	}))
	mux.HandleFunc("DELETE /api/files/history", session(func(w http.ResponseWriter, r *http.Request) {
		direction := r.URL.Query().Get("direction")
		if direction != "sent" && direction != "received" {
			http.Error(w, "direction deve ser sent ou received", http.StatusBadRequest)
			return
		}
		_, err := svc.db.ExecContext(r.Context(), `DELETE FROM file_history WHERE direction = $1`, direction)
		respond(w, map[string]string{"direction": direction}, err)
	}))
	mux.HandleFunc("GET /api/files/r/{token}", relayLink(svc, false))
	// Com o nome no fim do caminho: se um intermediario perder o Content-Disposition,
	// o browser ainda guarda o ficheiro com o nome (e tipo) original, nao com o token.
	mux.HandleFunc("GET /api/files/r/{token}/{name...}", relayLink(svc, false))
	// Pelo gateway (Pangolin) so serve o que foi marcado como publico.
	mux.HandleFunc("GET /api/files/pub/r/{token}", relayLink(svc, true))
	mux.HandleFunc("GET /api/files/pub/r/{token}/{name...}", relayLink(svc, true))
}

// relayEvents e o canal SSE por onde o backend pede bytes a aba dona.
func relayEvents(w http.ResponseWriter, r *http.Request, svc *Service) {
	flusher, ok := w.(http.Flusher)
	clientID := r.URL.Query().Get("client")
	if !ok || len(clientID) < 8 || len(clientID) > 64 {
		http.Error(w, "cliente invalido", http.StatusBadRequest)
		return
	}
	ch, gen := svc.relay.Attach(clientID)
	defer svc.relay.Detach(clientID, gen)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, ": ligado\n\n")
	flusher.Flush()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case ev, open := <-ch:
			if !open {
				return
			}
			data, _ := json.Marshal(ev)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprint(w, ": ka\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// relayLink serve o link publico: pagina no browser, ficheiro (ou zip de uma
// pasta) para curl/wget e para `?download=1`.
func relayLink(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		share, found := RelayShare{}, false
		if tokenPattern.MatchString(token) {
			share, found = svc.relay.ByToken(token)
			if public && !share.PublicLink {
				found = false
			}
		}
		// ?status=1: estado do dispositivo que partilha (a pagina consulta-o para
		// mostrar «offline» e retomar sozinha quando ele voltar).
		if r.URL.Query().Get("status") != "" {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = fmt.Fprintf(w, `{"found":%t,"online":%t}`, found, found && svc.relay.Online(share.ID))
			return
		}
		if wantsHTML(r) {
			if !found {
				serveRelayPage(w, nil)
				return
			}
			serveRelayPage(w, &share)
			return
		}
		if !found {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		switch {
		case share.Kind == "folder" && q.Get("f") != "":
			idx, err := strconv.Atoi(q.Get("f"))
			if err != nil || idx < 0 || idx >= len(share.Entries) {
				http.NotFound(w, r)
				return
			}
			serveRelayEntry(w, r, svc, share, idx, share.Entries[idx].Path)
		case share.Kind == "folder":
			serveRelayZip(w, r, svc, share)
		default:
			serveRelayEntry(w, r, svc, share, 0, share.Name)
		}
	}
}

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

func serveRelayEntry(w http.ResponseWriter, r *http.Request, svc *Service, share RelayShare, idx int, name string) {
	entry := share.Entries[idx]
	start, end, partial := parseRange(r.Header.Get("Range"), entry.Size)
	display := cleanName(name)
	view := r.URL.Query().Get("view") != ""
	kind := previewKind(display)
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
		contentType, disposition = viewContentType(display, kind), "inline"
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
		relayFailure(w, errRelayOffline)
		return
	}
	remote := requestip.ClientIP(r)
	if end == start {
		w.WriteHeader(status)
		return
	}
	t, err := svc.relay.pull(share.ID, idx, start, end)
	if err != nil {
		relayFailure(w, err)
		return
	}
	defer svc.relay.finish(t)
	began := false
	written, err := svc.relay.stream(r.Context(), t, w, func() {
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
		svc.relay.countDownload(share.ID)
		svc.emit("📤 «"+display+"» descarregado", "Por "+remote+" ("+humanSize(written)+").", "/files#send")
	}
	svc.logHistory(historyRow{Direction: "sent", Kind: "file", Name: display, Size: entry.Size, Items: 1, Remote: remote, Bytes: written, Status: state})
}

func serveRelayZip(w http.ResponseWriter, r *http.Request, svc *Service, share RelayShare) {
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": share.Name + ".zip"}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Accel-Buffering", "no")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	if !svc.relay.Online(share.ID) {
		relayFailure(w, errRelayOffline)
		return
	}
	remote := requestip.ClientIP(r)
	w.WriteHeader(http.StatusOK)
	zw := zip.NewWriter(w)
	var written int64
	var failure error
	for i, e := range share.Entries {
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: e.Path, Method: zip.Store, Modified: share.CreatedAt})
		if err != nil {
			failure = err
			break
		}
		if e.Size == 0 {
			continue
		}
		t, err := svc.relay.pull(share.ID, i, 0, e.Size)
		if err != nil {
			failure = err
			break
		}
		n, err := svc.relay.stream(r.Context(), t, fw, nil)
		svc.relay.finish(t)
		written += n
		if err != nil {
			failure = err
			break
		}
	}
	state := "completed"
	if failure != nil {
		// Zip truncado: nao fechar o diretorio central para o cliente perceber a falha.
		state = "failed"
		log.Printf("[backend] ficheiros: relay da pasta %q falhou: %v", share.Name, failure)
	} else {
		failure = zw.Close()
		if failure != nil {
			state = "failed"
		} else {
			svc.relay.countDownload(share.ID)
			svc.emit("📤 Pasta «"+share.Name+"» descarregada", "Por "+remote+" ("+humanSize(written)+").", "/files#send")
		}
	}
	svc.logHistory(historyRow{Direction: "sent", Kind: "folder", Name: share.Name, Size: share.SizeBytes, Items: share.Items, Remote: remote, Bytes: written, Status: state})
}

func relayFailure(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch {
	case errors.Is(err, errRelayOffline):
		status = http.StatusServiceUnavailable
	case errors.Is(err, errRelayTimeout):
		status = http.StatusGatewayTimeout
	case errors.Is(err, context.Canceled):
		return
	}
	http.Error(w, err.Error(), status)
}
