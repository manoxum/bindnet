// Package commstore guarda as regras de comunicacao entre clientes e zonas.
package commstore

import (
	"time"
)

const (
	CommEndpointDevice  = "device"
	CommEndpointProfile = "profile"
	CommEndpointAny     = "any"

	CommDirectionTo   = "to"
	CommDirectionBoth = "both"

	CommActionAllow = "allow"
	CommActionDeny  = "deny"

	// Zonas do firewall - qual caminho de trafego a regra governa.
	CommZoneClients = "clients"
	CommZoneWAN     = "wan"
	CommZoneLocal   = "local"

	CommProtocolAny  = "any"
	CommProtocolTCP  = "tcp"
	CommProtocolUDP  = "udp"
	CommProtocolICMP = "icmp"
)

type CommRule struct {
	ID         string    `json:"id"`
	Zone       string    `json:"zone"`
	SourceKind string    `json:"sourceKind"`
	SourceRef  string    `json:"sourceRef"`
	TargetKind string    `json:"targetKind"`
	TargetRef  *string   `json:"targetRef"`
	Direction  string    `json:"direction"`
	Protocol   string    `json:"protocol"`
	DstPorts   *string   `json:"dstPorts"`
	DstHost    *string   `json:"dstHost"`
	Action     string    `json:"action"`
	Enabled    bool      `json:"enabled"`
	Note       *string   `json:"note"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CommRuleRequest struct {
	Zone       string  `json:"zone"`
	SourceKind string  `json:"sourceKind"`
	SourceRef  string  `json:"sourceRef"`
	TargetKind string  `json:"targetKind"`
	TargetRef  *string `json:"targetRef"`
	Direction  string  `json:"direction"`
	Protocol   string  `json:"protocol"`
	DstPorts   *string `json:"dstPorts"`
	DstHost    *string `json:"dstHost"`
	Action     string  `json:"action"`
	Enabled    *bool   `json:"enabled"`
	Note       *string `json:"note"`
}
