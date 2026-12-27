// content/effective/bindings.go liga os planos de conteudo ao runtime: publica
// o mapa IP->plano dos clientes ao vivo (lido pelo dns-provider para o
// bloqueio de dominio) e fornece as regras de IP/CIDR do plano para a
// zona WAN do firewall (bloqueio por IP). Bloqueio de dominio e feito no
// dns-provider; bloqueio de IP no worker - aqui so o backend compila e
// distribui o estado desejado, mesma filosofia de isolamento/firewall.
package effective

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/firewall/policy"
	"bindnet/backend/internal/hotspot/store/contentstore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

// PublishBindings monta o mapa IP->plano dos clientes conectados
// agora (plano efetivo device->perfil) e grava em
// hotspot_content_client_bindings, de onde o dns-provider le. Clientes
// sem plano efetivo simplesmente nao entram (o dns-provider trata
// ausencia como "sem bloqueio").
func PublishBindings(ctx context.Context, db *sql.DB, worker *workerapi.Client) error {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		return err
	}
	clients, err := connected.List(ctx, worker, iface)
	if err != nil {
		return err
	}
	bindings := make([]contentstore.ContentClientBinding, 0, len(clients))
	for _, client := range clients {
		if client.IP == "" {
			continue
		}
		planID, err := effectiveContentPlanID(db, client.MAC)
		if err != nil {
			return err
		}
		if planID == nil {
			continue
		}
		bindings = append(bindings, contentstore.ContentClientBinding{IP: client.IP, MAC: client.MAC, PlanID: *planID})
	}
	return contentstore.ReplaceContentClientBindings(db, bindings)
}

// WANRules compila as regras de IP/CIDR dos planos de conteudo dos
// clientes conectados em entradas da zona WAN (casadas por MAC de
// origem + host de destino) - para a zona WAN aplicar via iptables no
// worker, reusando o mesmo motor do firewall por zonas. So carrega as
// regras de cada plano uma vez, mesmo com varios dispositivos no mesmo
// plano.
func WANRules(db *sql.DB, clients []policy.Client) ([]policy.ZoneRule, error) {
	planByMAC := make(map[string]string, len(clients))
	planIDs := map[string]bool{}
	for _, client := range clients {
		planID, err := effectiveContentPlanID(db, client.MAC)
		if err != nil {
			return nil, err
		}
		if planID != nil {
			planByMAC[client.MAC] = *planID
			planIDs[*planID] = true
		}
	}
	ipRulesByPlan := make(map[string][]contentstore.ContentRule, len(planIDs))
	for planID := range planIDs {
		rules, err := contentstore.ListContentRules(db, planID)
		if err != nil {
			return nil, err
		}
		for _, rule := range rules {
			if rule.Kind == "ip" {
				ipRulesByPlan[planID] = append(ipRulesByPlan[planID], rule)
			}
		}
	}
	var out []policy.ZoneRule
	for mac, planID := range planByMAC {
		for _, rule := range ipRulesByPlan[planID] {
			action := "deny"
			if rule.Action == "allow" {
				action = "allow"
			}
			// Protocol "any" (nao ""): o worker (sanitizeZoneRules) rejeita
			// protocolo vazio, o que faria o apply inteiro do firewall
			// falhar. DstPorts vazio = todas as portas.
			out = append(out, policy.ZoneRule{MAC: mac, Protocol: "any", DstHost: rule.Value, Action: action})
		}
	}
	return out, nil
}
