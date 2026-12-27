package api

import "time"

type Target struct {
	TargetID int    `json:"targetId"`
	SiteID   int    `json:"siteId"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	Method   string `json:"method"`
	Enabled  bool   `json:"enabled"`
}

type Resource struct {
	DomainID    string   `json:"domainId"`
	Subdomain   string   `json:"subdomain"`
	ResourceID  int      `json:"resourceId"`
	Name        string   `json:"name"`
	LocalDomain string   `json:"localDomain,omitempty"`
	Mode        string   `json:"mode"`
	FullDomain  string   `json:"fullDomain"`
	ProxyPort   *int     `json:"proxyPort"`
	Enabled     bool     `json:"enabled"`
	SSO         bool     `json:"sso"`
	Managed     bool     `json:"managed"`
	Targets     []Target `json:"targets"`
	// ExpiresAt marca um link de pre-visualizacao (removido ao expirar).
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

type Domain struct {
	DomainID   string `json:"domainId"`
	BaseDomain string `json:"baseDomain"`
	Verified   bool   `json:"verified"`
	Type       string `json:"type"`
}
