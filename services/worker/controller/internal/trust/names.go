package trust

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"os"
	"path/filepath"
)

// names.go decide onde (ficheiro do sistema) e com que apelido (NSS dos
// navegadores) cada CA e instalada. Antes havia um unico caminho e um
// unico apelido: instalar a CA de um Bindnet remoto (aba Certificado)
// apagava a CA deste no e todos os sites locais deixavam de ser
// confiaveis. Agora cada CA tem o seu nome, derivado da impressao
// digital SHA-256; a CA ja instalada no caminho antigo mantem-no.

type caTarget struct {
	Path     string
	Nickname string
}

func caFingerprint(certificatePEM string) (string, bool) {
	block, _ := pem.Decode([]byte(certificatePEM))
	if block == nil {
		return "", false
	}
	if _, err := x509.ParseCertificate(block.Bytes); err != nil {
		return "", false
	}
	sum := sha256.Sum256(block.Bytes)
	return hex.EncodeToString(sum[:]), true
}

// caInstallTarget devolve o destino da CA. legacyPath e o caminho antigo
// (unico); se ja guarda esta mesma CA, continua a ser usado com o apelido
// antigo, para reinstalar sem duplicar.
func caInstallTarget(certificatePEM, legacyPath string) caTarget {
	fingerprint, ok := caFingerprint(certificatePEM)
	if !ok {
		return caTarget{Path: legacyPath, Nickname: caNickname}
	}
	if existing, err := os.ReadFile(legacyPath); err == nil {
		if installed, ok := caFingerprint(string(existing)); ok && installed == fingerprint {
			return caTarget{Path: legacyPath, Nickname: caNickname}
		}
	}
	short := fingerprint[:16]
	return caTarget{
		Path:     filepath.Join(filepath.Dir(legacyPath), "bindnet-ca-"+short+".crt"),
		Nickname: "Bindnet CA " + short,
	}
}
