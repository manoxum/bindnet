package netaddr

import (
	"context"
	"net"
	"sync"
	"time"
)

// hostFromNginx e o IP do computador na ponte "proxy": e por ele que o
// nginx ve os pedidos do browser local.
const hostFromNginx = "10.91.0.1"

var ownIPs struct {
	mu    sync.Mutex
	set   map[string]bool
	until time.Time
}

// IsHostOwn e HostOwnIP (trocavel nos testes, onde os dois nos correm no
// mesmo computador).
var IsHostOwn = HostOwnIP

// HostOwnIP informa se ip e deste computador (o backend corre na rede do
// host: as interfaces incluem as pontes Docker por onde o nginx ve os
// pedidos locais).
func HostOwnIP(ip net.IP) bool {
	if ip.IsLoopback() {
		return true
	}
	ownIPs.mu.Lock()
	defer ownIPs.mu.Unlock()
	if time.Now().After(ownIPs.until) {
		ownIPs.set = map[string]bool{hostFromNginx: true}
		if info, ok := LookupHost(context.Background(), ""); ok {
			for _, address := range info.Addresses {
				ownIPs.set[address] = true
			}
		}
		if addresses, err := net.InterfaceAddrs(); err == nil {
			for _, address := range addresses {
				if network, ok := address.(*net.IPNet); ok {
					ownIPs.set[network.IP.String()] = true
				}
			}
		}
		ownIPs.until = time.Now().Add(30 * time.Second)
	}
	return ownIPs.set[ip.String()]
}
