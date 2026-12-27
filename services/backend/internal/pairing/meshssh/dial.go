package meshssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
)

// dialSSHPeer abre o tunel ate ao gateway SSH do outro no (canais por ordem).
func (s *SSH) dialSSHPeer(ctx context.Context, p model.Pairing) (io.ReadWriteCloser, error) {
	if !p.Live(time.Now()) {
		return nil, errors.New("emparelhamento inativo")
	}
	if !s.MeshMode(ctx).CanReceive() {
		return nil, errors.New("este Bindnet não está a receber serviços (modo da malha)")
	}
	var failures []string
	for _, channel := range netaddr.Ordered(p) {
		stream, err := dialSSHChannel(ctx, channel, s.PanelPort, p)
		if err == nil {
			return stream, nil
		}
		failures = append(failures, channel+": "+err.Error())
		var refused *protocol.PeerError
		if errors.As(err, &refused) && (refused.Status == http.StatusForbidden || refused.Status == http.StatusRequestTimeout) {
			return nil, err // o dono recusou: nao adianta outro canal
		}
	}
	return nil, errors.New(strings.Join(failures, "; "))
}

func dialSSHChannel(ctx context.Context, channel, panelPort string, p model.Pairing) (io.ReadWriteCloser, error) {
	base := netaddr.Base(channel, panelPort)
	if base == "" {
		return nil, fmt.Errorf("canal inválido: %s", channel)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+p.ID+"/ssh", nil)
	if err != nil {
		return nil, err
	}
	netaddr.ApplyHost(request)
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", sshUpgrade)
	timestamp := time.Now().Unix()
	request.Header.Set(signing.HeaderPairingID, p.ID)
	request.Header.Set(signing.HeaderTimestamp, strconv.FormatInt(timestamp, 10))
	request.Header.Set(signing.HeaderSignature, signing.Sign(p.SharedKey, http.MethodGet, "/api/mesh/pairing/"+p.ID+"/ssh", timestamp, nil))
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			DisableKeepAlives:     true,
			DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			ResponseHeaderTimeout: sshApprovalWait + 15*time.Second,
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusSwitchingProtocols {
		defer response.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(response.Body, 2<<10))
		return nil, &protocol.PeerError{Status: response.StatusCode, Message: strings.TrimSpace(string(data))}
	}
	stream, ok := response.Body.(io.ReadWriteCloser)
	if !ok {
		_ = response.Body.Close()
		return nil, errors.New("o canal não suporta a ligação SSH")
	}
	return stream, nil
}

func sshReason(err error) string {
	var refused *protocol.PeerError
	if errors.As(err, &refused) {
		return refused.Message
	}
	return err.Error()
}
