package records

import (
	"net"
)

type record struct {
	Hostname          string  `json:"hostname"`
	Address           string  `json:"address"`
	ConfiguredAddress *string `json:"configuredAddress"`
	Source            string  `json:"source"`
	OriginTLD         *string `json:"originTld"`
	LoopbackOffset    int64   `json:"loopbackOffset"`
	CreatedAt         string  `json:"createdAt"`
}

// offsetToLoopback replica services/worker/dns/zones.go:offsetToLoopback -
// os 24 bits menos significativos do offset viram os tres ultimos
// octetos de um IP 127.0.0.0/8.
func offsetToLoopback(offset int64) string {
	b := uint32(offset) & 0xFFFFFF
	return net.IPv4(127, byte(b>>16), byte(b>>8), byte(b)).String()
}
