package compose

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"bindnet/worker/internal/compose/systemd"
)

// lifecycleMutex serializa TODA operacao de ciclo de vida de container
// (up/stop/exec do hotspot). O worker e o unico ponto por onde passam o
// painel, o autostart de boot e o laco de reconciliacao do backend -
// entao e aqui, e so aqui, que da pra impedir que dois deles mexam no
// mesmo servico ao mesmo tempo.
//
// Sem isso: um "docker compose up -d" que precisa RECRIAR o container
// (ex.: imagem nova) leva dezenas de segundos, porque parar o hotspot
// respeita o stop_grace_period de 30s do docker-compose.services.yml.
// Nessa janela, reconcileHotspotOnce (ciclo de 15s no backend) enxerga o
// hotspot parado com _DESIRED_STATE=running e dispara o proprio start
// por cima. O Docker recusa o segundo com "removal of container ... is
// already in progress" e, pior, deixa o container antigo renomeado para
// "<id>_bindnet-hotspot-1" - zumbis que se acumulam a cada tentativa.
var lifecycleMutex sync.Mutex

// ApplyServicesHandler recria os containers informados via "docker compose
// up". Os servicos leem a configuracao operacional diretamente do banco
// quando iniciam; o worker nao transporta WIFI_/HOTSPOT_ por env.
func ApplyServicesHandler(services []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ApplyServices(services); err != nil {
			log.Printf("[worker] erro ao aplicar config (%v): %v", services, err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func EnsureHotspotContainer() error {
	lifecycleMutex.Lock()
	defer lifecycleMutex.Unlock()

	if err := upServices("hotspot"); err != nil {
		return err
	}
	for i := 0; i < 20; i++ {
		_, running, err := ServiceContainerRunning("hotspot")
		if err == nil && running {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("container hotspot nao ficou em execucao")
}

// ExecHotspotEntrypoint entra na mesma fila de EnsureHotspotContainer:
// um "stop" chegando no meio de uma recriacao (ou vice-versa) e a mesma
// corrida, so que com o container trocando de baixo do exec.
//
// env recebe pares "NOME=valor" repassados ao processo via "docker exec
// -e". Usado hoje so por HOTSPOT_START_REASON, que o entrypoint precisa
// pra decidir se pode desbloquear o radio via rfkill (ver
// ensure_wifi_radio_unblocked em services/worker/hotspot/regulatory.sh)
// - e informacao do CHAMADOR, nao configuracao do hotspot, entao nao
// cabe na tabela hotspot_config que o container le sozinho.
func ExecHotspotEntrypoint(action string, env ...string) ([]byte, error) {
	lifecycleMutex.Lock()
	defer lifecycleMutex.Unlock()

	containerID, running, err := ServiceContainerRunning("hotspot")
	if err != nil {
		return nil, err
	}
	if containerID == "" || !running {
		if action == "stop" {
			return nil, nil
		}
		return nil, fmt.Errorf("container hotspot nao esta em execucao")
	}
	return ServiceCommand(context.Background(), containerID, env, "/usr/local/bin/hotspot-entrypoint.sh", action).CombinedOutput()
}

// ApplyServices entra na mesma fila: o /hotspot/start reinicia o
// dns-provider por aqui logo antes de subir o hotspot, entao duas
// chamadas concorrentes de start colidiriam neste "up" tambem.
func ApplyServices(services []string) error {
	lifecycleMutex.Lock()
	defer lifecycleMutex.Unlock()

	return upServices(services...)
}

// upServices poe os servicos a correr. Chamar com lifecycleMutex ja tomado.
func upServices(services ...string) error {
	if systemd.Native {
		return systemd.Control(context.Background(), "start", services...)
	}
	if err := ensureImages(services...); err != nil {
		return err
	}
	args := composeArgs(append([]string{"up", "-d", "--no-build", "--no-deps"}, services...)...)
	output, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}
