package steering

import (
	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/store"
)

// LiveClient e um cliente do hotspot ligado agora.
type LiveClient struct {
	MAC string `json:"mac"`
	IP  string `json:"ip"`
}

// ClientState e o que o painel mostra por cliente ligado.
type ClientState struct {
	LiveClient
	Source     string          `json:"source"` // "device" | "default" | "off"
	Policy     policies.Policy `json:"policy"`
	Slot       int             `json:"slot"`
	Ready      bool            `json:"ready"`
	ExitIP     string          `json:"exitIp,omitempty"`
	Country    string          `json:"country,omitempty"`
	Generation uint64          `json:"generation,omitempty"`
	Error      string          `json:"error,omitempty"`
}

type egressClient struct {
	IP     string          `json:"ip"`
	Policy policies.Policy `json:"policy"`
}

type egressResult struct {
	IP         string `json:"ip"`
	Slot       int    `json:"slot"`
	Ready      bool   `json:"ready"`
	ExitIP     string `json:"exitIp"`
	Country    string `json:"country"`
	Generation uint64 `json:"generation"`
	Error      string `json:"error"`
}

// computeStates resolve a politica efetiva de cada cliente (propria > padrao) e
// a lista a enviar ao vpn-egress (so os que usam VPN, quando ligada).
func computeStates(settings store.Settings, overrides map[string]policies.Policy, dynamic map[string]policies.DynamicProfile, clients []LiveClient) ([]ClientState, []egressClient) {
	states := make([]ClientState, 0, len(clients))
	var wanted []egressClient
	for _, c := range clients {
		state := ClientState{LiveClient: c, Source: "default", Policy: settings.DefaultPolicy, Slot: -1}
		if own, ok := overrides[c.MAC]; ok {
			state.Source, state.Policy = "device", own
		}
		if !settings.Enabled {
			state.Source, state.Policy = "off", policies.Policy{Mode: "direct"}
		}
		if state.Policy.UsesVPN() && c.IP != "" {
			policy := state.Policy
			if policy.Mode == "dynamic" {
				profile, ok := dynamic[policy.DynamicID]
				if !ok {
					// Perfil apagado: sem saida (bloqueado), nunca direto.
					state.Error = "perfil dinamico removido"
					states = append(states, state)
					continue
				}
				policy = profile.Resolve()
			}
			wanted = append(wanted, egressClient{IP: c.IP, Policy: policy})
		}
		states = append(states, state)
	}
	return states, wanted
}

func dynamicIndex(list []policies.DynamicProfile) map[string]policies.DynamicProfile {
	out := make(map[string]policies.DynamicProfile, len(list))
	for _, d := range list {
		out[d.ID] = d
	}
	return out
}
