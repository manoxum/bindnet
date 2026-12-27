package node

import (
	"context"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
)

// Notifier regista um evento no centro de notificacoes do painel (e, com
// external, nos canais externos). Opcional: sem ele nada e notificado.
type Notifier func(kind, title, message, link string, external bool)

// SetNotifier liga as notificacoes (feito no arranque, depois de NewService).
func (s *Node) SetNotifier(n Notifier) { s.notifier = n }

func (s *Node) Emit(title, message string, external bool) {
	if s.notifier != nil {
		s.notifier("pairing", title, message, "/bindnets", external)
	}
}

// PushChanged avisa o outro lado, com um pedido assinado, de que algo mudou
// aqui (ex.: a oferta de servicos): ele sincroniza logo em vez de esperar pelo
// proximo ciclo. Falhar nao e grave: o ciclo periodico continua a ser a rede
// de seguranca.
func (s *Node) PushChanged(p model.Pairing) {
	if p.State != model.StateActive {
		return
	}
	channels := netaddr.Ordered(p)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = protocol.CallPeer(ctx, channels, s.PanelPort, "POST", "/"+p.ID+"/changed", nil, p.ID, p.SharedKey, nil)
	}()
}

// Notify avisa o dono no centro de notificacoes do painel.
func (s *Node) Notify(title, message string, external bool) { s.Emit(title, message, external) }
