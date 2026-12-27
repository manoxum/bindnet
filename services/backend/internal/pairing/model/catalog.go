package model

import (
	"context"
	"strings"
)

// Origens de um nome resolvido por este computador.
const (
	NameLocal   = "local"
	NameExposed = "exposed"
	NameMesh    = "mesh"
)

// ResolvedName e um nome que o nginx deste computador atende. Com Subdomains
// atende tambem tudo abaixo dele; TLS diz se tem site em HTTPS.
type ResolvedName struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Subdomains bool   `json:"subdomains"`
	TLS        bool   `json:"tls"`
}

// Covers informa se este nome atende host.
func (n ResolvedName) Covers(host string) bool {
	return host == n.Name || (n.Subdomains && strings.HasSuffix(host, "."+n.Name))
}

// Catalog devolve os nomes que este computador resolve (ver meshtunnel).
type Catalog func(context.Context) ([]ResolvedName, error)

// Found e um Bindnet visto na rede (busca do worker).
type Found struct {
	Address     string `json:"address"`
	Fingerprint string `json:"fingerprint"`
	NodeName    string `json:"nodeName"`
}

// Locator procura Bindnets na rede (ver cmd/backend).
type Locator func(ctx context.Context) ([]Found, error)
