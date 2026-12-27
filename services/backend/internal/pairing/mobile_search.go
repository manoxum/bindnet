package pairing

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

// Emparelhamento comecado no computador: o app Android, aberto e ainda sem
// computador, atende na rede local (PhonePort) a busca e um pedido. Segue o
// protocolo entre Bindnets (este no emite, o celular aceita com POST
// /{id}/accept assinado), por isso os termos sao escolhidos aqui, ao pedir.

// PhonePort e a porta onde o app atende enquanto pode ser encontrado.
const PhonePort = "8532"

// phoneSearchRounds: com o Wi-Fi em poupanca de energia, um celular demora por
// vezes mais de 2 s a responder e uma volta so (0,7 s por endereco, cerca de
// 3 s no total) nao o apanha. Cinco voltas cabem no prazo do painel (30 s).
const phoneSearchRounds = 5

// phonePort e a porta usada nos pedidos (trocada nos testes).
var phonePort = PhonePort

// SetPhoneLocator liga a busca de celulares na rede (ver cmd/backend).
func (s *Service) SetPhoneLocator(locate Locator) { s.locatePhones = locate }

// SearchPhones procura os celulares com o app aberto a espera de computador.
func (s *Service) SearchPhones(ctx context.Context) ([]Found, error) {
	if s.locatePhones == nil {
		return nil, errors.New("busca na rede indisponível")
	}
	// O mesmo celular pode aparecer por duas redes ou voltas: conta uma vez.
	seen, phones := map[string]bool{}, []Found{}
	for round := 1; round <= phoneSearchRounds; round++ {
		found, err := s.locatePhones(ctx)
		if err != nil {
			if len(phones) > 0 {
				break
			}
			return nil, err
		}
		for _, phone := range found {
			if !fingerprintPattern.MatchString(phone.Fingerprint) || seen[phone.Fingerprint] {
				continue
			}
			seen[phone.Fingerprint] = true
			phone.NodeName = cleanName(phone.NodeName)
			phones = append(phones, phone)
		}
		// Uma volta a mais depois do primeiro, para apanhar outros.
		if len(phones) > 0 && round > 1 {
			break
		}
	}
	return phones, nil
}

// IssueToPhone pede a um celular encontrado que se emparelhe com este
// computador, ja com os servicos que lhe liberta.
func (s *Service) IssueToPhone(ctx context.Context, address, fingerprint string, terms Terms) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	host, _, err := net.SplitHostPort(address)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsPrivate() {
		return Pairing{}, errors.New("endereço do celular inválido")
	}
	terms.OfferEnabled, terms.Consume, terms.OfferReshare = true, false, nil
	if err := terms.validate(); err != nil {
		return Pairing{}, err
	}
	me, err := s.identity(ctx)
	if err != nil {
		return Pairing{}, err
	}
	if active, err := s.activeWith(ctx, fingerprint); err != nil {
		return Pairing{}, err
	} else if active {
		return Pairing{}, errors.New("este celular já está emparelhado aqui; revogue esse emparelhamento antes de pedir outro")
	}
	// Como no QR, os canais seguem mesmo com a localizacao desligada: pedir a
	// este celular e um ato explicito do dono.
	invite, err := s.Invite(ctx)
	if err != nil {
		return Pairing{}, err
	}
	private, public, err := newKeyPair()
	if err != nil {
		return Pairing{}, err
	}
	p := Pairing{ID: newID(), Role: RoleIssuer, State: StatePendingOut, PrivateKey: private, PublicKey: public, Mobile: true,
		OfferEnabled: true, OfferAll: terms.OfferAll, OfferServices: terms.OfferServices, PeerOfferServices: []string{}, ExpiresAt: terms.ExpiresAt, OfferExpiresAt: terms.OfferExpiresAt, Channels: []string{}}
	offered, err := s.offerable(ctx, p, terms.OfferAll, terms.OfferServices)
	if err != nil {
		return Pairing{}, err
	}
	message := requestMessage{ID: p.ID, Fingerprint: me.Fingerprint, NodeName: me.NodeName, Gateway: me.Gateway, DiscoverPort: me.DiscoverPort,
		Channels: invite.Channels, PublicKey: public, CA: me.CA, OfferEnabled: true, OfferServices: offered, ExpiresAt: terms.ExpiresAt}
	var phone identityMessage
	if err := callChannel(ctx, net.JoinHostPort(host, phonePort), phonePort, "POST", "/inbox", message, "", "", &phone); err != nil {
		var refused *peerError
		if errors.As(err, &refused) {
			return Pairing{}, err
		}
		return Pairing{}, errors.New("o celular não respondeu: mantenha o app aberto no ecrã inicial e procure de novo")
	}
	if !fingerprintPattern.MatchString(phone.Fingerprint) || phone.Fingerprint != fingerprint {
		return Pairing{}, errors.New("respondeu outro celular neste endereço; procure de novo")
	}
	p.PeerFingerprint, p.PeerName = phone.Fingerprint, cleanName(phone.NodeName)
	if err := supersedePending(ctx, s.db, p.PeerFingerprint); err != nil {
		return Pairing{}, err
	}
	now := time.Now()
	p.LastContactAt = &now
	return p, savePairing(ctx, s.db, p)
}

// registerMobileSearchRoutes regista a busca e o pedido feitos no painel.
func registerMobileSearchRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	mux.HandleFunc("POST /api/mesh/mobile-phones/search", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		phones, err := s.SearchPhones(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, http.StatusOK, phones)
	}))
	mux.HandleFunc("POST /api/mesh/mobile-phones", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address     string `json:"address"`
			Fingerprint string `json:"fingerprint"`
			Terms
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.IssueToPhone(r.Context(), input.Address, input.Fingerprint, input.Terms)
		if err != nil {
			writeError(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "mesh_pairing_requested", user, map[string]any{"section": "mesh-pairing", "id": p.ID, "mobile": true})
		writeJSON(w, http.StatusCreated, p.Public(p.CreatedAt))
	}))
}
