package pairing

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
)

// peerError e uma resposta HTTP de erro do outro no (o status decide se o
// emparelhamento acabou do outro lado: 401/403/404/410).
type peerError struct {
	status  int
	message string
}

func (e *peerError) Error() string {
	return fmt.Sprintf("o outro Bindnet respondeu %d: %s", e.status, e.message)
}

// peerGone informa se o outro lado ja nao reconhece o emparelhamento.
func peerGone(err error) bool {
	var refused *peerError
	if !errors.As(err, &refused) {
		return false
	}
	switch refused.status {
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
func callChannel(ctx context.Context, channel, panelPort, method, suffix string, body any, pairingID, sharedKey string, out any) error {
	base := pairingBase(channel, panelPort)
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
	ApplyHost(request)
	request.Header.Set("Content-Type", "application/json")
	if sharedKey != "" {
		timestamp := time.Now().Unix()
		request.Header.Set(HeaderPairingID, pairingID)
		request.Header.Set(HeaderTimestamp, strconv.FormatInt(timestamp, 10))
		request.Header.Set(HeaderSignature, Sign(sharedKey, method, "/api/mesh/pairing"+suffix, timestamp, payload))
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
		return &peerError{status: response.StatusCode, message: strings.TrimSpace(string(data))}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return err
		}
		if status, ok := out.(*statusMessage); ok && sharedKey != "" {
			return checkSignedStatus(response, sharedKey, "/api/mesh/pairing"+suffix, data, status)
		}
	}
	return nil
}

// checkSignedStatus confere a assinatura da resposta de status. Sem
// assinatura (Bindnet mais antigo) a resposta vale so pelo estado: os canais
// e a CA que trouxesse nao sao aproveitados.
func checkSignedStatus(response *http.Response, sharedKey, path string, body []byte, status *statusMessage) error {
	signature := response.Header.Get(HeaderSignature)
	if signature == "" {
		status.Channels, status.CA = nil, ""
		return nil
	}
	if err := Verify(sharedKey, responseMethod, path, response.Header.Get(HeaderTimestamp), signature, body, time.Now()); err != nil {
		return fmt.Errorf("resposta do outro Bindnet sem assinatura válida: %w", err)
	}
	status.Authenticated = true
	return nil
}

// callPeer tenta os canais do outro no por ordem (diretos, depois o
// gateway) e devolve o primeiro que responder. Uma recusa explicita (4xx) de
// um canal so conta se nenhum outro canal responder: um IP guardado pode ter
// passado para outro servidor.
func callPeer(ctx context.Context, channels []string, panelPort, method, suffix string, body any, pairingID, sharedKey string, out any) error {
	if len(channels) == 0 {
		return errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	var refusal error
	for _, channel := range channels {
		err := callChannel(ctx, channel, panelPort, method, suffix, body, pairingID, sharedKey, out)
		if err == nil {
			return nil
		}
		var refused *peerError
		if errors.As(err, &refused) && refused.status < 500 {
			// Um IP guardado pode ja ser de outro servidor: a recusa so
			// vale se nenhum outro canal chegar ao Bindnet certo.
			if refusal == nil {
				refusal = err
			}
			continue
		}
		failures = append(failures, channel+": "+err.Error())
	}
	if refusal != nil {
		return refusal
	}
	return fmt.Errorf("o outro Bindnet não respondeu (%s)", strings.Join(failures, "; "))
}
