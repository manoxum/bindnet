package mobile

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
)

// O app termina o TLS dos servicos dentro do celular. O certificado de cada
// nome e assinado pela CA deste computador, que o celular ja confia (e a mesma
// do hotspot), e so para nomes que este emparelhamento pode usar.

// LeafSigner assina um certificado de servidor para name com a CA local.
type LeafSigner func(publicKey []byte, name string) (string, error)

// SetLeafSigner liga a emissao (feito no arranque, depois de NewService).
func (s *Phones) SetLeafSigner(sign LeafSigner) { s.signLeaf = sign }

func registerCertificateRoute(mux *http.ServeMux, s *Phones) {
	mux.HandleFunc("POST /api/mesh/pairing/{id}/certificate", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<10))
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.SignedMobile(r, r.PathValue("id"), body)
		if err != nil {
			http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
			return
		}
		var input struct {
			Name      string `json:"name"`
			PublicKey []byte `json:"publicKey"`
		}
		if json.Unmarshal(body, &input) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		name := strings.ToLower(strings.TrimSuffix(input.Name, "."))
		if !model.ServicePattern.MatchString(name) || !s.Offers(r.Context(), p, name) {
			http.Error(w, "este nome não está libertado para o celular", http.StatusForbidden)
			return
		}
		if s.signLeaf == nil {
			http.Error(w, "emissão indisponível", http.StatusServiceUnavailable)
			return
		}
		certificate, err := s.signLeaf(input.PublicKey, name)
		if err != nil {
			log.Printf("[backend] certificado do celular para %s: %v", name, err)
			http.Error(w, "não foi possível emitir o certificado", http.StatusBadRequest)
			return
		}
		protocol.WriteSigned(w, r, p, map[string]string{"certificate": certificate})
	})
}
