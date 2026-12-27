package protocol

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"regexp"
	"strings"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
)

var (
	// FingerprintPattern, KeyPattern e UUIDPattern validam a identidade recebida.
	FingerprintPattern = regexp.MustCompile(`^[a-f0-9]{16,128}$`)
	KeyPattern         = regexp.MustCompile(`^[a-f0-9]{64}$`)
	UUIDPattern        = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

func ValidCA(raw string) error {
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

func ValidateRequest(m *RequestMessage) error {
	m.ID = strings.ToLower(strings.TrimSpace(m.ID))
	switch {
	case !UUIDPattern.MatchString(m.ID):
		return errors.New("identificador do pedido inválido")
	case !FingerprintPattern.MatchString(m.Fingerprint):
		return errors.New("fingerprint inválido")
	case !KeyPattern.MatchString(m.PublicKey):
		return errors.New("chave pública inválida")
	case !netaddr.PortPattern.MatchString(m.DiscoverPort):
		return errors.New("porta de descoberta inválida")
	}
	m.NodeName = model.CleanName(m.NodeName)
	m.Gateway = netaddr.NormalizeGateway(m.Gateway)
	m.Channels = netaddr.Clean(m.Channels)
	services, err := model.CleanServices(m.OfferServices)
	if err != nil {
		return err
	}
	m.OfferServices = services
	if m.OfferReshare, err = model.CleanReshare(m.OfferReshare, services); err != nil {
		return err
	}
	return ValidCA(m.CA)
}

func ValidateAccept(m *AcceptMessage) error {
	if !FingerprintPattern.MatchString(m.Fingerprint) || !KeyPattern.MatchString(m.PublicKey) {
		return errors.New("identidade do outro Bindnet inválida")
	}
	m.NodeName = model.CleanName(m.NodeName)
	m.Gateway = netaddr.NormalizeGateway(m.Gateway)
	m.Channels = netaddr.Clean(m.Channels)
	services, err := model.CleanServices(m.OfferServices)
	if err != nil {
		return err
	}
	m.OfferServices = services
	if m.OfferReshare, err = model.CleanReshare(m.OfferReshare, services); err != nil {
		return err
	}
	return ValidCA(m.CA)
}
