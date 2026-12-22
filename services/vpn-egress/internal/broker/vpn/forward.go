package vpn

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) forward(w http.ResponseWriter, r *http.Request, in input) {
	if in.ExtensionKey == "" || len(in.ExtensionKey) > 160 || strings.ContainsAny(in.ExtensionKey, "\r\n\x00") {
		http.Error(w, "extension key required", 422)
		return
	}
	policy, err := h.policy(in.Policy)
	if err != nil {
		http.Error(w, "invalid or unavailable VPN policy", 422)
		return
	}
	u, err := target(in.URL)
	if err != nil {
		http.Error(w, "only public HTTP/TLS origins on standard ports are permitted", 422)
		return
	}
	switch in.Method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
	default:
		http.Error(w, "unsupported method", 405)
		return
	}
	data, err := body(in)
	if err != nil || len(in.Headers) > 64 {
		http.Error(w, "invalid request body or headers", 422)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), in.Method, u.String(), bytes.NewReader(data))
	if err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	for name, value := range in.Headers {
		if !safeHeader(name) || len(value) > 8192 || strings.ContainsAny(value, "\r\n") {
			continue
		}
		req.Header.Set(name, value)
	}
	res, err := h.gate.ClientFor(policy).Do(req)
	if err != nil {
		var generation interface{ VPNGeneration() uint64 }
		if errors.As(err, &generation) {
			w.Header().Set("X-VPN-Generation", strconv.FormatUint(generation.VPNGeneration(), 10))
		}
		w.Header().Set("X-VPN-Egress-Error", "origin")
		http.Error(w, "selected VPN is unavailable or origin request failed", 503)
		return
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode < 400 {
		redirect, err := u.Parse(res.Header.Get("Location"))
		if err != nil {
			http.Error(w, "invalid origin redirect", 502)
			return
		}
		if _, err = target(redirect.String()); err != nil {
			http.Error(w, "private or unsupported redirect refused", 502)
			return
		}
	}
	for name, values := range res.Header {
		if !safeHeader(name) && !strings.EqualFold(name, "Content-Length") && !strings.EqualFold(name, "X-VPN-Generation") {
			continue
		}
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(res.StatusCode)
	if in.Method != "HEAD" {
		_, _ = io.Copy(w, res.Body)
	}
}
