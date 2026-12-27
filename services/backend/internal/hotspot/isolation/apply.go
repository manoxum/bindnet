// isolation/apply.go liga o motor puro de
// firewall/policy/pairs.go ao mundo real: le o interruptor
// CLIENT_ISOLATION, os clientes conectados, perfis e regras, compila os
// pares permitidos e manda o estado desejado completo pro worker
// (POST /hotspot/isolation/apply) - que materializa tudo no chain
// BINDNET-ISOLATION, idempotente e sem estado, igual ao shaping.
package isolation

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/firewall"
	"bindnet/backend/internal/hotspot/firewall/policy"
	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// applyCommRuleLive reaplica as tres zonas de uma vez - usado apos criar/
// editar/remover uma regra, que pode ser de qualquer zona (clients, wan
// ou local).
func applyCommRuleLive(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	ApplyLive(ctx, db, worker)
	firewall.ApplyLive(ctx, db, worker)
}

type isolationApplyPayload struct {
	Interface string            `json:"interface"`
	Enabled   bool              `json:"enabled"`
	Pairs     []policy.PairRule `json:"pairs"`
}

func isolationEnabled(ctx context.Context, db *sql.DB) (bool, error) {
	config, err := settings.Get(ctx, db)
	if err != nil {
		return false, err
	}
	return config["CLIENT_ISOLATION"] == "true", nil
}

// ApplyLive reaplica o isolamento agora, best-effort (so
// loga): chamada em toda mutacao que muda a politica (interruptor,
// regra, toggle interno de perfil, vinculo dispositivo->perfil) e a
// cada ciclo de reconciliacao - e o ciclo que cobre cliente novo
// conectando e renovacao de DHCP, em ate ~15s.
func ApplyLive(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	if err := applyIsolation(ctx, db, worker); err != nil {
		log.Printf("[backend] aplicacao ao vivo do isolamento falhou: %v", err)
	}
}

func applyIsolation(ctx context.Context, db *sql.DB, worker *workerapi.Client) error {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return err
	}
	enabled, err := isolationEnabled(ctx, db)
	if err != nil {
		return err
	}
	if !enabled {
		return Teardown(ctx, worker, iface)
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

	profiles, err := profilestore.ListProfiles(db)
	if err != nil {
		return err
	}
	internalAllow := make(map[string]bool, len(profiles))
	for _, profile := range profiles {
		internalAllow[profile.ID] = profile.AllowInternalCommunication
	}

	rules, err := commstore.ListCommRules(db)
	if err != nil {
		return err
	}

	return worker.Call(ctx, http.MethodPost, "/hotspot/isolation/apply", isolationApplyPayload{
		Interface: iface,
		Enabled:   true,
		Pairs:     policy.CompilePairs(isolationClients, profileOf, internalAllow, rules),
	}, nil)
}

// Teardown manda o worker desmontar chain/sysctls do
// isolamento - usada com o interruptor desligado e no stop do hotspot.
func Teardown(ctx context.Context, worker *workerapi.Client, iface string) error {
	return worker.Call(ctx, http.MethodPost, "/hotspot/isolation/apply", isolationApplyPayload{
		Interface: iface,
		Enabled:   false,
	}, nil)
}

// Reapply reconstroi o isolamento depois que o hotspot
// sobe - mesmo retry com backoff de shaping.Reapply, ja que
// ap0/bn-uplink podem demorar alguns segundos para existir.
func Reapply(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		lastErr = applyIsolation(ctx, db, worker)
		if lastErr == nil {
			return
		}
		time.Sleep(time.Second)
	}
	log.Printf("[backend] reaplicacao do isolamento de clientes falhou: %v", lastErr)
}
