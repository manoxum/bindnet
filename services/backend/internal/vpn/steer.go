package vpn

import (
	"bindnet/backend/internal/workerapi"
	"context"
	"database/sql"
	"log"
	"net/http"
	"sync"
	"time"
)

// LiveClient e um cliente do hotspot ligado agora.
type LiveClient struct {
	MAC string `json:"mac"`
	IP  string `json:"ip"`
}

// ClientState e o que o painel mostra por cliente ligado.
type ClientState struct {
	LiveClient
	Source     string `json:"source"` // "device" | "default" | "off"
	Policy     Policy `json:"policy"`
	Slot       int    `json:"slot"`
	Ready      bool   `json:"ready"`
	ExitIP     string `json:"exitIp,omitempty"`
	Country    string `json:"country,omitempty"`
	Generation uint64 `json:"generation,omitempty"`
	Error      string `json:"error,omitempty"`
}

type egressClient struct {
	IP     string `json:"ip"`
	Policy Policy `json:"policy"`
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

// reconcileBudget limita cada ciclo de VPN.
const reconcileBudget = 8 * time.Second

// Steerer reconcilia, a cada ciclo do hotspot, os clientes com VPN: pede ao
// vpn-egress um tunel por politica e manda ao worker encaminhar cada IP.
type Steerer struct {
	db     *sql.DB
	egress *Egress
	worker *workerapi.Client
	gate   string // IP do vpn-egress na bridge "proxy" (proximo salto)

	mu     sync.Mutex
	active bool
	states []ClientState
}

func NewSteerer(db *sql.DB, egress *Egress, worker *workerapi.Client, gateway string) *Steerer {
	// active=true no arranque: o primeiro ciclo sem clientes com VPN manda um
	// teardown idempotente, limpando regras que um reinicio do backend deixou.
	return &Steerer{db: db, egress: egress, worker: worker, gate: gateway, active: true}
}

// States devolve a ultima fotografia (para GET /api/vpn/devices).
func (s *Steerer) States() []ClientState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]ClientState(nil), s.states...)
}

// Reconcile e o gancho do ciclo de 15 s do hotspot. Falha de vpn-egress NUNCA
// devolve o cliente a saida direta: fica bloqueado (slot -1) ate o tunel voltar.
func (s *Steerer) Reconcile(ctx context.Context, iface string, clients []LiveClient) {
	// Corre dentro do ciclo de 15 s do hotspot: um vpn-egress parado nao pode
	// atrasar credito, shaping e tempo.
	ctx, cancel := context.WithTimeout(ctx, reconcileBudget)
	defer cancel()
	settings, err := LoadSettings(ctx, s.db)
	if err != nil {
		log.Printf("[backend] vpn: falha ao ler configuracao: %v", err)
		return
	}
	overrides, err := DeviceOverrides(ctx, s.db)
	if err != nil {
		log.Printf("[backend] vpn: falha ao ler politicas por dispositivo: %v", err)
		return
	}
	_, dynamic, err := ListDynamic(ctx, s.db)
	if err != nil {
		log.Printf("[backend] vpn: falha ao ler perfis dinamicos: %v", err)
		return
	}
	states, wanted := computeStates(settings, overrides, dynamicIndex(dynamic), clients)
	if !settings.Enabled || len(wanted) == 0 {
		s.release(ctx, iface, states)
		return
	}
	results := map[string]egressResult{}
	var reply struct {
		Clients []egressResult `json:"clients"`
	}
	if err := s.egress.Call(ctx, http.MethodPut, "/vpn/clients", map[string]any{"clients": wanted}, &reply); err != nil {
		log.Printf("[backend] vpn: vpn-egress indisponivel, clientes com VPN ficam bloqueados: %v", err)
	}
	for _, r := range reply.Clients {
		results[r.IP] = r
	}
	steer := make([]map[string]any, 0, len(wanted))
	for i := range states {
		if !states[i].Policy.UsesVPN() {
			continue
		}
		r, ok := results[states[i].IP]
		if !ok {
			r = egressResult{IP: states[i].IP, Slot: -1, Error: "vpn-egress indisponivel"}
			if states[i].Error != "" {
				r.Error = states[i].Error
			}
		}
		states[i].Slot, states[i].Ready, states[i].ExitIP = r.Slot, r.Ready, r.ExitIP
		states[i].Country, states[i].Generation, states[i].Error = r.Country, r.Generation, r.Error
		steer = append(steer, map[string]any{"ip": r.IP, "slot": r.Slot})
	}
	err = s.worker.Call(ctx, http.MethodPost, "/vpn/steer/apply", map[string]any{
		"interface": iface, "enabled": true, "gateway": s.gate, "dns": settings.DNS, "clients": steer,
	}, nil)
	if err != nil {
		log.Printf("[backend] vpn: o worker nao aplicou o encaminhamento: %v", err)
	}
	s.mu.Lock()
	s.active, s.states = err == nil || s.active, states
	s.mu.Unlock()
}

// release desfaz o encaminhamento (VPN desligada ou sem clientes com VPN),
// uma vez, e so se algo tiver sido aplicado antes.
func (s *Steerer) release(ctx context.Context, iface string, states []ClientState) {
	s.mu.Lock()
	wasActive := s.active
	s.states = states
	s.mu.Unlock()
	if !wasActive {
		return
	}
	_ = s.egress.Call(ctx, http.MethodPut, "/vpn/clients", map[string]any{"clients": []egressClient{}}, nil)
	if err := s.worker.Call(ctx, http.MethodPost, "/vpn/steer/apply", map[string]any{"interface": iface, "enabled": false}, nil); err != nil {
		log.Printf("[backend] vpn: o worker nao desfez o encaminhamento: %v", err)
		return
	}
	s.mu.Lock()
	s.active = false
	s.mu.Unlock()
}

// computeStates resolve a politica efetiva de cada cliente (propria > padrao) e
// a lista a enviar ao vpn-egress (so os que usam VPN, quando ligada).
func computeStates(settings Settings, overrides map[string]Policy, dynamic map[string]DynamicProfile, clients []LiveClient) ([]ClientState, []egressClient) {
	states := make([]ClientState, 0, len(clients))
	var wanted []egressClient
	for _, c := range clients {
		state := ClientState{LiveClient: c, Source: "default", Policy: settings.DefaultPolicy, Slot: -1}
		if own, ok := overrides[c.MAC]; ok {
			state.Source, state.Policy = "device", own
		}
		if !settings.Enabled {
			state.Source, state.Policy = "off", Policy{Mode: "direct"}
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

func dynamicIndex(list []DynamicProfile) map[string]DynamicProfile {
	out := make(map[string]DynamicProfile, len(list))
	for _, d := range list {
		out[d.ID] = d
	}
	return out
}
