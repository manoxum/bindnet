package iptables

import (
	"regexp"
	"strconv"
	"strings"
)

var portListPattern = regexp.MustCompile(`^\d{1,5}(-\d{1,5})?(,\d{1,5}(-\d{1,5})?)*$`)

func IsValidProtocol(protocol string) bool {
	switch protocol {
	case "any", "tcp", "udp", "icmp":
		return true
	default:
		return false
	}
}

func IsValidPortList(list string) bool {
	if !portListPattern.MatchString(list) {
		return false
	}
	for _, part := range strings.Split(list, ",") {
		for _, p := range strings.SplitN(part, "-", 2) {
			n, err := strconv.Atoi(p)
			if err != nil || n < 1 || n > 65535 {
				return false
			}
		}
	}
	return true
}
