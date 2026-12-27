package wire

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bindnet/dns-provider/internal/core"
)

// signedRequest monta o GET assinado de um endpoint de descoberta. O
// caminho assinado e sempre o canonico (/discover/...), tambem pelo gateway.
func signedRequest(peer, path string, p core.Pairing) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, URL(peer, path, ""), nil)
	if err != nil {
		return nil, err
	}
	timestamp := time.Now().Unix()
	req.Header.Set(core.HeaderPairingID, p.ID)
	req.Header.Set(core.HeaderTimestamp, strconv.FormatInt(timestamp, 10))
	req.Header.Set(core.HeaderSignature, core.SignRequest(p.SharedKey, http.MethodGet, path, timestamp, nil))
	return req, nil
}

// FetchInfo consulta a identidade (nome + fingerprint) de um peer.
func FetchInfo(peer string) (Info, error) {
	client := http.Client{Timeout: Timeout(peer)}
	resp, err := client.Get(URL(peer, "/discover/info", ""))
	if err != nil {
		return Info{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("status %d", resp.StatusCode)
	}
	var info Info
	err = json.NewDecoder(resp.Body).Decode(&info)
	return info, err
}

// FetchRoutes consulta o endpoint de descoberta de um peer.
func FetchRoutes(peer string, p core.Pairing) ([]AdvertisedRoute, error) {
	client := http.Client{Timeout: Timeout(peer)}
	req, err := signedRequest(peer, "/discover/routes", p)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	var routes []AdvertisedRoute
	if err := json.NewDecoder(resp.Body).Decode(&routes); err != nil {
		return nil, err
	}
	return routes, nil
}
