package pairing

import (
	"context"
	"net/http"
	"time"
)

// LiveByID devolve o emparelhamento se estiver vivo.
func (s *Service) LiveByID(ctx context.Context, id string) (Pairing, error) {
	return s.e.Node.LiveByID(ctx, id)
}

// PeerBases devolve as bases da API do outro no, por ordem.
func (s *Service) PeerBases(p Pairing) []string {
	return s.e.Node.PeerBases(p)
}

// SignedLive confere um pedido assinado de um no vivo.
func (s *Service) SignedLive(r *http.Request, id string, body []byte) (Pairing, error) {
	return s.e.Node.SignedLive(r, id, body)
}

// SignedMobile confere um pedido assinado de um celular.
func (s *Service) SignedMobile(r *http.Request, id string, body []byte) (Pairing, error) {
	return s.e.Phones.SignedMobile(r, id, body)
}

// MobileLive diz se o celular continua servido por este no.
func (s *Service) MobileLive(ctx context.Context, id string) (Pairing, bool) {
	return s.e.Phones.MobileLive(ctx, id)
}

// CallPeer faz um pedido JSON assinado ao outro no.
func (s *Service) CallPeer(ctx context.Context, p Pairing, method, suffix string, body, out any) error {
	return s.e.Node.CallPeer(ctx, p, method, suffix, body, out)
}

// Notify avisa o dono no centro de notificacoes.
func (s *Service) Notify(title, message string, external bool) {
	s.e.Node.Notify(title, message, external)
}

// SetNotifier liga as notificacoes.
func (s *Service) SetNotifier(n Notifier) {
	s.e.Node.SetNotifier(n)
}

// SetCatalog liga o catalogo.
func (s *Service) SetCatalog(c Catalog) {
	s.e.Node.SetCatalog(c)
}

// SetLocator liga a busca na rede.
func (s *Service) SetLocator(locate Locator) {
	s.e.Reconciler.SetLocator(locate)
}

// StartSyncLoop confirma periodicamente o estado dos emparelhamentos.
func (s *Service) StartSyncLoop(ctx context.Context, interval time.Duration) {
	s.e.Reconciler.StartSyncLoop(ctx, interval)
}

// SetPhoneLocator liga a busca de celulares.
func (s *Service) SetPhoneLocator(locate Locator) {
	s.e.Phones.SetPhoneLocator(locate)
}

// SetLeafSigner liga a emissao de certificados.
func (s *Service) SetLeafSigner(sign LeafSigner) {
	s.e.Phones.SetLeafSigner(sign)
}

// StartSSH repoe as portas locais guardadas.
func (s *Service) StartSSH(ctx context.Context) {
	s.e.SSH.StartSSH(ctx)
}

// DecideSSH aprova ou nega um pedido pendente.
func (s *Service) DecideSSH(id int64, approve bool) error {
	return s.e.SSH.DecideSSH(id, approve)
}
