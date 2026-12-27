package hub

import (
	"errors"
	"path"
	"strings"
	"time"
)

// Relay: o ficheiro nunca e copiado para o Bindnet. Fica no dispositivo de
// quem partilha (a aba do painel guarda o File) e, quando alguem abre o link,
// o backend pede os bytes a essa aba e passa-os em fluxo (pipe) para quem
// descarrega, bloco a bloco, com contrapressao: a aba so envia o bloco
// seguinte depois de o anterior ter sido escrito no cliente.

const (
	relayMaxEntries   = 5000
	relayMaxShares    = 200
	MaxChunk          = 4 << 20
	relayChunkTimeout = 30 * time.Second
	// Os links ficam validos enquanto o dono nao os retirar; sem o painel aberto
	// esperam (503) e retomam quando um browser do dono volta a reclama-los.
	relayOfflineGrace = 7 * 24 * time.Hour
)

var (
	ErrOffline = errors.New("o dispositivo que partilha este ficheiro esta offline")
	ErrTimeout = errors.New("o dispositivo que partilha nao respondeu a tempo")
	// ErrClaimed: a partilha esta ativa noutra aba (esta tem de esperar).
	ErrClaimed = errors.New("esta partilha esta ativa noutra aba")
	// ErrGone: a partilha foi retirada de proposito; nao se restaura.
	ErrGone = errors.New("esta partilha foi retirada")
)

type Entry struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Share e uma partilha ativa (um ficheiro ou uma pasta) mantida em memoria.
type Share struct {
	ID        string `json:"id"`
	Token     string `json:"token"`
	Name      string `json:"name"`
	Kind      string `json:"kind"` // file | folder
	SizeBytes int64  `json:"sizeBytes"`
	Items     int    `json:"items"`
	ClientID  string `json:"clientId"`
	Downloads int    `json:"downloads"`
	Active    int    `json:"active"`
	Online    bool   `json:"online"`
	// PublicLink: tambem disponivel pelo link do gateway da malha (Pangolin);
	// PublicURL so existe com o gateway configurado.
	PublicLink bool      `json:"publicLink"`
	PublicURL  string    `json:"publicUrl,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	Entries    []Entry   `json:"-"`
}

// cleanRelPath normaliza um caminho relativo dentro de uma pasta partilhada.
func cleanRelPath(p string) (string, bool) {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	if p == "" || strings.HasPrefix(p, "/") || len(p) > 400 {
		return "", false
	}
	for _, r := range p {
		if r < 32 || r == 127 {
			return "", false
		}
	}
	clean := path.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	return clean, true
}
