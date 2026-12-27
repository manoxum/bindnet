package issuance

import (
	"database/sql"
	"log"

	"bindnet/backend/internal/cert/nginxfiles"
)

// SyncIssuedCertificatesToNginx roda no boot do backend e regrava os
// certificados ativos - cobre um volume nginx_config recriado ou a troca
// do nginx-ui pelo nginx simples.
func SyncIssuedCertificatesToNginx(db *sql.DB) error {
	rows, err := db.Query(
		`SELECT name, COALESCE(array_to_string(dns_names, ','), ''), COALESCE(array_to_string(ip_addresses, ','), ''), certificate_pem, private_key_pem
		 FROM certificates
		 WHERE revoked_at IS NULL
		 ORDER BY created_at ASC`,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	count, failures := 0, 0
	for rows.Next() {
		var name, dnsNames, ipAddresses, certificatePEM, privateKeyPEM string
		if err := rows.Scan(&name, &dnsNames, &ipAddresses, &certificatePEM, &privateKeyPEM); err != nil {
			return err
		}
		count++
		sanDomains := append(splitNonEmpty(dnsNames), splitNonEmpty(ipAddresses)...)
		if err := nginxfiles.SyncCertificate(db, name, sanDomains, certificatePEM, privateKeyPEM); err != nil {
			failures++
			log.Printf("[backend] falha ao gravar certificado existente %s no nginx: %v", name, err)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count > 0 {
		log.Printf("[backend] sync inicial de certificados no nginx concluido: total=%d falhas=%d", count, failures)
	}
	return nil
}
