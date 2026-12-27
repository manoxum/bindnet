package netdetect

import (
	"fmt"
	"net"
	"sort"
	"strings"
)

func DiscoverHostSourceIPs(raw string, exclude ...string) ([]string, error) {
	excluded := map[string]bool{}
	for _, ip := range exclude {
		if ip != "" {
			excluded[ip] = true
		}
	}
	if strings.TrimSpace(raw) == "" {
		return discoverLANIPs(excluded)
	}

	seen := map[string]bool{}
	var ips []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		ip, err := parseHostSourceIP(value)
		if err != nil {
			return nil, err
		}
		if ip == "" || excluded[ip] || seen[ip] {
			continue
		}
		seen[ip] = true
		ips = append(ips, ip)
	}
	sort.Strings(ips)
	return ips, nil
}

func discoverLANIPs(excluded map[string]bool) ([]string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var ips []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || isIgnoredLANInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := ipv4FromAddr(addr)
			if ip == "" || excluded[ip] || seen[ip] {
				continue
			}
			seen[ip] = true
			ips = append(ips, ip)
		}
	}
	sort.Strings(ips)
	return ips, nil
}

func parseHostSourceIP(value string) (string, error) {
	if strings.Contains(value, "/") {
		ip, _, err := net.ParseCIDR(value)
		if err != nil {
			return "", fmt.Errorf("HOST_SOURCE_CIDR invalido: %s", value)
		}
		ip = ip.To4()
		if ip == nil || ip.IsLoopback() {
			return "", fmt.Errorf("HOST_SOURCE_CIDR deve conter IPv4 nao-loopback: %s", value)
		}
		return ip.String(), nil
	}
	ip := net.ParseIP(value).To4()
	if ip == nil || ip.IsLoopback() {
		return "", fmt.Errorf("HOST_SOURCE_CIDR deve conter IPv4 nao-loopback: %s", value)
	}
	return ip.String(), nil
}

func isIgnoredLANInterface(name string) bool {
	if name == "lo" || name == "ap0" || isDockerBridgeName(name) {
		return true
	}
	for _, prefix := range []string{"veth", "virbr", "tun", "tap", "wg", "bn-"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
