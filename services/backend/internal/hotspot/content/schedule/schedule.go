// Package schedule guarda os horarios dos planos de conteudo e diz qual esta ativo.
package schedule

import (
	"database/sql"
	"strconv"
	"strings"
	"time"
)

// Schedule e uma janela de controlo parental: enquanto ativa, o alvo
// (perfil ou dispositivo) usa PlanID em vez do plano normal.
type Schedule struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	PlanID      string `json:"planId"`
	Days        []int  `json:"days"`
	StartMinute int    `json:"startMinute"`
	EndMinute   int    `json:"endMinute"`
	Enabled     bool   `json:"enabled"`
	ActiveNow   bool   `json:"activeNow"`
}

// activeAt decide se a janela cobre o instante t (no fuso de operacao,
// time.Local - ver settings.ApplyTimezone). end <= start atravessa a
// meia-noite: a parte depois da meia-noite pertence ao dia anterior.
func (s Schedule) activeAt(t time.Time) bool {
	if !s.Enabled {
		return false
	}
	minute := t.Hour()*60 + t.Minute()
	today := isoWeekday(t)
	if s.StartMinute < s.EndMinute {
		return hasDay(s.Days, today) && minute >= s.StartMinute && minute < s.EndMinute
	}
	yesterday := isoWeekday(t.AddDate(0, 0, -1))
	return (hasDay(s.Days, today) && minute >= s.StartMinute) || (hasDay(s.Days, yesterday) && minute < s.EndMinute)
}

func isoWeekday(t time.Time) int {
	if day := int(t.Weekday()); day != 0 {
		return day
	}
	return 7
}

func hasDay(days []int, day int) bool {
	for _, d := range days {
		if d == day {
			return true
		}
	}
	return false
}

func ParseDays(value string) []int {
	days := []int{}
	for _, part := range strings.Split(value, ",") {
		if day, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && day >= 1 && day <= 7 {
			days = append(days, day)
		}
	}
	return days
}

func FormatDays(days []int) string {
	parts := make([]string, 0, len(days))
	for _, day := range days {
		parts = append(parts, strconv.Itoa(day))
	}
	return strings.Join(parts, ",")
}

func List(db *sql.DB) ([]Schedule, error) {
	rows, err := db.Query(`
		SELECT id, name, target_type, target_id, plan_id, days, start_minute, end_minute, enabled
		FROM hotspot_content_schedules ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	now := time.Now()
	schedules := []Schedule{}
	for rows.Next() {
		var s Schedule
		var days string
		if err := rows.Scan(&s.ID, &s.Name, &s.TargetType, &s.TargetID, &s.PlanID, &days, &s.StartMinute, &s.EndMinute, &s.Enabled); err != nil {
			return nil, err
		}
		s.Days = ParseDays(days)
		s.ActiveNow = s.activeAt(now)
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

// ActivePlanID devolve o plano de um horario ativo agora para o
// MAC: horario do proprio dispositivo vence o do perfil; entre varios, o
// mais antigo.
func ActivePlanID(db *sql.DB, mac, profileID string) (*string, error) {
	schedules, err := List(db)
	if err != nil {
		return nil, err
	}
	var profileMatch *string
	for _, s := range schedules {
		if !s.ActiveNow {
			continue
		}
		planID := s.PlanID
		if s.TargetType == "device" && strings.EqualFold(s.TargetID, mac) {
			return &planID, nil
		}
		if s.TargetType == "profile" && s.TargetID == profileID && profileMatch == nil {
			profileMatch = &planID
		}
	}
	return profileMatch, nil
}
