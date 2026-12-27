package protocol

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/signing"
)

// PeerError e uma resposta HTTP de erro do outro no (o status decide se o
// emparelhamento acabou do outro lado: 401/403/404/410).
type PeerError struct {
	Status  int
	Message string
}

func (e *PeerError) Error() string {
	return fmt.Sprintf("o outro Bindnet respondeu %d: %s", e.Status, e.Message)
}

// PeerGone informa se o outro lado ja nao reconhece o emparelhamento.
func PeerGone(err error) bool {
	var refused *PeerError
	if !errors.As(err, &refused) {
		return false
	}
	switch refused.Status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return true
	}
	return false
}

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// callChannel faz um pedido a um canal; com sharedKey assina-o.
func CallChannel(ctx context.Context, channel, panelPort, method, suffix string, body any, pairingID, sharedKey string, out any) error {
	base := netaddr.Base(channel, panelPort)
	if base == "" {
		return fmt.Errorf("canal inválido: %s", channel)
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, base+suffix, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	netaddr.ApplyHost(request)
	request.Header.Set("Content-Type", "application/json")
	if sharedKey != "" {
		timestamp := time.Now().Unix()
		request.Header.Set(signing.HeaderPairingID, pairingID)
		request.Header.Set(signing.HeaderTimestamp, strconv.FormatInt(timestamp, 10))
		request.Header.Set(signing.HeaderSignature, signing.Sign(sharedKey, method, "/api/mesh/pairing"+suffix, timestamp, payload))
	}
	response, err := httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		return &PeerError{Status: response.StatusCode, Message: strings.TrimSpace(string(data))}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return err
		}
		if status, ok := out.(*StatusMessage); ok && sharedKey != "" {
			return checkSignedStatus(response, sharedKey, "/api/mesh/pairing"+suffix, data, status)
		}
	}
	return nil
}

// checkSignedStatus confere a assinatura da resposta de status. Sem
// assinatura (Bindnet mais antigo) a resposta vale so pelo estado: os canais
// e a CA que trouxesse nao sao aproveitados.
func checkSignedStatus(response *http.Response, sharedKey, path string, body []byte, status *StatusMessage) error {
	signature := response.Header.Get(signing.HeaderSignature)
	if signature == "" {
		status.Channels, status.CA = nil, ""
		return nil
	}
	if err := signing.Verify(sharedKey, signing.ResponseMethod, path, response.Header.Get(signing.HeaderTimestamp), signature, body, time.Now()); err != nil {
		return fmt.Errorf("resposta do outro Bindnet sem assinatura válida: %w", err)
	}
	status.Authenticated = true
	return nil
}
