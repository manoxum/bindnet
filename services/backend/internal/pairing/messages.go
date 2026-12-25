package pairing

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// requestMessage e o pedido de emparelhamento (emissor -> recetor).
// Consume diz se o emissor quer usar os servicos do recetor.
type requestMessage struct {
	ID            string     `json:"id"`
	Fingerprint   string     `json:"fingerprint"`
	NodeName      string     `json:"nodeName"`
	Gateway       string     `json:"gateway,omitempty"`
	DiscoverPort  string     `json:"discoverPort"`
	Channels      []string   `json:"channels,omitempty"`
	PublicKey     string     `json:"publicKey"`
	CA            string     `json:"ca"`
	OfferEnabled  bool       `json:"offerEnabled"`
	OfferServices []string   `json:"offerServices"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	Consume       bool       `json:"consume"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	// Mobile: o emissor e o app Android, que nao recebe ligacoes; a aceitacao
	// fica guardada aqui para ele a ler (GET /{id}/accept).
	Mobile bool `json:"mobile,omitempty"`
}

// acceptMessage e a resposta do recetor que aceitou (assinada com a chave
// partilhada, derivada da PublicKey que vem nela).
type acceptMessage struct {
	Fingerprint   string     `json:"fingerprint"`
	NodeName      string     `json:"nodeName"`
	Gateway       string     `json:"gateway,omitempty"`
	Channels      []string   `json:"channels,omitempty"`
	PublicKey     string     `json:"publicKey"`
	CA            string     `json:"ca"`
	OfferEnabled  bool       `json:"offerEnabled"`
	OfferServices []string   `json:"offerServices"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	Consume       bool       `json:"consume"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
}

// identityMessage identifica o recetor na resposta ao pedido.
type identityMessage struct {
	Fingerprint string `json:"fingerprint"`
	NodeName    string `json:"nodeName"`
}

// statusMessage e o estado do emparelhamento visto pelo outro lado.
type statusMessage struct {
	State         string     `json:"state"`
	Fingerprint   string     `json:"fingerprint,omitempty"`
	OfferEnabled  bool       `json:"offerEnabled,omitempty"`
	OfferServices []string   `json:"offerServices,omitempty"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	Gateway       string     `json:"gateway,omitempty"`
	// Channels e CA so seguem em respostas assinadas (pedido verificado):
	// depois de aceite, e a forma de os dois lados atualizarem os canais.
	Channels []string `json:"channels,omitempty"`
	CA       string   `json:"ca,omitempty"`
	// Authenticated diz que a resposta veio com assinatura valida (so o
	// cliente o preenche).
	Authenticated bool `json:"-"`
}

var (
	fingerprintPattern = regexp.MustCompile(`^[a-f0-9]{16,128}$`)
	keyPattern         = regexp.MustCompile(`^[a-f0-9]{64}$`)
	uuidPattern        = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	servicePattern     = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	portPattern        = regexp.MustCompile(`^[0-9]{1,5}$`)
)

// cleanServices normaliza e valida a lista de nomes oferecidos.
func cleanServices(values []string) ([]string, error) {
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
		if len(name) > 253 || !servicePattern.MatchString(name) {
			return nil, fmt.Errorf("nome de serviço inválido: %q", value)
		}
		seen[name] = true
		result = append(result, name)
	}
	return result, nil
}

func validCA(raw string) error {
	block, _ := pem.Decode([]byte(raw))
	if block == nil || block.Type != "CERTIFICATE" {
		return errors.New("CA do outro Bindnet inválida")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !certificate.IsCA {
		return errors.New("CA do outro Bindnet inválida")
	}
	return nil
}

func cleanName(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 100 {
		value = value[:100]
	}
	return value
}

func validateRequest(m *requestMessage) error {
	m.ID = strings.ToLower(strings.TrimSpace(m.ID))
	switch {
	case !uuidPattern.MatchString(m.ID):
		return errors.New("identificador do pedido inválido")
	case !fingerprintPattern.MatchString(m.Fingerprint):
		return errors.New("fingerprint inválido")
	case !keyPattern.MatchString(m.PublicKey):
		return errors.New("chave pública inválida")
	case !portPattern.MatchString(m.DiscoverPort):
		return errors.New("porta de descoberta inválida")
	}
	m.NodeName = cleanName(m.NodeName)
	m.Gateway = normalizeGateway(m.Gateway)
	m.Channels = cleanChannels(m.Channels)
	services, err := cleanServices(m.OfferServices)
	if err != nil {
		return err
	}
	m.OfferServices = services
	if m.OfferReshare, err = cleanReshare(m.OfferReshare, services); err != nil {
		return err
	}
	return validCA(m.CA)
}

func validateAccept(m *acceptMessage) error {
	if !fingerprintPattern.MatchString(m.Fingerprint) || !keyPattern.MatchString(m.PublicKey) {
		return errors.New("identidade do outro Bindnet inválida")
	}
	m.NodeName = cleanName(m.NodeName)
	m.Gateway = normalizeGateway(m.Gateway)
	m.Channels = cleanChannels(m.Channels)
	services, err := cleanServices(m.OfferServices)
	if err != nil {
		return err
	}
	m.OfferServices = services
	if m.OfferReshare, err = cleanReshare(m.OfferReshare, services); err != nil {
		return err
	}
	return validCA(m.CA)
}
