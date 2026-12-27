package compose

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"bindnet/worker/internal/compose/systemd"
)

// allowedContainers e a lista fechada de containers que o worker aceita
// controlar por servico do Compose. Qualquer outro nome (inclusive vindo
// de um path malicioso) e rejeitado - o worker nunca executa "exec
// arbitrario".
var allowedContainers = map[string]bool{
	"hotspot":      true,
	"dns-provider": true,
	"nginx":        true,
	"postgres":     true,
}

func RegisterContainerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /containers/{name}/start", handleContainerAction("start"))
	mux.HandleFunc("POST /containers/{name}/stop", handleContainerAction("stop"))
	mux.HandleFunc("POST /containers/{name}/restart", handleContainerAction("restart"))
	mux.HandleFunc("GET /containers/{name}/status", handleContainerStatus)
	mux.HandleFunc("GET /containers/{name}/logs", handleContainerLogs)
}

func handleContainerAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		service := r.PathValue("name")
		if !allowedContainers[service] {
			http.Error(w, "servico nao permitido", http.StatusForbidden)
			return
		}
		if systemd.Native {
			if err := systemd.Control(r.Context(), action, service); err != nil {
				log.Printf("[worker] erro ao executar systemctl %s %s: %v", action, service, err)
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		output, err := exec.Command("docker", composeArgs(action, service)...).CombinedOutput()
		if err != nil {
			log.Printf("[worker] erro ao executar docker compose %s %s: %v (%s)", action, service, err, output)
			http.Error(w, string(output), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type ContainerStatus struct {
	Name      string `json:"name"`
	Running   bool   `json:"running"`
	Status    string `json:"status"`
	Image     string `json:"image"`
	StartedAt string `json:"startedAt,omitempty"`
}

func handleContainerStatus(w http.ResponseWriter, r *http.Request) {
	service := r.PathValue("name")
	w.Header().Set("Content-Type", "application/json")
	if !allowedContainers[service] {
		http.Error(w, "servico nao permitido", http.StatusForbidden)
		return
	}

	name, err := ServiceContainerID(service)
	if err != nil || name == "" {
		_ = json.NewEncoder(w).Encode(ContainerStatus{Name: service, Running: false, Status: "ausente"})
		return
	}

	if systemd.Native {
		_ = json.NewEncoder(w).Encode(nativeStatus(r.Context(), service))
		return
	}

	format := "{{.State.Running}}|{{.State.Status}}|{{.Config.Image}}|{{.State.StartedAt}}"
	output, err := exec.Command("docker", "inspect", "--format", format, name).CombinedOutput()
	if err != nil {
		_ = json.NewEncoder(w).Encode(ContainerStatus{Name: service, Running: false, Status: "ausente"})
		return
	}

	parts := strings.SplitN(strings.TrimSpace(string(output)), "|", 4)
	if len(parts) != 4 {
		http.Error(w, "saida inesperada do docker inspect", http.StatusInternalServerError)
		return
	}
	running, _ := strconv.ParseBool(parts[0])
	response := ContainerStatus{Name: service, Running: running, Status: parts[1], Image: parts[2]}
	if running {
		response.StartedAt = parts[3]
	}
	_ = json.NewEncoder(w).Encode(response)
}

func (fw flushWriter) Write(p []byte) (int, error) {
	n, err := fw.w.Write(p)
	if fw.flusher != nil {
		fw.flusher.Flush()
	}
	return n, err
}

// nativeStatus traduz o estado da unidade para o formato que o painel ja usa.
func nativeStatus(ctx context.Context, service string) ContainerStatus {
	status := ContainerStatus{Name: service, Status: "ausente"}
	state, err := systemd.UnitState(ctx, systemd.UnitName(service))
	if err != nil || state["LoadState"] != "loaded" {
		return status
	}
	status.Running, status.Status = state["ActiveState"] == "active", state["SubState"]
	if started, err := time.Parse("Mon 2006-01-02 15:04:05 MST", state["ActiveEnterTimestamp"]); err == nil && status.Running {
		status.StartedAt = started.UTC().Format(time.RFC3339)
	}
	return status
}
