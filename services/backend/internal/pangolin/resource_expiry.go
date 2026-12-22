package pangolin

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Links de pre-visualizacao: um recurso gerido pelo Bindnet pode ganhar
// uma validade. Quando expira, RunExpiryLoop remove-o do Pangolin e do
// cadastro local, como o botao "Remover" faria.

const maxPreviewHours = 24 * 30

// setResourceExpiry: {"hours": N} define validade a partir de agora;
// {"hours": 0} torna o recurso permanente.
func (s *service) setResourceExpiry(w http.ResponseWriter, r *http.Request, c *client) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var req struct {
		Hours int `json:"hours"`
	}
	if err := decode(w, r, &req); err != nil || req.Hours < 0 || req.Hours > maxPreviewHours {
		http.Error(w, "validade entre 1 hora e 30 dias (0 = permanente)", http.StatusBadRequest)
		return nil
	}
	if req.Hours > 0 {
		var gateway int
		_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM mesh_gateway WHERE account_id=$1 AND resource_id=$2`, c.config.ID, id).Scan(&gateway)
		if gateway > 0 {
			http.Error(w, "este recurso é a entrada pública do Bindnet (gateway da malha) e não pode expirar", http.StatusConflict)
			return nil
		}
	}
	var expires *time.Time
	if req.Hours > 0 {
		at := time.Now().Add(time.Duration(req.Hours) * time.Hour)
		expires = &at
	}
	result, err := s.db.ExecContext(r.Context(), `UPDATE pangolin_account_resources SET expires_at=$3 WHERE resource_id=$1 AND account_id=$2`, id, c.config.ID, expires)
	if err != nil {
		return fmt.Errorf("não foi possível guardar a validade")
	}
	if n, _ := result.RowsAffected(); n == 0 {
		http.Error(w, "este recurso não é gerido pelo Bindnet", http.StatusForbidden)
		return nil
	}
	s.record(r, "pangolin_resource_expiry", id)
	writeJSON(w, map[string]any{"resourceId": id, "expiresAt": expires})
	return nil
}

// resourceExpiries devolve resource_id -> expires_at das pre-visualizacoes.
func (s *service) resourceExpiries(ctx context.Context, account string) (map[int]time.Time, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT resource_id, expires_at FROM pangolin_account_resources WHERE account_id=$1 AND expires_at IS NOT NULL`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]time.Time{}
	for rows.Next() {
		var id int
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = at
	}
	return out, rows.Err()
}

// RunExpiryLoop remove as pre-visualizacoes expiradas a cada tick. Uma
// falha (Pangolin inacessivel) fica para o tick seguinte.
func (s *service) RunExpiryLoop(ctx context.Context, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.removeExpired(ctx)
		}
	}
}

func (s *service) removeExpired(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `SELECT account_id, resource_id FROM pangolin_account_resources WHERE expires_at IS NOT NULL AND expires_at <= CURRENT_TIMESTAMP`)
	if err != nil {
		return
	}
	type expired struct {
		account string
		id      int
	}
	var list []expired
	for rows.Next() {
		var e expired
		if rows.Scan(&e.account, &e.id) == nil {
			list = append(list, e)
		}
	}
	rows.Close()
	for _, e := range list {
		if !s.mutex.TryLock() {
			return // outra operacao Pangolin em curso: tenta no proximo tick
		}
		err := s.removeResource(ctx, e.account, e.id)
		s.mutex.Unlock()
		if err != nil {
			log.Printf("[backend] pre-visualizacao %d (conta %s) expirou mas nao foi removida: %v", e.id, e.account, err)
			continue
		}
		log.Printf("[backend] pre-visualizacao %d (conta %s) expirou e foi removida do Pangolin", e.id, e.account)
		if s.audit != nil {
			s.audit.Record(ctx, "pangolin_resource_expired", "sistema", map[string]any{"resourceId": e.id, "account": e.account})
		}
	}
}

func (s *service) removeResource(ctx context.Context, account string, id int) error {
	cfg, err := loadConfig(ctx, s.db, account)
	if err != nil {
		return err
	}
	if err := cfg.validate(); err != nil {
		return err
	}
	callCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	if err := newClient(cfg).remove(callCtx, "/public-resource/"+strconv.Itoa(id)); err != nil {
		return err
	}
	_, err = s.db.ExecContext(callCtx, `DELETE FROM pangolin_account_resources WHERE resource_id=$1 AND account_id=$2`, id, account)
	return err
}
