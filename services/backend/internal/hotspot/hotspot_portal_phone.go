// hotspot_portal_phone.go serve o autoatendimento do hotspot ao app
// Android emparelhado (ver internal/mobileportal). O MAC continua a sair
// so do IP de origem, nunca de um valor enviado pelo celular.
package hotspot

import (
	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/workerapi"
	"context"
	"database/sql"
	"errors"
)

const portalPhoneHistoryLimit = 20

// Portal e o autoatendimento de um dispositivo ligado ao hotspot.
type Portal struct {
	db     *sql.DB
	worker *workerapi.Client
	audit  *audit.Client
}

// PortalOverview reune o que a pagina do portal mostra em pedidos separados.
type PortalOverview struct {
	Me       hotspotPortalMeResponse        `json:"me"`
	Messages []hotspotMessageResponse       `json:"messages"`
	History  []hotspotCreditHistoryResponse `json:"history"`
}

func NewPortal(db *sql.DB, worker *workerapi.Client, audit *audit.Client) *Portal {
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

func (p *Portal) Overview(ctx context.Context, mac string) (PortalOverview, error) {
	me, err := portalMeResponse(ctx, p.db, p.worker, mac)
	if err != nil {
		return PortalOverview{}, err
	}
	rows, err := store.ActiveMessagesForMAC(p.db, mac)
	if err != nil {
		return PortalOverview{}, err
	}
	history, err := listCreditHistory(p.db, mac, portalPhoneHistoryLimit)
	if err != nil {
		return PortalOverview{}, err
	}
	if history == nil {
		history = []hotspotCreditHistoryResponse{}
	}
	return PortalOverview{Me: me, Messages: messagesToResponse(rows), History: history}, nil
}

// Redeem credita um voucher; invalid diz que o codigo nao serve.
func (p *Portal) Redeem(ctx context.Context, mac, code string) (invalid bool, err error) {
	_, err = redeemPortalVoucher(ctx, p.db, p.worker, p.audit, code, mac)
	return errors.Is(err, errHotspotVoucherInvalid), err
}

func (p *Portal) MarkRead(ctx context.Context, mac, id string) error {
	return readPortalMessage(ctx, p.db, p.worker, id, mac)
}
