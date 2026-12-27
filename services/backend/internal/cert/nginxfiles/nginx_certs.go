// nginx_certs.go grava os certificados emitidos pela CA local direto na
// arvore de configuracao do nginx de borda (volume nginx_config, montado
// em /nginx-config no backend): /etc/nginx/ssl/<nome>/server.crt|key.
// Substitui o antigo sync com o nginx-ui (API + database.db), removido
// junto com o servico nginx-ui - o nginx de borda e um nginx simples, so
// le os arquivos.
package nginxfiles

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const nginxContainerConfigPath = "/etc/nginx"

// BackendConfigPath e variavel so para os testes apontarem a uma
// pasta temporaria.
var BackendConfigPath = "/nginx-config"

// SyncCertificate escreve certificado e chave nos caminhos que os
// sites gerados pelo Bindnet referenciam. sanDomains fica so para o log.
func SyncCertificate(_ *sql.DB, name string, sanDomains []string, certificatePEM, privateKeyPEM string) error {
	certPath, keyPath := CertificatePaths(name)
	hostCertPath := BackendPath(certPath)
	hostKeyPath := BackendPath(keyPath)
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

// RemoveCertificate apaga os arquivos do certificado no nginx.
func RemoveCertificate(name string) error {
	certPath, _ := CertificatePaths(name)
	if err := os.RemoveAll(filepath.Dir(BackendPath(certPath))); err != nil {
		return err
	}
	log.Printf("[backend] arquivos do certificado %s removidos do nginx", name)
	return nil
}

func CertificatePaths(name string) (certPath, keyPath string) {
	dir := filepath.ToSlash(filepath.Join(nginxContainerConfigPath, "ssl", nginxCertificateDirName(name)))
	return dir + "/server.crt", dir + "/server.key"
}

func BackendPath(path string) string {
	return filepath.Join(BackendConfigPath, strings.TrimPrefix(path, nginxContainerConfigPath))
}

// nginxCertificateDirName sanitiza ":" (porta) e "*" (curinga) para uso
// como nome de diretorio.
func nginxCertificateDirName(name string) string {
	return strings.NewReplacer(":", "_", "*", "_").Replace(name)
}
