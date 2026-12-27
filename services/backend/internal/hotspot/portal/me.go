package portal

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/credit"
	"bindnet/backend/internal/hotspot/quota"
	"bindnet/backend/internal/hotspot/store/devicestore"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

type hotspotPortalMeResponse struct {
	MAC             string                 `json:"mac"`
	Alias           string                 `json:"alias,omitempty"`
	ProfileName     string                 `json:"profileName,omitempty"`
	Blocked         bool                   `json:"blocked"`
	LimitType       limitstore.LimitType   `json:"limitType"`
	BlockedByCredit bool                   `json:"blockedByCredit"`
	BalanceBytes    int64                  `json:"balanceBytes"`
	PlafondBytes    *int64                 `json:"plafondBytes"`
	QuotaPeriods    []quota.PeriodResponse `json:"quotaPeriods,omitempty"`
}

func portalMeResponse(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) (hotspotPortalMeResponse, error) {
	account, err := credit.SyncFromProfile(ctx, db, worker, mac)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	limits, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	info, _, err := devicestore.DeviceInfoByMAC(db, mac)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	blocked, err := blocklist.BlockedSet(db)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	profileID, err := profilestore.DeviceProfileID(db, mac)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	profile, _, err := profilestore.GetProfile(db, profileID)
	if err != nil {
		return hotspotPortalMeResponse{}, err
	}
	var quotaPeriods []quota.PeriodResponse
	if limits.LimitType == limitstore.LimitTypeQuota {
		quotaPeriods, err = quota.ListPeriods(db, mac, limits)
		if err != nil {
			return hotspotPortalMeResponse{}, err
		}
	}

	response := hotspotPortalMeResponse{
		MAC:             mac,
		ProfileName:     profile.Name,
		Blocked:         blocked[mac] != "",
		LimitType:       limits.LimitType,
		BlockedByCredit: account.BlockedByCredit,
		BalanceBytes:    account.BalanceBytes,
		PlafondBytes:    account.PlafondBytes,
		QuotaPeriods:    quotaPeriods,
	}
	if info.Alias.Valid {
		response.Alias = info.Alias.String
	}
	return response, nil
}

// resolvePortalMAC identifica o dispositivo que fez a requisicao pelo
// IP de origem - nunca aceita um MAC vindo do cliente. Le o IP de
// X-Forwarded-For (o proprio nginx do frontend, primeiro salto entre o
// dispositivo e o backend, ja envia esse cabecalho - ver
// services/frontend/nginx.conf) e cai para RemoteAddr se ausente
// (acesso direto ao backend). Cruza contra a lista de clientes ao vivo
// do worker (connected.List, ja usada por todo o resto do
// hotspot) - tenta algumas vezes com um pequeno intervalo (mesmo padrao
// de retry de shaping.Reapply/blocklist.Reapply) antes de
// desistir, pra absorver oscilacao passageira de associacao Wi-Fi ou a
// janela de boot do hotspot (troca de canal/banda), quando o
// dispositivo continua conectado de verdade mas ainda nao reapareceu na
// lista ao vivo do create_ap. Falha esgotada devolve um erro generico
// pro cliente, nunca aceita um MAC alternativo - a causa real fica só
// no log do servidor.
