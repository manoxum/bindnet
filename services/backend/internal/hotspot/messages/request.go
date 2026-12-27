package messages

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/hotspot/connected"
)

const (
	messageMaxTitle = 200
	messageMaxBody  = 2000
)

type hotspotMessageCreateRequest struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	TargetMAC string `json:"targetMac"`
	Urgent    bool   `json:"urgent"`
	ExpiresAt string `json:"expiresAt"`
}

// parseMessageCreate valida o corpo do POST: body obrigatorio, MAC alvo
// normalizado quando informado (vazio = broadcast) e expiresAt em RFC3339
// quando informado.
func parseMessageCreate(r *http.Request) (hotspotMessageCreateRequest, sql.NullTime, error) {
	var req hotspotMessageCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return req, sql.NullTime{}, errors.New("corpo invalido")
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		return req, sql.NullTime{}, errors.New("campo 'body' obrigatorio")
	}
	if len(req.Title) > messageMaxTitle || len(req.Body) > messageMaxBody {
		return req, sql.NullTime{}, errors.New("aviso muito longo")
	}
	if strings.TrimSpace(req.TargetMAC) != "" {
		mac, err := connected.NormalizeMAC(req.TargetMAC)
		if err != nil {
			return req, sql.NullTime{}, errors.New("mac alvo invalido")
		}
		req.TargetMAC = mac
	} else {
		req.TargetMAC = ""
	}
	var expiresAt sql.NullTime
	if s := strings.TrimSpace(req.ExpiresAt); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return req, sql.NullTime{}, errors.New("expiresAt deve ser uma data RFC3339")
		}
		expiresAt = sql.NullTime{Time: t, Valid: true}
	}
	return req, expiresAt, nil
}
