// Package vpngate accepts the official HTTPS public relay feed as data only.
package vpngate

import (
	"context"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"
)

const FeedURL = "https://www.vpngate.net/api/iphone/"

func Discover(ctx context.Context) ([]Server, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", FeedURL, nil)
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("VPN Gate feed HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, (8<<20)+1))
	if err != nil || len(data) > 8<<20 {
		return nil, fmt.Errorf("VPN Gate feed exceeds limit")
	}
	return Parse(string(data))
}

func Parse(raw string) ([]Server, error) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) < 3 || lines[0] != "*vpn_servers" || !strings.Contains(lines[1], "OpenVPN_ConfigData_Base64") {
		return nil, fmt.Errorf("invalid official VPN Gate feed")
	}
	reader := csv.NewReader(strings.NewReader(strings.Join(lines[2:], "\n")))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true // campos livres (Message/Operator) trazem aspas soltas
	servers, seen := []Server{}, map[string]bool{}
	for len(servers) < 500 {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Uma linha ma formada nao deita fora o resto da lista.
			continue
		}
		if len(row) != 15 || row[14] == "" {
			continue
		}
		ip, err := netip.ParseAddr(row[1])
		if err != nil || !Public(ip) {
			continue
		}
		score, _ := strconv.ParseInt(row[2], 10, 64)
		speed, _ := strconv.ParseInt(row[4], 10, 64)
		profile, err := base64.StdEncoding.DecodeString(row[14])
		if err != nil {
			continue
		}
		server, err := Profile(string(profile), Server{ID: row[0], IP: ip.String(), Country: row[6], Score: score, Speed: speed})
		key := server.IP + ":" + server.Port + "/" + server.Protocol
		if err != nil || seen[key] {
			continue
		}
		seen[key] = true
		servers = append(servers, server)
	}
	sort.SliceStable(servers, func(i, j int) bool { return servers[i].Score > servers[j].Score })
	if len(servers) == 0 {
		return nil, fmt.Errorf("no validated OpenVPN profiles in official feed")
	}
	return servers, nil
}
