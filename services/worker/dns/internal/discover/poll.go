package discover

import (
	"context"
	"log"
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/channels"
	"bindnet/dns-provider/internal/discover/routing"
	"bindnet/dns-provider/internal/discover/settings"
	"bindnet/dns-provider/internal/store/mesh"
)

const (
	// 5 s: um servico novo oferecido por um par aparece em segundos (o aviso
	// assinado do emparelhamento ja atualizou a oferta). staleAfter fica nos
	// 45 s de sempre: uma falha passageira nao marca rotas como paradas.
	pollInterval = 5 * time.Second
)

// PollPeers roda para sempre, consultando cada peer direto configurado no
// Postgres a cada pollInterval e substituindo o snapshot em memoria da
// tabela de descoberta - nunca bloqueia o caminho de resolucao DNS, que so
// le o snapshot mais recente via core.Table.LookupSuffix.
func PollPeers(cfg *core.Config) {
	for {
		pollOnce(cfg)
		time.Sleep(pollInterval)
	}
}

// pollOnce executa um ciclo de troca de vetor de distancia: consulta cada
// peer, mescla o que veio de volta com o que ja era conhecido (regra: so
// substitui uma rota existente se ela vier do mesmo peer - refresh - ou se
// a nova distancia for menor), e marca como "stale" (sem apagar) qualquer
// rota que nao foi reconfirmada por tempo demais.
func pollOnce(cfg *core.Config) {
	refreshExposed(cfg)
	updated := routing.Own(cfg)
	previous := map[string]core.Route{}
	for _, route := range cfg.Routes.Snapshot() {
		previous[route.Domain] = route
	}

	peers, pairings := pairedPeers(cfg)
	if !settings.CurrentMeshMode(cfg.DB).Receive {
		// Malha sem receber: nao consulta ninguem e as rotas remotas
		// aprendidas saem da tabela (so ficam as deste no).
		peers, pairings = nil, map[string]core.Pairing{}
	}
	probes := channels.ProbeAll(peers, pairings)
	for _, probe := range probes {
		if probe.Err != nil {
			log.Printf("[dns-provider] aviso: falha ao consultar peer de descoberta %s: %v", probe.Address, probe.Err)
		}
	}
	// Varios enderecos do mesmo servidor (mesmo fingerprint) sao canais de
	// um so vizinho: as rotas vem apenas do canal escolhido (ver pacote channels).
	for _, choice := range channels.Choose(probes, channels.Selected, channels.KnownFingerprints) {
		if choice.Fingerprint != "" && choice.Fingerprint == cfg.Fingerprint {
			continue // o proprio no configurado como peer por engano
		}
		routing.Merge(cfg, updated, choice.Address, choice.Fingerprint, routing.OfferedByPeer(pairings[choice.Address], choice.Routes), choice.Hops)
	}

	routing.MarkStaleOrCarryOver(previous, updated, peers)
	cfg.Routes.Replace(updated)
	persistSnapshot(cfg, updated)
}

func persistSnapshot(cfg *core.Config, updated map[string]core.Route) {
	if cfg.DB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	routes := make([]core.Route, 0, len(updated))
	for _, route := range updated {
		routes = append(routes, route)
	}
	if err := mesh.PersistRoutes(ctx, cfg.DB, routes); err != nil {
		log.Printf("[dns-provider] aviso: falha ao persistir tabela de descoberta: %v", err)
	}
}

// refreshExposed rele os nomes expostos na malha (mesh_exposures) e as
// zonas com tunel local (mesh_tunnels); numa falha mantem o estado anterior.
func refreshExposed(cfg *core.Config) {
	if cfg.DB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if names, err := mesh.LoadExposedNames(ctx, cfg.DB); err != nil {
		log.Printf("[dns-provider] aviso: falha ao ler servicos expostos na malha: %v", err)
	} else {
		cfg.SetExposed(names)
	}
	if domains, err := mesh.LoadTunnelDomains(ctx, cfg.DB); err != nil {
		log.Printf("[dns-provider] aviso: falha ao ler os tuneis locais da malha: %v", err)
	} else {
		cfg.SetTunnels(domains)
	}
	if gateway, err := mesh.LoadGateway(ctx, cfg.DB); err != nil {
		log.Printf("[dns-provider] aviso: falha ao ler o gateway Pangolin deste no: %v", err)
	} else {
		normalized, _ := core.NormalizeGateway(gateway)
		cfg.SetGateway(normalized)
	}
}
