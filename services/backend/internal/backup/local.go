package backup

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// localBackups lista as copias guardadas em disco no servidor.
func (s *Service) localBackups(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, size_bytes, created_at FROM backup_runs WHERE destination = 'local' ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, size int64
		var name string
		var created time.Time
		if err := rows.Scan(&id, &name, &size, &created); err != nil {
			return nil, err
		}
		list = append(list, map[string]any{"id": fmt.Sprint(id), "name": name, "sizeBytes": size, "createdAt": created})
	}
	return list, rows.Err()
}

var errNotFound = errors.New("copia nao encontrada")

func (s *Service) readLocal(ctx context.Context, id string) (string, []byte, error) {
	var name, ref string
	if err := s.db.QueryRowContext(ctx, `SELECT name, ref FROM backup_runs WHERE destination = 'local' AND id::text = $1`, id).Scan(&name, &ref); err != nil {
		return "", nil, errNotFound
	}
	data, err := s.local.Read(ctx, ref)
	return name, data, err
}
