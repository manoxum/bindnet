package publication

import (
	"fmt"
	"net"
	"strings"
)

func ValidLocalDomain(value string) bool {
	if len(value) > 253 || !strings.Contains(value, ".") || net.ParseIP(value) != nil {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 || !SubdomainPattern.MatchString(label) {
			return false
		}
	}
	return true
}

// Request contém só o domínio local; IP e portas são definidos pelo Bindnet.
type Request struct {
	Name        string `json:"name"`
	DomainID    string `json:"domainId"`
	Subdomain   string `json:"subdomain"`
	LocalDomain string `json:"localDomain"`
	Method      string `json:"method"`
	SiteID      int    `json:"siteId"`
}

func (input Request) Resource(siteID int) (ResourceRequest, error) {
	method := input.Method
	if method == "" {
		method = "https"
	}
	port := 443
	if method == "http" {
		port = 80
	}
	value := ResourceRequest{Name: strings.TrimSpace(input.Name), Mode: "http", SiteID: siteID, DomainID: input.DomainID, Subdomain: strings.TrimSpace(input.Subdomain), LocalDomain: strings.ToLower(strings.TrimSuffix(strings.TrimSpace(input.LocalDomain), ".")), Method: method, IP: "127.0.0.1", Port: port}
	if value.LocalDomain == "" {
		return value, fmt.Errorf("informe o domínio DNS local servido pelo nginx")
	}
	if method != "http" && method != "https" {
		return value, fmt.Errorf("selecione HTTP ou HTTPS para o nginx local")
	}
	return value, value.Validate()
}
