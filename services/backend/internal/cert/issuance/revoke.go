package issuance

import (
	"database/sql"
	"errors"
)

var errCertificateNotRevoked = errors.New("certificado ainda nao foi revogado")

// revokeCertificate seta revoked_at em vez de deletar a linha -
// mantem o historico visivel na listagem (com status "revogado").
// A operacao e idempotente para permitir nova tentativa de limpeza do
// nginx-ui caso a primeira remocao externa falhe depois da revogacao local.
func revokeCertificate(db *sql.DB, id string) (string, error) {
	var name string
	if err := db.QueryRow(`SELECT name FROM certificates WHERE id = $1`, id).Scan(&name); err != nil {
		return "", err
	}
	_, err := db.Exec(`UPDATE certificates SET revoked_at = COALESCE(revoked_at, now()) WHERE id = $1`, id)
	return name, err
}

func revokedCertificateNameByID(db *sql.DB, id string) (string, error) {
	var name string
	var revokedAt sql.NullTime
	err := db.QueryRow(`SELECT name, revoked_at FROM certificates WHERE id = $1`, id).Scan(&name, &revokedAt)
	if err != nil {
		return "", err
	}
	if !revokedAt.Valid {
		return "", errCertificateNotRevoked
	}
	return name, nil
}

func permanentlyDeleteCertificate(db *sql.DB, id string) error {
	result, err := db.Exec(`DELETE FROM certificates WHERE id = $1 AND revoked_at IS NOT NULL`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
