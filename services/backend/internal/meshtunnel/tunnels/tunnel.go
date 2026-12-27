package tunnels

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Tunnel e uma zona remota servida pelo nginx local. Names sao todos os
// nomes anunciados que o site cobre (a zona e os que estao dentro dela),
// para o certificado ter nome e *.nome de cada um: uma exposicao de zona
// do outro no (flowcore.ahmed.bnet.com) atende app.flowcore.ahmed.bnet.com,
// que *.ahmed.bnet.com nao cobre.
type Tunnel struct {
	Domain string   `json:"domain"`
	Owner  string   `json:"owner"`
	Hops   []string `json:"hops"`
	// Gateway e a entrada publica (Pangolin) do dono: o site usa-a quando
	// nenhum canal direto responde, ou sempre, quando nao ha canal direto.
	Gateway string   `json:"gateway,omitempty"`
	Names   []string `json:"names,omitempty"`
	// Pairing e o emparelhamento com o dono; Token vai no cabecalho
	// X-Bindnet-Pairing e PeerCA (caminho no nginx) verifica o TLS dos
	// canais diretos. Nunca saem na API.
	Pairing string `json:"pairing,omitempty"`
	Token   string `json:"-"`
	PeerCA  string `json:"-"`
}

type RemoteRoute struct {
	Domain   string
	Owner    string
	OwnerFP  string
	NextHop  string
	NextHops []string
	Gateway  string
	Source   string
	State    string
}

// CertificateDomains devolve nome e *.nome de cada nome coberto.
func CertificateDomains(tunnel Tunnel) []string {
	names := tunnel.Names
	if len(names) == 0 {
		names = []string{tunnel.Domain}
	}
	domains := make([]string, 0, 2*len(names))
	for _, name := range names {
		domains = append(domains, name, "*."+name)
	}
	return domains
}

// CertificateName identifica o certificado pelo conjunto de nomes: quando a
// cobertura muda (nova exposicao no outro no) sai um certificado novo, em
// vez de o antigo ser recusado por nao cobrir o nome novo.
func CertificateName(tunnel Tunnel) string {
	sum := sha256.Sum256([]byte(strings.Join(CertificateDomains(tunnel), ",")))
	return tunnel.Domain + "-" + hex.EncodeToString(sum[:4])
}
