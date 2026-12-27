package model

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ServicePattern e um nome de servico valido (FQDN em minusculas).
var ServicePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// cleanServices normaliza e valida a lista de nomes oferecidos.
func CleanServices(values []string) ([]string, error) {
	if len(values) > 200 {
		return nil, errors.New("serviços demais na oferta")
	}
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		name := strings.ToLower(strings.Trim(strings.TrimSpace(value), "."))
		if name == "" || seen[name] {
			continue
		}
		if len(name) > 253 || !ServicePattern.MatchString(name) {
			return nil, fmt.Errorf("nome de serviço inválido: %q", value)
		}
		seen[name] = true
		result = append(result, name)
	}
	return result, nil
}

func CleanName(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 100 {
		value = value[:100]
	}
	return value
}

// cleanReshare normaliza a lista e deixa so os nomes cobertos pela oferta.
func CleanReshare(reshare, offered []string) ([]string, error) {
	cleaned, err := CleanServices(reshare)
	if err != nil {
		return nil, err
	}
	kept := []string{}
	for _, name := range cleaned {
		if coveredBy(name, offered) {
			kept = append(kept, name)
		}
	}
	return kept, nil
}

func NewID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
