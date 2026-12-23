package pairing

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Notifier regista um evento no centro de notificacoes do painel (e, com
// external, nos canais externos). Opcional: sem ele nada e notificado.
type Notifier func(kind, title, message, link string, external bool)

// SetNotifier liga as notificacoes (feito no arranque, depois de NewService).
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

func (s *Service) emit(title, message string, external bool) {
	if s.notifier != nil {
		s.notifier("pairing", title, message, "/bindnets", external)
	}
}

// pushChanged avisa o outro lado, com um pedido assinado, de que algo mudou
// aqui (ex.: a oferta de servicos): ele sincroniza logo em vez de esperar pelo
// proximo ciclo. Falhar nao e grave: o ciclo periodico continua a ser a rede
// de seguranca.
func (s *Service) pushChanged(p Pairing) {
	if p.State != StateActive {
		return
	}
	channels := orderedChannels(p)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = callPeer(ctx, channels, s.panelPort, "POST", "/"+p.ID+"/changed", nil, p.ID, p.SharedKey, nil)
	}()
}

// syncing evita sincronizacoes simultaneas do mesmo emparelhamento (um aviso
// do outro lado em cima do ciclo periodico).
var syncing sync.Map

// syncNow sincroniza um emparelhamento ja, fora do ciclo periodico.
func (s *Service) syncNow(id string) {
	if _, busy := syncing.LoadOrStore(id, true); busy {
		return
	}
	defer syncing.Delete(id)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return
	}
	if s.syncPairing(ctx, p) {
		s.changed()
	}
}

// receiveChanged trata o aviso assinado do outro lado.
func (s *Service) receiveChanged(ctx context.Context, r *http.Request, id string) int {
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return http.StatusNotFound
	}
	if p.State != StateActive || !verified(r, p, nil) {
		return http.StatusUnauthorized
	}
	go s.syncNow(id)
	return http.StatusNoContent
}

// diffServices devolve o que entrou e o que saiu entre duas listas.
func diffServices(before, after []string) (added, removed []string) {
	had := map[string]bool{}
	for _, name := range before {
		had[name] = true
	}
	now := map[string]bool{}
	for _, name := range after {
		now[name] = true
		if !had[name] {
			added = append(added, name)
		}
	}
	for _, name := range before {
		if !now[name] {
			removed = append(removed, name)
		}
	}
	return added, removed
}
