package channel

import (
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/pairing"
)

// Canonical e o que a assinatura cobre de um envio: o corpo e um fluxo, por
// isso assina-se o nome, o tamanho e o SHA-256 do conteudo. O destino (to) so
// entra quando existe, para continuar igual ao que as versoes antigas assinam.
func Canonical(name string, size int64, digest, to string) []byte {
	text := name + "\n" + strconv.FormatInt(size, 10) + "\n" + digest
	if to != "" {
		text += "\n" + to
	}
	return []byte(text)
}

// PeerAuth devolve o emparelhamento ativo a que o pedido diz pertencer, ou
// responde 404/401. A assinatura confere-se depois (o envio so a fecha no fim).
func (p *Channel) PeerAuth(w http.ResponseWriter, r *http.Request) (pairing.Pairing, bool) {
	id := r.PathValue("id")
	pr, err := p.Pairing.LiveByID(r.Context(), id)
	if err != nil {
		http.Error(w, "emparelhamento desconhecido", http.StatusNotFound)
		return pr, false
	}
	if r.Header.Get(pairing.HeaderPairingID) != id {
		http.Error(w, "emparelhamento inválido", http.StatusUnauthorized)
		return pr, false
	}
	if _, live := p.Pairing.MobileLive(r.Context(), id); pr.Mobile && !live {
		http.Error(w, pairing.ErrMeshOff.Error(), http.StatusForbidden)
		return pr, false
	}
	return pr, true
}

func (p *Channel) VerifyEmpty(w http.ResponseWriter, r *http.Request, pr pairing.Pairing) bool {
	err := pairing.SignedAt(pr, r.Method, r.URL.Path, r.Header.Get(pairing.HeaderTimestamp), r.Header.Get(pairing.HeaderSignature), nil, time.Now())
	if err != nil {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
	}
	return err == nil
}
