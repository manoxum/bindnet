// Package effective resolve o plano de conteudo em vigor e compila o seu efeito na rede.
package effective

import (
	"database/sql"

	"bindnet/backend/internal/hotspot/content/schedule"
	"bindnet/backend/internal/hotspot/store/contentstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

// effectiveContentPlanID resolve o plano de conteudo que vale para um
// MAC agora: o override do proprio dispositivo (hotspot_device_limits.
// content_plan_id) vence; na ausencia dele, o do perfil vinculado.
// Devolve nil quando nem um nem outro tem plano (sem bloqueio).
func effectiveContentPlanID(db *sql.DB, mac string) (*string, error) {
	// Controlo parental por horario vence os vinculos fixos enquanto a
	// janela esta ativa (ver content/schedule/schedule.go).
	profileID, err := profilestore.DeviceProfileID(db, mac)
	if err != nil {
		return nil, err
	}
	if planID, err := schedule.ActivePlanID(db, mac, profileID); err != nil || planID != nil {
		return planID, err
	}
	if planID, err := contentstore.DeviceContentPlanID(db, mac); err != nil {
		return nil, err
	} else if planID != nil {
		return planID, nil
	}
	return contentstore.ProfileContentPlanID(db, profileID)
}
