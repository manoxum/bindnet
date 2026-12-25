// Package mobileapp entrega o APK do Bindnet que vem na imagem do backend
// (services/backend/mobileapp, gerado por services/android/release.sh) e diz
// ao painel por que enderecos um celular o pode descarregar.
package mobileapp

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing"
)

const (
	fileName = "bindnet.apk"
	// publicPath e o caminho no canal direto (IP) e no gateway; os sites
	// gerados por meshtunnel levam-no a rota sem sessao do backend.
	publicPath = "/_bindnet/app/" + fileName
	routePath  = "/api/mesh/app/" + fileName
	// portalURL resolve para quem usa o Wi-Fi ou o DNS deste Bindnet. HTTP
	// de proposito: o celular ainda pode nao confiar na CA local.
	portalURL = "http://bindnet.local.com" + routePath
)

// Channel e um endereco por onde o celular pode descarregar o app.
type Channel struct {
	Kind  string `json:"kind"` // gateway | lan | portal
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Info e o que o painel mostra; Available falso = imagem sem APK.
type Info struct {
	Available bool      `json:"available"`
	Version   string    `json:"version"`
	Size      int64     `json:"size"`
	Channels  []Channel `json:"channels"`
}

// inviter devolve os canais deste no (pairing.Service).
type inviter interface {
	Invite(ctx context.Context) (pairing.Invite, error)
}

type service struct {
	dir   string
	nodes inviter
}

// RegisterRoutes regista a consulta do painel (com sessao) e a descarga, sem
// sessao: quem le o QR ainda nao tem app nem conta, e o APK nao tem segredos.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, nodes inviter, dir string) {
	s := &service{dir: dir, nodes: nodes}
	mux.HandleFunc("GET /api/mesh/mobile-app", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		info, err := s.info(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(info)
	}))
	mux.HandleFunc("GET "+routePath, s.download)
}

func (s *service) info(ctx context.Context) (Info, error) {
	info := Info{Channels: []Channel{}}
	stat, err := os.Stat(filepath.Join(s.dir, fileName))
	if err != nil {
		return info, nil
	}
	invite, err := s.nodes.Invite(ctx)
	if err != nil {
		return info, err
	}
	info.Available, info.Size, info.Version = true, stat.Size(), s.version()
	info.Channels = channels(invite)
	return info, nil
}

func (s *service) version() string {
	data, _ := os.ReadFile(filepath.Join(s.dir, "version"))
	return strings.TrimSpace(string(data))
}

// channels poe primeiro o gateway, o unico que serve em qualquer rede.
func channels(invite pairing.Invite) []Channel {
	list := []Channel{}
	if invite.Gateway != "" {
		list = append(list, Channel{"gateway", "Internet", strings.TrimRight(invite.Gateway, "/") + publicPath})
	}
	for _, address := range invite.Channels {
		host, _, err := net.SplitHostPort(address)
		if ip := net.ParseIP(host); err == nil && ip != nil && ip.To4() != nil {
			list = append(list, Channel{"lan", host, "http://" + host + publicPath})
		}
	}
	return append(list, Channel{"portal", "Wi-Fi do Bindnet", portalURL})
}

func (s *service) download(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open(filepath.Join(s.dir, fileName))
	if err != nil {
		http.Error(w, "este Bindnet não traz o app Android", http.StatusNotFound)
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "app indisponível", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, fileName, stat.ModTime(), file)
}
