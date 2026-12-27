package lifecycle

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	"bindnet/backend/internal/hotspot/blocklist"
	"bindnet/backend/internal/hotspot/content/effective"
	"bindnet/backend/internal/hotspot/firewall"
	"bindnet/backend/internal/hotspot/isolation"
	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/workerapi"
)

// reapplyHotspotRules reinstala todas as regras que vivem por cima do
// AP e se perdem quando ele sobe de novo (bloqueios, shaping,
// isolamento, zonas do firewall). Todas idempotentes no worker e todas
// best-effort - por isso nao devolvem erro. Um unico lugar porque as
// quatro tem que andar sempre juntas: /hotspot/start, /hotspot/apply e
// StartAndReapply (autostart e auto-recuperacao) chamavam a
// mesma sequencia copiada.
func reapplyHotspotRules(ctx context.Context, db *sql.DB, worker *workerapi.Client, iface string) {
	blocklist.Reapply(ctx, db, worker, iface)
	shaping.Reapply(ctx, worker, iface)
	isolation.Reapply(ctx, db, worker)
	firewall.Reapply(ctx, db, worker)
}

func stopHotspotService(ctx context.Context, worker *workerapi.Client) error {
	return worker.Call(ctx, http.MethodPost, "/hotspot/stop", nil, nil)
}

// stopHotspotAndTeardown derruba o servico do hotspot e desmonta tudo
// que so faz sentido com ele no ar, devolvendo a lista de falhas em vez
// de abortar na primeira. Devolver slice vazio = teardown completo.
//
// O best-effort e deliberado: a versao anterior abortava assim que
// /hotspot/stop devolvia erro, e com isso um simples estouro de timeout
// (ver slowTimeout em internal/workerapi/client.go) deixava a placa
// Wi-Fi presa FORA do NetworkManager - ela sumia do menu de rede do
// sistema e so voltava com "Recuperar Wi-Fi". Nenhum erro do worker
// deve conseguir produzir esse estado: o pior caso aceitavel e um
// hotspot que nao morreu, nunca uma placa sequestrada.
//
// iface vazia pula as etapas que dependem de WIFI_INTERFACE (o hotspot
// ainda e parado): sem o nome da placa nao ha o que devolver ao
// NetworkManager nem chains por interface pra remover.
func stopHotspotAndTeardown(ctx context.Context, worker *workerapi.Client, iface string) []string {
	var problems []string
	record := func(what string, err error) {
		if err != nil {
			log.Printf("[backend] parada do hotspot: %s falhou: %v", what, err)
			problems = append(problems, what+": "+err.Error())
		}
	}

	slow := worker.Slow()
	record("parar o servico do hotspot", stopHotspotService(ctx, slow))
	if iface == "" {
		return problems
	}

	// wifi-manage e idempotente (ver handleWifiManage no worker) mesmo
	// quando o /start anterior nao chegou a desgerenciar a placa
	// (cenario AP+STA, ver unmanageWifiInterfaceIfIdle em
	// services/worker/controller/internal/hotspot/service.go) - chamar
	// sempre garante que a placa nunca fica presa "unmanaged".
	record("devolver "+iface+" ao NetworkManager",
		slow.Call(ctx, http.MethodPost, "/network/wifi-manage", map[string]string{"interface": iface}, nil))
	// Higiene: nada disso deve sobreviver com o AP parado.
	record("desmontar isolamento de clientes", isolation.Teardown(ctx, worker, iface))
	record("desmontar firewall (wan/local)", firewall.Teardown(ctx, worker, iface))
	record("desmontar reforco de DNS", effective.TeardownDNSForce(ctx, worker, iface))
	return problems
}

// recoverWifiAdapter e a acao de emergencia do botao "Recuperar Wi-Fi":
// mesmo teardown completo de stopHotspotAndTeardown, so que aqui uma
// falha ao parar o hotspot nunca pode impedir a devolucao da placa ao
// NetworkManager - destravar a placa e justamente o proposito do botao.
// Desgerenciar a placa antes do hotspot subir (quando ela nao esta
// associada como cliente) e feito pelo proprio worker, bem em cima do
// "docker exec ... start" - ver unmanageWifiInterfaceIfIdle em
// services/worker/controller/internal/hotspot/service.go.
func recoverWifiAdapter(ctx context.Context, worker *workerapi.Client, iface string) []string {
	return stopHotspotAndTeardown(ctx, worker, iface)
}
