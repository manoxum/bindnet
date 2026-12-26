// Package compose reune as operacoes de docker/docker compose do worker:
// controle de ciclo de vida dos containers do stack, execucao de comandos
// no container do hotspot e resolucao da interface AP real do create_ap.
// E a camada de orquestracao Docker, sem logica de dominio (hotspot/rede).
package compose

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const composeProjectName = "bindnet"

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

func ServiceContainerRunning(service string) (string, bool, error) {
	containerID, err := ServiceContainerID(service)
	if err != nil || containerID == "" {
		return "", false, err
	}
	if Native {
		state, err := unitState(context.Background(), containerID)
		return containerID, state["ActiveState"] == "active", err
	}
	output, err := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", containerID).CombinedOutput()
	if err != nil {
		return containerID, false, fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return containerID, strings.TrimSpace(string(output)) == "true", nil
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
	if Native {
		return nativeControl(context.Background(), "start", services...)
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

// buildComposeFile declara o "build:" de cada servico; ele inclui o
// docker-compose.services.yml, entao e usado sozinho (sem -f duplicado).
const buildComposeFile = "/workspace/docker-compose.assets.build.yml"

// ensureImages garante que a imagem de cada servico exista localmente.
// As imagens sao privadas no registry (pull negado sem login), entao em vez
// de depender do pull, quando a imagem falta ela e construida a partir do
// codigo em /workspace. Chamar com lifecycleMutex ja tomado.
func ensureImages(services ...string) error {
	for _, service := range services {
		image, ok := serviceImage(service)
		if !ok || image == "" {
			continue
		}
		if exec.Command("docker", "image", "inspect", image).Run() == nil {
			continue
		}
		log.Printf("[worker] imagem %s ausente: construindo servico %s", image, service)
		args := []string{
			"compose",
			"--project-name", composeProjectName,
			"--project-directory", "/workspace",
			"--env-file", EnvPath(),
			"-f", buildComposeFile,
			"build", service,
		}
		if output, err := exec.Command("docker", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("build da imagem %s falhou: %s: %w", image, strings.TrimSpace(string(output)), err)
		}
	}
	return nil
}

// serviceImage resolve o nome final da imagem do servico via "compose config".
func serviceImage(service string) (string, bool) {
	output, err := exec.Command("docker", composeArgs("config", "--format", "json")...).Output()
	if err != nil {
		return "", false
	}
	var cfg struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	}
	if json.Unmarshal(output, &cfg) != nil {
		return "", false
	}
	image := cfg.Services[service].Image
	return image, image != ""
}

func composeArgs(args ...string) []string {
	return composeArgsWithFiles(nil, args...)
}

func composeArgsWithFiles(extraFiles []string, args ...string) []string {
	base := []string{
		"compose",
		"--project-name", composeProjectName,
		"--project-directory", "/workspace",
		"--env-file", EnvPath(),
		"-f", "/workspace/docker-compose.services.yml",
	}
	for _, file := range extraFiles {
		base = append(base, "-f", file)
	}
	return append(base, args...)
}

func ServiceContainerID(service string) (string, error) {
	if Native {
		state, err := unitState(context.Background(), unitName(service))
		if err != nil || state["LoadState"] != "loaded" {
			return "", err
		}
		return unitName(service), nil
	}
	output, err := exec.Command("docker", composeArgs("ps", "--all", "-q", service)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line != "" {
			return line, nil
		}
	}
	return "", nil
}

// ResolveRunningIface traduz WIFI_INTERFACE (ex.: "wlp0s20f3") para a
// interface virtual que o create_ap realmente usa quando sobe em modo
// AP+estacao concorrente (ex.: "ap0") - list_clients() no create_ap so
// aceita a interface que ele mesmo esta rastreando; passar a fisica direto
// falha com "not used from create_ap instance" mesmo com clientes
// conectados de verdade. "create_ap --list-running" imprime
// "<pid> <iface-original> (<iface-real>)" quando os dois nomes divergem, ou
// so "<pid> <iface>" quando sao iguais (modo --no-virt) - nesse segundo
// caso ou se nada for encontrado, devolve a interface original sem
// alteracao.
func ResolveRunningIface(containerID, iface string) string {
	output, err := ServiceCommand(context.Background(), containerID, nil, "create_ap", "--list-running").CombinedOutput()
	if err != nil {
		return iface
	}
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || fields[1] != iface {
			continue
		}
		if len(fields) >= 3 {
			return strings.Trim(fields[2], "()")
		}
		return iface
	}
	return iface
}

// ProjectName devolve o nome do projeto Compose deste stack.
func ProjectName() string {
	return composeProjectName
}
