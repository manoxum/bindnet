package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Metadata struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

var preferenceMu sync.Mutex

func loadPreferences(root string) (map[string]bool, error) {
	values := map[string]bool{"vpngate": true, "vpnbook": true}
	data, err := os.ReadFile(filepath.Join(root, "providers.json"))
	if os.IsNotExist(err) {
		return values, nil
	}
	if err != nil {
		return nil, err
	}
	var saved map[string]bool
	if len(data) > 4096 || json.Unmarshal(data, &saved) != nil {
		return nil, fmt.Errorf("invalid VPN provider preferences")
	}
	for id, enabled := range saved {
		if _, ok := values[id]; !ok {
			return nil, fmt.Errorf("unknown VPN provider")
		}
		values[id] = enabled
	}
	return values, nil
}

func List(root string) ([]Metadata, error) {
	preferenceMu.Lock()
	defer preferenceMu.Unlock()
	values, err := loadPreferences(root)
	if err != nil {
		return nil, err
	}
	return []Metadata{{ID: "vpngate", Name: "VPN Gate", Enabled: values["vpngate"]},
		{ID: "vpnbook", Name: "VPNBook", Enabled: values["vpnbook"]}}, nil
}

func SetEnabled(root, id string, enabled bool) (Metadata, error) {
	preferenceMu.Lock()
	defer preferenceMu.Unlock()
	values, err := loadPreferences(root)
	if err != nil {
		return Metadata{}, err
	}
	if _, ok := values[id]; !ok {
		return Metadata{}, fmt.Errorf("unknown VPN provider")
	}
	values[id] = enabled
	if err = os.MkdirAll(root, 0700); err != nil {
		return Metadata{}, err
	}
	data, _ := json.Marshal(values)
	file, err := os.CreateTemp(root, ".providers-")
	if err != nil {
		return Metadata{}, err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), filepath.Join(root, "providers.json"))
	}
	name := map[string]string{"vpngate": "VPN Gate", "vpnbook": "VPNBook"}[id]
	return Metadata{ID: id, Name: name, Enabled: enabled}, err
}

func ID(server vpngate.Server) string {
	if server.Provider != "" {
		return server.Provider
	}
	if server.Local {
		return "manual"
	}
	return "vpngate"
}

func Filter(root string, servers []vpngate.Server) ([]vpngate.Server, error) {
	preferenceMu.Lock()
	values, err := loadPreferences(root)
	preferenceMu.Unlock()
	allowed := []vpngate.Server{}
	for _, server := range servers {
		id := ID(server)
		managed := id == "vpngate" || id == "vpnbook"
		if !managed || err == nil && values[id] {
			allowed = append(allowed, server)
		}
	}
	return allowed, err
}

func Allowed(root string, server vpngate.Server) bool {
	if id := ID(server); id != "vpngate" && id != "vpnbook" {
		return true
	}
	servers, err := Filter(root, []vpngate.Server{server})
	return err == nil && len(servers) == 1
}
