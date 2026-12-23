package notify

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// Centro de notificacoes do painel: cada evento fica numa tabela curta (o
// sino do painel le-a) e, se `external`, segue tambem para ntfy/Telegram.
// Eventos frequentes (ex.: descargas de ficheiros) vao so para o sino.

const (
	feedKeepDays = 30
	feedKeepMax  = 500
)

// Kinds conhecidos (o painel escolhe o icone por eles).
const (
	KindMesh    = "mesh"
	KindPairing = "pairing"
	KindFiles   = "files"
	KindSystem  = "system"
)

// Item e uma linha do centro de notificacoes.
type Item struct {
	ID        int64     `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Link      string    `json:"link"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}

// Publish regista o evento no sino do painel e, com external, envia-o aos
// canais configurados. Falhas so ficam no log: nunca interrompem quem o pediu.
func Publish(ctx context.Context, db *sql.DB, kind, title, message, link string, external bool) {
	if db == nil {
		return
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO panel_notifications (kind, title, message, link) VALUES ($1, $2, $3, $4)`, kind, title, message, link); err != nil {
		log.Printf("[backend] notificacao %q: falha ao guardar no painel: %v", title, err)
	} else {
		trim(ctx, db)
	}
	if external {
		Send2(ctx, db, title, message)
	}
}

// trim mantem so os ultimos feedKeepDays dias e feedKeepMax linhas.
func trim(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `
		DELETE FROM panel_notifications
		WHERE created_at < CURRENT_TIMESTAMP - make_interval(days => $1)
		   OR id <= (SELECT COALESCE(MAX(id), 0) - $2 FROM panel_notifications)`, feedKeepDays, feedKeepMax)
}

// List devolve as mais recentes e o total por ler.
func List(ctx context.Context, db *sql.DB, limit int) ([]Item, int, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, kind, title, message, link, created_at, read_at IS NOT NULL
		FROM panel_notifications ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Kind, &it.Title, &it.Message, &it.Link, &it.CreatedAt, &it.Read); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var unread int
	err = db.QueryRowContext(ctx, `SELECT count(*) FROM panel_notifications WHERE read_at IS NULL`).Scan(&unread)
	return items, unread, err
}

// MarkRead marca as indicadas (ou todas, se ids for vazio) como lidas.
func MarkRead(ctx context.Context, db *sql.DB, ids []int64) error {
	if len(ids) == 0 {
		_, err := db.ExecContext(ctx, `UPDATE panel_notifications SET read_at = CURRENT_TIMESTAMP WHERE read_at IS NULL`)
		return err
	}
	for _, id := range ids {
		if _, err := db.ExecContext(ctx, `UPDATE panel_notifications SET read_at = CURRENT_TIMESTAMP WHERE id = $1 AND read_at IS NULL`, id); err != nil {
			return err
		}
	}
	return nil
}

func Clear(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `DELETE FROM panel_notifications`)
	return err
}
