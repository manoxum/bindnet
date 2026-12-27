// portal/phone.go serve o autoatendimento do hotspot ao app
// Android emparelhado (ver internal/mobileportal). O MAC continua a sair
// so do IP de origem, nunca de um valor enviado pelo celular.
package portal

import (
	"context"
	"database/sql"
	"errors"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/messages"
	"bindnet/backend/internal/hotspot/store/messagestore"
	"bindnet/backend/internal/hotspot/vouchers"
	"bindnet/backend/internal/workerapi"
)

const portalPhoneHistoryLimit = 20

// Portal e o autoatendimento de um dispositivo ligado ao hotspot.
type Portal struct {
	db     *sql.DB
	worker *workerapi.Client
	audit  *audit.Client
}

// Overview reune o que a pagina do portal mostra em pedidos separados.
type Overview struct {
	Me       hotspotPortalMeResponse `json:"me"`
	Messages []messages.Response     `json:"messages"`
	History  []ledger.Movement       `json:"history"`
}

func New(db *sql.DB, worker *workerapi.Client, audit *audit.Client) *Portal {
	return &Portal{db: db, worker: worker, audit: audit}
}

// Identify devolve o MAC de quem esta no hotspot com este IP. Uma so
// tentativa: o app repete o pedido, e fora do hotspot isto e o normal.
func (p *Portal) Identify(ctx context.Context, ip string) (string, bool) {
	if ip == "" {
		return "", false
	}
	mac, err := portalMACByIP(ctx, ip, p.db, p.worker, 1)
	return mac, err == nil
}

func (p *Portal) Overview(ctx context.Context, mac string) (Overview, error) {
	me, err := portalMeResponse(ctx, p.db, p.worker, mac)
	if err != nil {
		return Overview{}, err
	}
	rows, err := messagestore.ActiveMessagesForMAC(p.db, mac)
	if err != nil {
		return Overview{}, err
	}
	history, err := ledger.ListHistory(p.db, mac, portalPhoneHistoryLimit)
	if err != nil {
		return Overview{}, err
	}
	if history == nil {
		history = []ledger.Movement{}
	}
	return Overview{Me: me, Messages: messages.NewResponses(rows), History: history}, nil
}

// Redeem credita um voucher; invalid diz que o codigo nao serve.
func (p *Portal) Redeem(ctx context.Context, mac, code string) (invalid bool, err error) {
	_, err = redeemPortalVoucher(ctx, p.db, p.worker, p.audit, code, mac)
	return errors.Is(err, vouchers.ErrInvalid), err
}

func (p *Portal) MarkRead(ctx context.Context, mac, id string) error {
	return readPortalMessage(ctx, p.db, p.worker, id, mac)
}
