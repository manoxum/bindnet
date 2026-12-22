package vpn

import (
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

type input struct {
	Method       string            `json:"method"`
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers"`
	Body         string            `json:"body,omitempty"`
	BodyBase64   string            `json:"bodyBase64,omitempty"`
	Policy       selection.Policy  `json:"policy"`
	ExtensionKey string            `json:"extensionKey"`
}

func target(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.User != nil || u.Hostname() == "" || u.Fragment != "" || u.Opaque != "" {
		return nil, http.ErrNotSupported
	}
	if u.Port() != "" && (u.Scheme == "https" && u.Port() != "443" || u.Scheme == "http" && u.Port() != "80") {
		return nil, http.ErrNotSupported
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return nil, http.ErrNotSupported
	}
	if ip, err := netip.ParseAddr(host); err == nil && !vpngate.Public(ip) {
		return nil, http.ErrNotSupported
	}
	return u, nil
}
func (h *Handler) request(w http.ResponseWriter, r *http.Request) {
	var in input
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&in) != nil {
		http.Error(w, "invalid VPN request", 400)
		return
	}
	h.forward(w, r, in)
}
func (h *Handler) resource(w http.ResponseWriter, r *http.Request) {
	in := input{Method: r.Method, URL: r.URL.Query().Get("url"), ExtensionKey: r.URL.Query().Get("extensionKey"), Headers: map[string]string{}}
	if json.Unmarshal([]byte(r.URL.Query().Get("policy")), &in.Policy) != nil {
		http.Error(w, "invalid VPN policy", 422)
		return
	}
	for name, values := range r.Header {
		if len(values) == 1 && safeHeader(name) && !strings.EqualFold(name, "Authorization") && !strings.HasPrefix(strings.ToLower(name), "x-vpn-") {
			in.Headers[name] = values[0]
		}
	}
	for _, name := range []string{"Authorization", "Cookie"} {
		if v := r.Header.Get("X-VPN-Upstream-" + name); v != "" {
			in.Headers[name] = v
		}
	}
	h.forward(w, r, in)
}
func safeHeader(name string) bool {
	switch strings.ToLower(name) {
	case "host", "proxy-authorization", "proxy-connection", "connection", "upgrade", "transfer-encoding", "content-length", "te", "trailer", "keep-alive", "forwarded", "x-forwarded-for", "x-forwarded-host":
		return false
	}
	return !strings.HasPrefix(strings.ToLower(name), "x-bindnet-") && !strings.HasPrefix(strings.ToLower(name), "x-vpn-")
}
func body(in input) ([]byte, error) {
	if len(in.Body) > 2<<20 || len(in.BodyBase64) > 3<<20 || in.Body != "" && in.BodyBase64 != "" {
		return nil, http.ErrContentLength
	}
	if in.BodyBase64 != "" {
		b, err := base64.StdEncoding.DecodeString(in.BodyBase64)
		if err != nil || len(b) > 2<<20 {
			return nil, http.ErrContentLength
		}
		return b, nil
	}
	return []byte(in.Body), nil
}
