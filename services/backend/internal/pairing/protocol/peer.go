package protocol

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// CallPeer tenta os canais do outro no por ordem (diretos, depois o
// gateway) e devolve o primeiro que responder. Uma recusa explicita (4xx) de
// um canal so conta se nenhum outro canal responder: um IP guardado pode ter
// passado para outro servidor.
func CallPeer(ctx context.Context, channels []string, panelPort, method, suffix string, body any, pairingID, sharedKey string, out any) error {
	if len(channels) == 0 {
		return errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	var refusal error
	for _, channel := range channels {
		err := CallChannel(ctx, channel, panelPort, method, suffix, body, pairingID, sharedKey, out)
		if err == nil {
			return nil
		}
		var refused *PeerError
		if errors.As(err, &refused) && refused.Status < 500 {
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

// PeerStatus e o estado HTTP com que o outro no recusou; 0 se nao respondeu.
func PeerStatus(err error) int {
	var refused *PeerError
	if errors.As(err, &refused) {
		return refused.Status
	}
	return 0
}
