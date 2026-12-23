package providers

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"strings"
	"time"
)

type leapMaterial struct {
	ca, certificate, key string
	expiresAt            time.Time
}

// LEAP v3 serve a CA por HTTPS separado; v5 inclui a CA dos servidores no
// mesmo PEM da credencial. A CA do cliente pode ser distinta da CA do servidor.
func parseLEAPMaterial(ca, bundle string, now time.Time) (leapMaterial, error) {
	material := leapMaterial{}
	normalized, err := unwrapLEAPBundle(bundle)
	if err != nil {
		return material, err
	}
	bundle = normalized
	parse := func(raw string, caOnly bool) error {
		rest := []byte(raw)
		for strings.TrimSpace(string(rest)) != "" {
			rest = []byte(strings.TrimSpace(string(rest)))
			if !strings.HasPrefix(string(rest), "-----BEGIN ") {
				return fmt.Errorf("conteúdo inesperado fora dos blocos PEM")
			}
			block, tail := pem.Decode(rest)
			if block == nil {
				return fmt.Errorf("credencial PEM inválida")
			}
			rest = tail
			encoded := string(pem.EncodeToMemory(block))
			switch block.Type {
			case "CERTIFICATE":
				cert, err := x509.ParseCertificate(block.Bytes)
				if err != nil {
					return fmt.Errorf("certificado inválido")
				}
				if now.Before(cert.NotBefore) || !now.Add(5*time.Minute).Before(cert.NotAfter) {
					return fmt.Errorf("certificado expirado, ainda não válido ou perto de expirar")
				}
				if material.expiresAt.IsZero() || cert.NotAfter.Before(material.expiresAt) {
					material.expiresAt = cert.NotAfter
				}
				if cert.IsCA {
					if material.ca != "" {
						return fmt.Errorf("CA duplicada na credencial")
					}
					material.ca = encoded
				} else {
					if caOnly || material.certificate != "" {
						return fmt.Errorf("certificado de cliente inesperado ou duplicado")
					}
					material.certificate = encoded
				}
			case "PRIVATE KEY", "RSA PRIVATE KEY", "EC PRIVATE KEY":
				if caOnly || material.key != "" {
					return fmt.Errorf("chave privada inesperada ou duplicada")
				}
				material.key = encoded
			default:
				return fmt.Errorf("bloco PEM não suportado")
			}
		}
		return nil
	}
	if err := parse(ca, true); err != nil {
		return material, err
	}
	if err := parse(bundle, false); err != nil {
		return material, err
	}
	if material.ca == "" || material.certificate == "" || material.key == "" {
		return material, fmt.Errorf("CA, certificado e chave do cliente são obrigatórios")
	}
	if _, err := tls.X509KeyPair([]byte(material.certificate), []byte(material.key)); err != nil {
		return material, fmt.Errorf("certificado e chave do cliente não correspondem")
	}
	return material, nil
}
