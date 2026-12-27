package checks

import (
	"bindnet/vpn-egress/internal/gateway/slots"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"log"
	"time"
)

// testServer testa um servidor: liga-o por um worker de politica «server»,
// espera o veredicto, grava-o pelo ID do servidor e para o worker.
func (q *Queue) testServer(id string) {
	ctx, cancel := context.WithTimeout(q.ctx, testTimeout)
	defer cancel()
	policy := selection.Policy{Mode: "server", ServerID: id}
	isProfile := profiles.IsProfileID(id)
	if isProfile { // perfil .ovpn importado: o worker tem um unico candidato, o proprio perfil
		policy = selection.Policy{Mode: "profile", ProfileID: id}
	}
	var hold *slots.Hold
	for {
		var err error
		if q.pool.Spare() {
			if hold, err = q.pool.Hold(ctx, policy); err == nil {
				break
			}
		} else {
			err = slots.ErrCapacity
		}
		if !errors.Is(err, slots.ErrCapacity) || ctx.Err() != nil {
			log.Printf("[vpn-egress] teste de %s adiado: %v", id, err)
			return
		}
		select {
		case <-ctx.Done():
			log.Printf("[vpn-egress] teste de %s adiado: sem slot livre", id)
			return
		case <-time.After(testWait):
		}
	}
	defer hold.Retire()
	started := time.Now()
	hold.RetryCandidate(id) // o teste ignora a espera de falhas anteriores
	healthy, reason := verdict(ctx, hold, id, started)
	var err error
	if isProfile {
		_, err = q.profiles.RecordTest(id, healthy, reason, time.Now())
	} else {
		_, err = q.catalog.RecordTest(id, healthy, reason, time.Now())
	}
	if err != nil {
		log.Printf("[vpn-egress] não foi possível gravar o teste de %s: %v", id, err)
	}
}

// verdict espera que o worker verifique o servidor (saida por IP publico
// diferente do direto) ou o recuse depois de started.
func verdict(ctx context.Context, hold *slots.Hold, id string, started time.Time) (bool, string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		status := hold.Status()
		if ready, _ := status["ready"].(bool); ready && status["currentServerId"] == id {
			return true, ""
		}
		rows, _ := status["servers"].([]map[string]any)
		for _, row := range rows {
			if row["id"] != id {
				continue
			}
			if checked, _ := row["checkedAt"].(time.Time); checked.After(started) {
				if healthy, _ := row["healthy"].(bool); healthy {
					return true, ""
				}
				reason, _ := row["error"].(string)
				if reason == "" {
					reason = "o servidor não respondeu ao teste"
				}
				return false, reason
			}
		}
		select {
		case <-ctx.Done():
			return false, "o teste excedeu o prazo"
		case <-ticker.C:
		}
	}
}
