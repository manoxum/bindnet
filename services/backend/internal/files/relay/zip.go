package relay

import (
	"archive/zip"
	"log"
	"mime"
	"net/http"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/relay/hub"
	"bindnet/backend/internal/files/storage"
	"bindnet/backend/internal/platform/requestip"
)

func serveRelayZip(w http.ResponseWriter, r *http.Request, svc *Service, share hub.Share) {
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
		relayFailure(w, hub.ErrOffline)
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
		t, err := svc.relay.Pull(share.ID, i, 0, e.Size)
		if err != nil {
			failure = err
			break
		}
		n, err := svc.relay.Stream(r.Context(), t, fw, nil)
		svc.relay.Finish(t)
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
			svc.relay.CountDownload(share.ID)
			svc.Emit("📤 Pasta «"+share.Name+"» descarregada", "Por "+remote+" ("+naming.HumanSize(written)+").", "/files#send")
		}
	}
	svc.LogHistory(storage.HistoryRow{Direction: "sent", Kind: "folder", Name: share.Name, Size: share.SizeBytes, Items: share.Items, Remote: remote, Bytes: written, Status: state})
}
