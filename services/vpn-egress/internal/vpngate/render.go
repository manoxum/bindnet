package vpngate

import (
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strings"
)

func validOption(key, value string) bool {
	if key == "tls-version-min" {
		return value == "1.2" || value == "1.3"
	}
	if key == "tls-cipher" {
		return value == "TLS-ECDHE-ECDSA-WITH-AES-256-GCM-SHA384" || value == "TLS-ECDHE-RSA-WITH-AES-256-GCM-SHA384"
	}
	if key == "auth" {
		return value == "SHA1" || value == "SHA256" || value == "SHA512"
	}
	for _, part := range strings.Split(value, ":") {
		switch part {
		case "AES-128-CBC", "AES-256-CBC", "AES-128-GCM", "AES-256-GCM", "CHACHA20-POLY1305":
		default:
			return false
		}
	}
	return len(value) < 128
}

func renderProfile(protocol, remote string, blocks, options map[string]string, certificateOnly bool) string {
	out := fmt.Sprintf(`client
dev tun0
proto %s
remote %s
nobind
resolv-retry 1
connect-retry-max 1
connect-timeout 12
route-nopull
route-noexec
remote-cert-tls server
script-security 0
auth-nocache
verb 1
keepalive 10 30
data-ciphers %s
data-ciphers-fallback %s
cipher %s
auth %s
`, protocol, remote, options["data-ciphers"], options["data-ciphers-fallback"], options["cipher"], options["auth"])
	if !certificateOnly {
		out += "auth-user-pass /run/vpn/auth\n"
	}
	for _, key := range []string{"tls-version-min", "tls-cipher"} {
		if value := options[key]; value != "" {
			out += key + " " + value + "\n"
		}
	}
	if direction := options["key-direction"]; direction != "" {
		out += "key-direction " + direction + "\n"
	}
	for _, name := range []string{"ca", "cert", "key", "tls-auth", "tls-crypt"} {
		if blocks[name] == "" {
			continue
		}
		out += "<" + name + ">\n" + blocks[name] + "\n</" + name + ">\n"
	}
	return out
}

func validateBlocks(blocks map[string]string) error {
	if blocks["ca"] == "" || (blocks["cert"] == "") != (blocks["key"] == "") {
		return fmt.Errorf("CA and paired optional client certificate/key are required")
	}
	for _, name := range []string{"ca", "cert", "key"} {
		if blocks[name] == "" {
			continue
		}
		block, rest := pem.Decode([]byte(blocks[name]))
		if block == nil || strings.TrimSpace(string(rest)) != "" {
			return fmt.Errorf("invalid %s PEM", name)
		}
		if name != "key" {
			if _, err := x509.ParseCertificate(block.Bytes); err != nil {
				return fmt.Errorf("invalid certificate")
			}
		}
	}
	if blocks["tls-auth"] != "" && blocks["tls-crypt"] != "" {
		return fmt.Errorf("conflicting TLS static keys")
	}
	for _, name := range []string{"tls-auth", "tls-crypt"} {
		if blocks[name] == "" {
			continue
		}
		lines := strings.Split(blocks[name], "\n")
		hexKey := ""
		inside := false
		ended := false
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "-----BEGIN OpenVPN Static key V1-----" {
				if inside || ended {
					return fmt.Errorf("invalid TLS static key")
				}
				inside = true
				continue
			}
			if line == "-----END OpenVPN Static key V1-----" {
				if !inside {
					return fmt.Errorf("invalid TLS static key")
				}
				inside = false
				ended = true
				continue
			}
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if !inside {
				return fmt.Errorf("invalid TLS static key")
			}
			hexKey += line
		}
		key, err := hex.DecodeString(hexKey)
		if err != nil || len(key) != 256 || inside || !ended {
			return fmt.Errorf("invalid TLS static key")
		}
	}
	return nil
}
