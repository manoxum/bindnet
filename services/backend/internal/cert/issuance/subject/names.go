package subject

import (
	"errors"
	"strings"
	"unicode"
)

const maxCertificateNameLength = 100

var errInvalidCertificateName = errors.New("nome do certificado invalido")

// NormalizeCertificateName valida o nome amigavel usado no Bindnet e no
// nginx-ui. Barras e caracteres de controle sao proibidos porque o nome
// tambem participa do caminho local usado para sincronizar os arquivos PEM.
func NormalizeCertificateName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" || len([]rune(name)) > maxCertificateNameLength || name == "." || name == ".." {
		return "", errInvalidCertificateName
	}
	for _, r := range name {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == '"' {
			return "", errInvalidCertificateName
		}
	}
	return name, nil
}
