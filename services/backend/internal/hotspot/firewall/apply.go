// firewall/apply.go liga o motor das zonas wan/local
// (firewall/policy/zones.go) ao worker. Diferente do isolamento
// (zona clients, que depende de ap_isolate/reinicio), as zonas wan e
// local sao puro iptables aplicado ao vivo enquanto o hotspot roda -
// entram no mesmo ciclo de reconciliacao, reaplicacao pos-start e
// teardown no stop.
package firewall

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/content/effective"
	"bindnet/backend/internal/hotspot/firewall/policy"
	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

type firewallApplyPayload struct {
	Interface   string            `json:"interface"`
	Enabled     bool              `json:"enabled"`
	WanPolicy   string            `json:"wanPolicy"`
	WanRules    []policy.ZoneRule `json:"wanRules"`
	LocalPolicy string            `json:"localPolicy"`
	LocalRules  []policy.ZoneRule `json:"localRules"`
}

func zonePolicy(config map[string]string, key string) string {
	if config[key] == "deny" {
		return "deny"
	}
	return "allow"
}

// ApplyLive reaplica as zonas wan/local agora, best-effort (so
// loga). Chamada em toda mutacao de regra/politica e a cada ciclo de
// reconciliacao - cobre cliente novo (expansao de regra por perfil) e
// reinicio de container.
func ApplyLive(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	if err := applyFirewall(ctx, db, worker); err != nil {
		log.Printf("[backend] aplicacao ao vivo do firewall (wan/local) falhou: %v", err)
	}
}

func applyFirewall(ctx context.Context, db *sql.DB, worker *workerapi.Client) error {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return err
	}
	config, err := settings.Get(ctx, db)
	if err != nil {
		return err
	}
	clients, err := connected.List(ctx, worker, iface)
	if err != nil {
		return err
	}
	isolationClients := make([]policy.Client, len(clients))
	for i, client := range clients {
		isolationClients[i] = policy.Client{MAC: client.MAC, IP: client.IP}
	}

	profileRefs, err := profilestore.DeviceRefs(db)
	if err != nil {
		return err
	}
	profileOf := make(map[string]string, len(profileRefs))
	for mac, ref := range profileRefs {
		profileOf[mac] = ref.ID
	}

	rules, err := commstore.ListCommRules(db)
	if err != nil {
		return err
	}

	// Regras de IP/CIDR dos planos de conteudo entram na zona WAN, na
	// FRENTE das regras de comunicacao (device+host especifico, deny
	// primeiro): um "bloquear IP X para este dispositivo" do plano tem
	// prioridade sobre a politica generica da zona.
	contentRules, err := effective.WANRules(db, isolationClients)
	if err != nil {
		return err
	}
	wanRules := append(contentRules, policy.CompileZones(commstore.CommZoneWAN, isolationClients, profileOf, rules)...)

	return worker.Call(ctx, http.MethodPost, "/hotspot/firewall/apply", firewallApplyPayload{
		Interface:   iface,
		Enabled:     true,
		WanPolicy:   zonePolicy(config, "FW_WAN_POLICY"),
		WanRules:    wanRules,
		LocalPolicy: zonePolicy(config, "FW_LOCAL_POLICY"),
		LocalRules:  policy.CompileZones(commstore.CommZoneLocal, isolationClients, profileOf, rules),
	}, nil)
}

// Teardown manda o worker desmontar as chains wan/local -
// usado no stop do hotspot.
func Teardown(ctx context.Context, worker *workerapi.Client, iface string) error {
	return worker.Call(ctx, http.MethodPost, "/hotspot/firewall/apply", firewallApplyPayload{
		Interface: iface,
		Enabled:   false,
	}, nil)
}

// Reapply reconstroi as zonas wan/local depois que o
// hotspot sobe - mesmo retry com backoff de shaping.Reapply.
func Reapply(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		lastErr = applyFirewall(ctx, db, worker)
		if lastErr == nil {
			return
		}
		time.Sleep(time.Second)
	}
	log.Printf("[backend] reaplicacao do firewall (wan/local) falhou: %v", lastErr)
}
