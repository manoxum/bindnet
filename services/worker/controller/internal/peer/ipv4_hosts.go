package peer

import (
	"errors"
	"net"
)

func ipv4NetworkFromAddr(addr net.Addr) (net.IP, *net.IPNet, bool) {
	ipNet, ok := addr.(*net.IPNet)
	if !ok {
		return nil, nil, false
	}
	ip := ipNet.IP.To4()
	if ip == nil || ip.IsLoopback() {
		return nil, nil, false
	}
	return ip, ipNet, true
}

func boundedIPv4Hosts(localIP net.IP, network *net.IPNet) []string {
	localIP = localIP.To4()
	if localIP == nil {
		return nil
	}
	_, bits := network.Mask.Size()
	if bits != 32 {
		return nil
	}
	start := ipv4ToUint32(network.IP.To4())
	mask := ipv4ToUint32(net.IP(network.Mask).To4())
	first := (start & mask) + 1
	last := (start | ^mask) - 1
	if last < first {
		return nil
	}
	if total := last - first + 1; total <= peerScanMaxCandidates {
		var hosts []string
		for value := first; value <= last; value++ {
			hosts = append(hosts, uint32ToIPv4(value).String())
		}
		return hosts
	}

	var hosts []string
	add := func(value uint32) {
		if value < first || value > last || len(hosts) >= peerScanMaxCandidates {
			return
		}
		hosts = append(hosts, uint32ToIPv4(value).String())
	}

	local := ipv4ToUint32(localIP)
	local24 := &net.IPNet{IP: net.IPv4(localIP[0], localIP[1], localIP[2], 0), Mask: net.CIDRMask(24, 32)}
	local24Start := ipv4ToUint32(local24.IP.To4())
	local24Mask := ipv4ToUint32(net.IP(local24.Mask).To4())
	local24First := (local24Start & local24Mask) + 1
	local24Last := (local24Start | ^local24Mask) - 1
	for value := local24First; value <= local24Last && len(hosts) < peerScanMaxCandidates; value++ {
		add(value)
	}
	for step := uint32(1); len(hosts) < peerScanMaxCandidates; step++ {
		progressed := false
		if local >= step && local-step >= first {
			add(local - step)
			progressed = true
		}
		if local+step >= local && local+step <= last {
			add(local + step)
			progressed = true
		}
		if !progressed {
			break
		}
	}
	return hosts
}

func ipv4ToUint32(ip net.IP) uint32 {
	if ip == nil || len(ip) != net.IPv4len {
		panic(errors.New("invalid IPv4 address"))
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIPv4(value uint32) net.IP {
	return net.IPv4(byte(value>>24), byte(value>>16), byte(value>>8), byte(value))
}
