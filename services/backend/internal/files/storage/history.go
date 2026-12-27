package storage

import (
	"context"
	"log"
	"time"
)

// HistoryRow e uma entrada do historico de ficheiros (tabela file_history).
type HistoryRow struct {
	ID        string    `json:"id"`
	Direction string    `json:"direction"`
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	Size      int64     `json:"sizeBytes"`
	Items     int       `json:"items"`
	Remote    string    `json:"remote"`
	Bytes     int64     `json:"bytes"`
	Status    string    `json:"status"`
	Origin    string    `json:"origin"`
	CreatedAt time.Time `json:"createdAt"`
}

// LogHistory regista um evento; falhas ficam so no log (o historico nunca
// pode impedir uma transferencia). Usa contexto proprio porque o pedido ja
// pode ter sido cancelado (cliente que abortou a descarga).
func (s *Service) LogHistory(row HistoryRow) {
	if s.DB == nil {
		return
	}
	if row.Kind == "" {
		row.Kind = "file"
	}
	if row.Items < 1 {
		row.Items = 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO file_history (direction, kind, name, size_bytes, items, remote, bytes, status, origin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		row.Direction, row.Kind, row.Name, row.Size, row.Items, row.Remote, row.Bytes, row.Status, row.Origin)
	if err != nil {
		log.Printf("[backend] ficheiros: falha a registar o historico: %v", err)
	}
}

func (s *Service) listHistory(ctx context.Context, direction string, limit int) ([]HistoryRow, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, direction, kind, name, size_bytes, items, remote, bytes, status, origin, created_at
		FROM file_history WHERE direction = $1 ORDER BY created_at DESC LIMIT $2`, direction, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HistoryRow{}
	for rows.Next() {
		var h HistoryRow
		if err := rows.Scan(&h.ID, &h.Direction, &h.Kind, &h.Name, &h.Size, &h.Items, &h.Remote, &h.Bytes, &h.Status, &h.Origin, &h.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
