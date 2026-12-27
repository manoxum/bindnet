package content

import (
	"database/sql"
	"net"
	"strings"

	"bindnet/backend/internal/hotspot/content/schedule"
	"bindnet/backend/internal/hotspot/store/contentstore"
)

// noInternetPlanName e o plano criado sob pedido para "sem internet":
// politica padrao block, sem regras.
const noInternetPlanName = "Sem internet (horário)"

type contentScheduleRequest struct {
	Name        string `json:"name"`
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	PlanID      string `json:"planId"`
	NoInternet  bool   `json:"noInternet"`
	Days        []int  `json:"days"`
	StartMinute int    `json:"startMinute"`
	EndMinute   int    `json:"endMinute"`
	Enabled     bool   `json:"enabled"`
}

func normalizeScheduleRequest(db *sql.DB, req *contentScheduleRequest) error {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 80 {
		return errText("nome obrigatorio (max. 80 caracteres)")
	}
	switch req.TargetType {
	case "device":
		hw, err := net.ParseMAC(req.TargetID)
		if err != nil {
			return errText("MAC do dispositivo invalido")
		}
		req.TargetID = strings.ToLower(hw.String())
	case "profile":
		if strings.TrimSpace(req.TargetID) == "" {
			return errText("perfil obrigatorio")
		}
	default:
		return errText("alvo deve ser 'profile' ou 'device'")
	}
	req.Days = schedule.ParseDays(schedule.FormatDays(req.Days))
	if len(req.Days) == 0 {
		return errText("escolha pelo menos um dia")
	}
	if req.StartMinute < 0 || req.StartMinute > 1439 || req.EndMinute < 0 || req.EndMinute > 1439 || req.StartMinute == req.EndMinute {
		return errText("horario invalido")
	}
	if req.NoInternet {
		planID, err := ensureNoInternetPlan(db)
		if err != nil {
			return err
		}
		req.PlanID = planID
	}
	if _, found, err := contentstore.GetContentPlan(db, req.PlanID); err != nil || !found {
		return errText("plano de conteudo inexistente")
	}
	return nil
}

func ensureNoInternetPlan(db *sql.DB) (string, error) {
	var id string
	err := db.QueryRow(`SELECT id FROM hotspot_content_plans WHERE name = $1`, noInternetPlanName).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	plan, err := contentstore.InsertContentPlan(db, noInternetPlanName, "Bloqueia todos os domínios públicos durante os horários de controlo parental.", "block")
	return plan.ID, err
}

type errText string

func (e errText) Error() string { return string(e) }
