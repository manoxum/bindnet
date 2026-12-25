// Package mobileportal leva o portal cativo do hotspot ao app Android: saldo,
// cotas, avisos e vouchers. O pedido vem assinado pelo emparelhamento e o
// dispositivo e o que esta no hotspot com o IP de origem do pedido.
package mobileportal

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	"bindnet/backend/internal/hotspot"
	"bindnet/backend/internal/pairing"
)

const errAway = "ligue o celular ao Wi-Fi do Bindnet para usar o portal"

var messagePattern = regexp.MustCompile(`^[0-9a-f-]{36}$`)

type verifier interface {
	SignedMobile(r *http.Request, id string, body []byte) (pairing.Pairing, error)
}

type portal interface {
	Identify(ctx context.Context, ip string) (string, bool)
	Overview(ctx context.Context, mac string) (hotspot.PortalOverview, error)
	Redeem(ctx context.Context, mac, code string) (invalid bool, err error)
	MarkRead(ctx context.Context, mac, id string) error
}

// view e a resposta ao app; Connected=false: fora do hotspot, sem portal.
type view struct {
	Connected bool `json:"connected"`
	*hotspot.PortalOverview
}

type handler struct {
	pairings verifier
	portal   portal
}

// RegisterRoutes liga a API do celular; nenhuma rota tem sessao de painel.
func RegisterRoutes(mux *http.ServeMux, pairings verifier, portal portal) {
	h := handler{pairings: pairings, portal: portal}
	mux.HandleFunc("GET /api/mesh/pairing/{id}/portal", h.signed(func(w http.ResponseWriter, r *http.Request, p pairing.Pairing, _ []byte) {
		mac, ok := h.portal.Identify(r.Context(), pairing.RequestSource(r))
		if !ok {
			pairing.WriteSigned(w, r, p, view{})
			return
		}
		h.answer(w, r, p, mac)
	}))
	mux.HandleFunc("POST /api/mesh/pairing/{id}/portal/redeem", h.signed(func(w http.ResponseWriter, r *http.Request, p pairing.Pairing, body []byte) {
		var input struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(body, &input) != nil || strings.TrimSpace(input.Code) == "" {
			http.Error(w, "indique o código do voucher", http.StatusBadRequest)
			return
		}
		mac, ok := h.portal.Identify(r.Context(), pairing.RequestSource(r))
		if !ok {
			http.Error(w, errAway, http.StatusConflict)
			return
		}
		if invalid, err := h.portal.Redeem(r.Context(), mac, input.Code); invalid {
			http.Error(w, "este voucher não existe ou já foi usado", http.StatusConflict)
			return
		} else if err != nil {
			h.fail(w, p, err)
			return
		}
		h.answer(w, r, p, mac)
	}))
	mux.HandleFunc("POST /api/mesh/pairing/{id}/portal/read", h.signed(func(w http.ResponseWriter, r *http.Request, p pairing.Pairing, body []byte) {
		var input struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(body, &input) != nil || !messagePattern.MatchString(input.ID) {
			http.Error(w, "aviso inválido", http.StatusBadRequest)
			return
		}
		mac, ok := h.portal.Identify(r.Context(), pairing.RequestSource(r))
		if !ok {
			http.Error(w, errAway, http.StatusConflict)
			return
		}
		if err := h.portal.MarkRead(r.Context(), mac, input.ID); err != nil {
			h.fail(w, p, err)
			return
		}
		h.answer(w, r, p, mac)
	}))
}

func (h handler) signed(next func(http.ResponseWriter, *http.Request, pairing.Pairing, []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := h.pairings.SignedMobile(r, r.PathValue("id"), body)
		if err != nil {
			http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
			return
		}
		next(w, r, p, body)
	}
}

func (h handler) answer(w http.ResponseWriter, r *http.Request, p pairing.Pairing, mac string) {
	overview, err := h.portal.Overview(r.Context(), mac)
	if err != nil {
		h.fail(w, p, err)
		return
	}
	pairing.WriteSigned(w, r, p, view{Connected: true, PortalOverview: &overview})
}

func (h handler) fail(w http.ResponseWriter, p pairing.Pairing, err error) {
	log.Printf("[backend] portal do celular %s: %v", p.PeerName, err)
	http.Error(w, "o portal não respondeu", http.StatusInternalServerError)
}
