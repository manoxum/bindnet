package pairing

import (
	"context"
	"time"
)

// List devolve os emparelhamentos com o estado real.
func (s *Service) List(ctx context.Context) ([]Public, error) {
	return s.e.Node.List(ctx)
}

// Live devolve os emparelhamentos ativos e dentro da validade.
func (s *Service) Live(ctx context.Context) ([]Pairing, error) {
	return s.e.Node.Live(ctx)
}

// Issue envia um pedido de emparelhamento.
func (s *Service) Issue(ctx context.Context, address string, extra []string, terms Terms) (Pairing, error) {
	return s.e.Actions.Issue(ctx, address, extra, terms)
}

// Accept aceita um pedido recebido.
func (s *Service) Accept(ctx context.Context, id string, terms Terms) (Pairing, error) {
	return s.e.Actions.Accept(ctx, id, terms)
}

// End recusa, cancela ou revoga.
func (s *Service) End(ctx context.Context, id string) (Pairing, error) {
	return s.e.Actions.End(ctx, id)
}

// Forget apaga um emparelhamento que ja terminou.
func (s *Service) Forget(ctx context.Context, id string) error {
	return s.e.Actions.Forget(ctx, id)
}

// UpdateOffer troca os servicos oferecidos.
func (s *Service) UpdateOffer(ctx context.Context, id string, services, reshare []string, all bool, expiresAt *time.Time) (Pairing, error) {
	return s.e.Actions.UpdateOffer(ctx, id, services, reshare, all, expiresAt)
}

// AddChannel acrescenta a mao um canal.
func (s *Service) AddChannel(ctx context.Context, id, address string) (Pairing, error) {
	return s.e.Actions.AddChannel(ctx, id, address)
}

// RemoveChannel tira um canal acrescentado a mao.
func (s *Service) RemoveChannel(ctx context.Context, id, address string) (Pairing, error) {
	return s.e.Actions.RemoveChannel(ctx, id, address)
}

// ProbeChannels testa cada canal.
func (s *Service) ProbeChannels(ctx context.Context, id string) ([]ChannelStatus, error) {
	return s.e.Actions.ProbeChannels(ctx, id)
}

// Invite devolve os dados de convite deste Bindnet.
func (s *Service) Invite(ctx context.Context) (Invite, error) {
	return s.e.Phones.Invite(ctx)
}

// SearchPhones procura celulares a espera de computador.
func (s *Service) SearchPhones(ctx context.Context) ([]Found, error) {
	return s.e.Phones.SearchPhones(ctx)
}

// IssueToPhone pede a um celular que se emparelhe.
func (s *Service) IssueToPhone(ctx context.Context, address, fingerprint string, terms Terms) (Pairing, error) {
	return s.e.Phones.IssueToPhone(ctx, address, fingerprint, terms)
}
