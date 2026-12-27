// Package wire e o protocolo HTTP de descoberta entre Bindnets: formatos e cliente.
package wire

// AdvertisedRoute e o formato trocado entre peers via HTTP - so o
// essencial pra reconstruir o vetor de distancia do lado de quem recebe;
// "nextHop"/"source"/"state" sao sempre recalculados localmente por quem
// recebe, nunca repassados como vieram.
type AdvertisedRoute struct {
	Domain           string `json:"domain"`
	Owner            string `json:"owner"`
	OwnerFingerprint string `json:"ownerFingerprint,omitempty"`
	OwnerGateway     string `json:"ownerGateway,omitempty"`
	Distance         int    `json:"distance"`
}

type Info struct {
	NodeName    string   `json:"nodeName"`
	Fingerprint string   `json:"fingerprint"`
	Domains     []string `json:"domains"`
	// Gateway e a entrada publica (Pangolin) deste no: a busca na rede
	// mostra-a e os vizinhos podem adiciona-la como canal.
	Gateway string `json:"gateway,omitempty"`
	// Version e a versao deste no: a busca na rede so oferece versoes
	// compativeis com a de quem procura.
	Version string `json:"version,omitempty"`
	// MinCompatible e a versao mais antiga com que este no ainda interopera.
	MinCompatible string `json:"minCompatible,omitempty"`
}
