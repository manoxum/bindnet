package actions

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
)

// requestFor monta o pedido para UM canal: antes de o outro aceitar so vai o
// minimo (identidade, chave publica, o que oferece e o que pede) e um unico
// caminho de resposta - o IP de origem que este computador usa para chegar
// ao canal, ou o gateway proprio se o pedido vai pelo gateway do outro. Os
// outros canais, o gateway (num pedido direto) e o resto so seguem depois de
// aceite, pela sincronizacao assinada.
func requestFor(ctx context.Context, p model.Pairing, me protocol.Identity, terms model.Terms, channel string) protocol.RequestMessage {
	message := protocol.RequestMessage{ID: p.ID, Fingerprint: me.Fingerprint, NodeName: me.NodeName, DiscoverPort: me.DiscoverPort,
		PublicKey: p.PublicKey, CA: me.CA, OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, OfferReshare: terms.OfferReshare,
		Consume: terms.Consume, ExpiresAt: terms.ExpiresAt, Channels: []string{}}
	if strings.HasPrefix(channel, "https://") {
		message.Gateway = me.Gateway
		return message
	}
	host, _, err := net.SplitHostPort(channel)
	if err != nil {
		return message
	}
	if info, ok := netaddr.LookupHost(ctx, host); ok && info.Source != "" {
		message.Channels = netaddr.Clean([]string{net.JoinHostPort(info.Source, me.DiscoverPort)})
	}
	return message
}

// sendRequest entrega o pedido ao primeiro canal que responder; cada canal
// leva a sua propria mensagem (so o caminho de resposta muda).
func (s *Actions) sendRequest(ctx context.Context, p model.Pairing, me protocol.Identity, terms model.Terms) (protocol.IdentityMessage, error) {
	var peer protocol.IdentityMessage
	channels := netaddr.Ordered(p)
	if len(channels) == 0 {
		return peer, errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	for _, channel := range channels {
		err := protocol.CallChannel(ctx, channel, s.PanelPort, "POST", "/inbox", requestFor(ctx, p, me, terms, channel), "", "", &peer)
		if err == nil {
			return peer, nil
		}
		var refused *protocol.PeerError
		if errors.As(err, &refused) {
			return peer, err
		}
		failures = append(failures, channel+": "+err.Error())
	}
	return peer, fmt.Errorf("o outro Bindnet não respondeu (%s)", strings.Join(failures, "; "))
}
