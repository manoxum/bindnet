// certificates.go emite/lista/revoga certificados assinados pela CA
// local (authority/ca.go), sob demanda via API (nunca automaticamente por SNI, ao
// contrario do antigo services/worker/cert-proxy). Os parametros
// criptograficos e a validacao de dominio sao os mesmos do cert-proxy
// original - so o gatilho (request HTTP explicito em vez de handshake
// TLS) e o armazenamento (Postgres em vez de arquivo) mudaram.
package issuance

import (
	"database/sql"
	"strings"
	"time"
)

type CertificateResponse struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Domain           string   `json:"domain"`
	CommonName       string   `json:"commonName"`
	DNSNames         []string `json:"dnsNames,omitempty"`
	IPAddresses      []string `json:"ipAddresses,omitempty"`
	IssuedAt         string   `json:"issuedAt"`
	ExpiresAt        string   `json:"expiresAt"`
	ValidityQuantity int      `json:"validityQuantity"`
	ValidityUnit     string   `json:"validityUnit"`
	RevokedAt        *string  `json:"revokedAt,omitempty"`
}

func listCertificates(db *sql.DB, revoked bool) ([]CertificateResponse, error) {
	revokedFilter := `revoked_at IS NULL`
	if revoked {
		revokedFilter = `revoked_at IS NOT NULL`
	}
	rows, err := db.Query(
		`SELECT id, name, domain, common_name, COALESCE(array_to_string(dns_names, ','), ''), COALESCE(array_to_string(ip_addresses, ','), ''), issued_at, expires_at, validity_quantity, validity_unit, revoked_at
		 FROM certificates
		 WHERE ` + revokedFilter + `
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []CertificateResponse{}
	for rows.Next() {
		var r CertificateResponse
		var dnsNames, ipAddresses string
		var issuedAt, expiresAt time.Time
		var revokedAt sql.NullTime
		if err := rows.Scan(&r.ID, &r.Name, &r.Domain, &r.CommonName, &dnsNames, &ipAddresses, &issuedAt, &expiresAt, &r.ValidityQuantity, &r.ValidityUnit, &revokedAt); err != nil {
			return nil, err
		}
		r.DNSNames = splitNonEmpty(dnsNames)
		r.IPAddresses = splitNonEmpty(ipAddresses)
		r.IssuedAt = issuedAt.Format(time.RFC3339)
		r.ExpiresAt = expiresAt.Format(time.RFC3339)
		if revokedAt.Valid {
			formatted := revokedAt.Time.Format(time.RFC3339)
			r.RevokedAt = &formatted
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func certificatePEMByID(db *sql.DB, id string) (name, certificatePEM string, err error) {
	err = db.QueryRow(`SELECT name, certificate_pem FROM certificates WHERE id = $1`, id).Scan(&name, &certificatePEM)
	return name, certificatePEM, err
}

// splitNonEmpty separa valores de array_to_string(coluna, ',') - retorna
// nil (em vez de []string{""}) quando a coluna original era um array
// Postgres vazio ou nulo.
func splitNonEmpty(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

func ActiveCertificateUsesName(db *sql.DB, name string) (bool, error) {
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM certificates WHERE name = $1 AND revoked_at IS NULL)`,
		name,
	).Scan(&exists)
	return exists, err
}
