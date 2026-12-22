package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Pairing e um emparelhamento ativo lido de mesh_pairings (escrito pelo
// backend, ver services/backend/internal/pairing). Offer* e o que este no
// oferece ao outro; PeerOffer* o que o outro oferece a este.
type Pairing struct {
	ID                string
	PeerFingerprint   string
	Channels          []string
	SharedKey         string
	OfferEnabled      bool
	OfferServices     []string
	PeerOfferEnabled  bool
	PeerOfferServices []string
	ExpiresAt         *time.Time
}

// Live informa se o emparelhamento ainda esta dentro da validade.
func (p Pairing) Live(now time.Time) bool {
	return p.ExpiresAt == nil || now.Before(*p.ExpiresAt)
}

// CoveredBy informa se name e um dos servicos ou esta dentro de um deles.
func CoveredBy(name string, services []string) bool {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	for _, service := range services {
		if name == service || strings.HasSuffix(name, "."+service) {
			return true
		}
	}
	return false
}

// Cabecalhos dos pedidos assinados (iguais aos do backend).
const (
	HeaderPairingID = "X-Bindnet-Pairing-Id"
	HeaderTimestamp = "X-Bindnet-Timestamp"
	HeaderSignature = "X-Bindnet-Signature"
)

// SignRequest assina um pedido entre nos com a chave partilhada do
// emparelhamento (mesmo formato de pairing.Sign no backend).
func SignRequest(keyHex, method, path string, timestamp int64, body []byte) string {
	key, _ := hex.DecodeString(keyHex)
	sum := sha256.Sum256(body)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(strings.Join([]string{method, path, strconv.FormatInt(timestamp, 10), hex.EncodeToString(sum[:])}, "\n")))
	return hex.EncodeToString(h.Sum(nil))
}

// VerifyRequest confere assinatura e janela de 5 minutos.
func VerifyRequest(keyHex, method, path, timestampRaw, signature string, body []byte, now time.Time) error {
	timestamp, err := strconv.ParseInt(timestampRaw, 10, 64)
	if err != nil {
		return errors.New("instante invalido")
	}
	if delta := now.Sub(time.Unix(timestamp, 0)); delta > 5*time.Minute || delta < -5*time.Minute {
		return errors.New("assinatura fora da janela de tempo")
	}
	if keyHex == "" || !hmac.Equal([]byte(SignRequest(keyHex, method, path, timestamp, body)), []byte(signature)) {
		return errors.New("assinatura invalida")
	}
	return nil
}
