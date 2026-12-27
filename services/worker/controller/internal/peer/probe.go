package peer

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

type remoteDiscoverInfo struct {
	NodeName      string   `json:"nodeName"`
	Fingerprint   string   `json:"fingerprint"`
	Domains       []string `json:"domains"`
	Gateway       string   `json:"gateway"`
	Version       string   `json:"version"`
	MinCompatible string   `json:"minCompatible"`
}

func probeBindnetPeer(ctx context.Context, ip, port string) (peerScanResult, bool) {
	requestCtx, cancel := context.WithTimeout(ctx, peerScanRequestTimeout)
	defer cancel()

	url := "http://" + net.JoinHostPort(ip, port) + "/discover/info?scan=1"
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, url, nil)
	if err != nil {
		return peerScanResult{}, false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return peerScanResult{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return peerScanResult{}, false
	}

	var info remoteDiscoverInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return peerScanResult{}, false
	}
	address := net.JoinHostPort(ip, port)
	nodeName := strings.TrimSpace(info.NodeName)
	if nodeName == "" {
		nodeName = address
	}
	log.Printf("[worker] busca de peers: encontrado %s (%s) fingerprint=%s", address, nodeName, strings.TrimSpace(info.Fingerprint))
	return peerScanResult{
		Address:       address,
		NodeName:      nodeName,
		Fingerprint:   strings.TrimSpace(info.Fingerprint),
		Source:        "manual-scan",
		LastSeenAt:    time.Now().Format(time.RFC3339),
		Domains:       info.Domains,
		Gateway:       strings.TrimSpace(info.Gateway),
		Version:       strings.TrimSpace(info.Version),
		MinCompatible: strings.TrimSpace(info.MinCompatible),
	}, true
}
