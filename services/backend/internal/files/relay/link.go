package relay

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/pages"
	"bindnet/backend/internal/files/relay/hub"
	"bindnet/backend/internal/files/relay/viewer"
)

// relayLink serve o link publico: pagina no browser, ficheiro (ou zip de uma
// pasta) para curl/wget e para `?download=1`.
func relayLink(svc *Service, public bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		share, found := hub.Share{}, false
		if naming.TokenPattern.MatchString(token) {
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
		if pages.WantsHTML(r) {
			if !found {
				viewer.ServePage(w, nil)
				return
			}
			viewer.ServePage(w, &share)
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

func relayFailure(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch {
	case errors.Is(err, hub.ErrOffline):
		status = http.StatusServiceUnavailable
	case errors.Is(err, hub.ErrTimeout):
		status = http.StatusGatewayTimeout
	case errors.Is(err, context.Canceled):
		return
	}
	http.Error(w, err.Error(), status)
}
