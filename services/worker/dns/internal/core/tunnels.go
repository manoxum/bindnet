package core

import "strings"

// SetTunnels troca as zonas remotas com tunel local ativo.
func (c *Config) SetTunnels(domains []string) {
	set := make(map[string]bool, len(domains))
	for _, domain := range domains {
		set[strings.TrimSuffix(strings.ToLower(domain), ".")] = true
	}
	c.tunnels.Store(&set)
}

// Tunneled informa se name (ou uma zona acima dele) tem tunel local ativo:
// nesse caso o nome resolve para um IP deste no e o nginx local reparte o
// pedido pelos canais do Bindnet remoto.
func (c *Config) Tunneled(name string) bool {
	set := c.tunnels.Load()
	if set == nil || len(*set) == 0 {
		return false
	}
	labels := strings.Split(strings.TrimSuffix(strings.ToLower(name), "."), ".")
	for i := range labels {
		if (*set)[strings.Join(labels[i:], ".")] {
			return true
		}
	}
	return false
}
