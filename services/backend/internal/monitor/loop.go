package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"bindnet/backend/internal/notify"
)

// failuresBeforeDown evita alarmes por uma falha isolada: o alvo so passa a
// "down" depois de falhar este numero de verificacoes seguidas.
const failuresBeforeDown = 2

// Loop verifica os alvos cujo intervalo ja passou, a cada tick.
type Loop struct {
	db       *sql.DB
	checker  *Checker
	failures map[string]int
}

func NewLoop(db *sql.DB, checker *Checker) *Loop {
	return &Loop{db: db, checker: checker, failures: map[string]int{}}
}

func (l *Loop) Run(ctx context.Context, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.runOnce(ctx, time.Now())
		}
	}
}

func (l *Loop) runOnce(ctx context.Context, now time.Time) {
	targets, err := listTargets(ctx, l.db)
	if err != nil {
		log.Printf("[backend] monitor: falha ao ler alvos: %v", err)
		return
	}
	for _, t := range targets {
		if !t.Enabled || (t.CheckedAt != nil && now.Sub(*t.CheckedAt) < time.Duration(t.IntervalSeconds)*time.Second) {
			continue
		}
		l.checkTarget(ctx, t)
	}
}

func (l *Loop) checkTarget(ctx context.Context, t Target) {
	latency, err := l.checker.Check(ctx, t.Kind, t.Target)
	status, errText := "up", ""
	if err != nil {
		l.failures[t.ID]++
		errText = err.Error()
		status = t.Status
		if l.failures[t.ID] >= failuresBeforeDown || t.Status == "unknown" {
			status = "down"
		}
	} else {
		delete(l.failures, t.ID)
	}
	changed, dbErr := recordResult(ctx, l.db, t, status, errText, latency)
	if dbErr != nil {
		log.Printf("[backend] monitor: falha ao gravar %s: %v", t.Name, dbErr)
		return
	}
	// Do estado inicial "unknown" para "up" nao ha nada a avisar.
	if changed && !(t.Status == "unknown" && status == "up") {
		title, message := notificationText(t, status, errText)
		notify.Send(ctx, l.db, title, message)
	}
}

func notificationText(t Target, status, errText string) (string, string) {
	if status == "up" {
		return "✅ " + t.Name + " voltou", fmt.Sprintf("%s está a responder de novo.", t.Target)
	}
	return "🔴 " + t.Name + " em baixo", fmt.Sprintf("%s não responde: %s", t.Target, errText)
}
