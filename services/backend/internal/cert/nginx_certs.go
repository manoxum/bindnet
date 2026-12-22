// nginx_certs.go grava os certificados emitidos pela CA local direto na
// arvore de configuracao do nginx de borda (volume nginx_config, montado
// em /nginx-config no backend): /etc/nginx/ssl/<nome>/server.crt|key.
// Substitui o antigo sync com o nginx-ui (API + database.db), removido
// junto com o servico nginx-ui - o nginx de borda e um nginx simples, so
// le os arquivos.
package cert

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const nginxContainerConfigPath = "/etc/nginx"

// nginxBackendConfigPath e variavel so para os testes apontarem a uma
// pasta temporaria.
var nginxBackendConfigPath = "/nginx-config"

// syncCertificateToNginx escreve certificado e chave nos caminhos que os
// sites gerados pelo Bindnet referenciam. sanDomains fica so para o log.
func syncCertificateToNginx(_ *sql.DB, name string, sanDomains []string, certificatePEM, privateKeyPEM string) error {
	certPath, keyPath := nginxCertificatePaths(name)
	hostCertPath := nginxContainerPathToBackendPath(certPath)
	hostKeyPath := nginxContainerPathToBackendPath(keyPath)
	if err := os.MkdirAll(filepath.Dir(hostCertPath), 0755); err != nil {
		return err
	}
	if err := writeFileAtomic(hostCertPath, []byte(certificatePEM), 0644); err != nil {
		return err
	}
	if err := writeFileAtomic(hostKeyPath, []byte(privateKeyPEM), 0600); err != nil {
		return err
	}
	log.Printf("[backend] certificado %s gravado no nginx (%d nome(s))", name, len(sanDomains))
	return nil
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// removeCertificateFromNginx apaga os arquivos do certificado no nginx.
func removeCertificateFromNginx(name string) error {
	certPath, _ := nginxCertificatePaths(name)
	if err := os.RemoveAll(filepath.Dir(nginxContainerPathToBackendPath(certPath))); err != nil {
		return err
	}
	log.Printf("[backend] arquivos do certificado %s removidos do nginx", name)
	return nil
}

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
		if err := syncCertificateToNginx(db, name, sanDomains, certificatePEM, privateKeyPEM); err != nil {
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

func nginxCertificatePaths(name string) (certPath, keyPath string) {
	dir := filepath.ToSlash(filepath.Join(nginxContainerConfigPath, "ssl", nginxCertificateDirName(name)))
	return dir + "/server.crt", dir + "/server.key"
}

func nginxContainerPathToBackendPath(path string) string {
	return filepath.Join(nginxBackendConfigPath, strings.TrimPrefix(path, nginxContainerConfigPath))
}

// nginxCertificateDirName sanitiza ":" (porta) e "*" (curinga) para uso
// como nome de diretorio.
func nginxCertificateDirName(name string) string {
	return strings.NewReplacer(":", "_", "*", "_").Replace(name)
}
