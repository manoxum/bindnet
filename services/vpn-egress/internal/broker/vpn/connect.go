package vpn

import (
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type DialGate interface {
	DialFor(context.Context, selection.Policy, string) (net.Conn, error)
}

func (h *Handler) connect(w http.ResponseWriter, r *http.Request) {
	extension := r.Header.Get("X-Bindnet-Client-Key")
	if extension == "" || len(extension) > 160 || strings.ContainsAny(extension, "\r\n\x00") {
		http.Error(w, "extension key required", 422)
		return
	}
	var policy selection.Policy
	if json.Unmarshal([]byte(r.Header.Get("X-Bindnet-Vpn-Policy")), &policy) != nil {
		http.Error(w, "invalid VPN policy", 422)
		return
	}
	policy, err := h.policy(policy)
	if err != nil {
		http.Error(w, "invalid or unavailable VPN policy", 422)
		return
	}
	target := r.Header.Get("X-Bindnet-Vpn-Target")
	host, port, err := net.SplitHostPort(target)
	if err != nil || host == "" || port != "443" && port != "80" || strings.ContainsAny(host, "/\\@\r\n\x00") {
		http.Error(w, "only public HTTP/TLS targets are permitted", 422)
		return
	}
	if ip, err := netip.ParseAddr(host); err == nil && !vpngate.Public(ip) {
		http.Error(w, "private target refused", 422)
		return
	}
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") || strings.HasSuffix(strings.ToLower(host), ".local") {
		http.Error(w, "private target refused", 422)
		return
	}
	dial, ok := h.gate.(DialGate)
	if !ok {
		http.Error(w, "VPN socket transport unavailable", 503)
		return
	}
	upstream, err := dial.DialFor(r.Context(), policy, target)
	if err != nil {
		http.Error(w, "selected VPN is unavailable", 503)
		return
	}
	defer upstream.Close()
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "HTTP tunnel unsupported", 500)
		return
	}
	client, buffer, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	if _, err = buffer.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if buffer.Flush() != nil {
		return
	}
	done := make(chan struct{})
	go func() { _, _ = io.Copy(upstream, buffer); upstream.Close(); close(done) }()
	_, _ = io.Copy(client, upstream)
	client.Close()
	upstream.Close()
	<-done
}
