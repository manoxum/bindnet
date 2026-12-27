package tunnels

import (
	"bindnet/backend/internal/meshtunnel/sites"
)

const siteFilePrefix = "bindnet-tunnel-"

func siteFileName(domain string) string { return siteFilePrefix + domain }

// SiteContent devolve o site de tunel gravado (vazio se nao existir).
func SiteContent(root, domain string) string {
	return sites.Content(root, siteFileName(domain))
}

// WriteSite grava o site do tunel de domain (ver Write).
func WriteSite(root, domain, content string) error {
	return sites.Write(root, siteFileName(domain), content)
}

func RemoveSite(root, domain string) error {
	return sites.Remove(root, siteFileName(domain))
}
