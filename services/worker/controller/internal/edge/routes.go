// Package edge aplica apenas acoes fixas sobre o nginx de borda (servico
// "nginx", antes "nginx-ui"): validar, recarregar e listar as aplicacoes
// compativeis na rede wnet. Nenhuma rota aceita comandos ou caminhos.
package edge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"bindnet/worker/internal/compose"
	"bindnet/worker/internal/network"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /edge/activate", func(w http.ResponseWriter, r *http.Request) {
		var config map[string]string
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&config); err != nil {
			http.Error(w, "configuração DNS inválida", http.StatusBadRequest)
			return
		}
		if err := activate(r.Context(), config); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Valida a configuracao atual (nginx -t) sem recarregar.
	mux.HandleFunc("GET /edge/check", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		result := struct {
			Running bool   `json:"running"`
			Valid   bool   `json:"valid"`
			Output  string `json:"output"`
		}{}
		id, running, err := edgeContainer()
		result.Running = running
		if err != nil {
			result.Output = err.Error()
		} else if running {
			output, testErr := exec.CommandContext(ctx, "docker", "exec", id, "nginx", "-t").CombinedOutput()
			result.Valid = testErr == nil
			result.Output = strings.TrimSpace(string(output))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	mux.HandleFunc("GET /edge/apps", handleApps)
	mux.HandleFunc("POST /edge/retire-legacy", handleRetireLegacy)
}

// edgeContainer devolve o container do nginx de borda: servico "nginx" ou,
// numa instalacao ainda nao migrada, o legado "nginx-ui".
func edgeContainer() (string, bool, error) {
	var lastErr error
	for _, service := range []string{"nginx", "nginx-ui"} {
		id, running, err := compose.ServiceContainerRunning(service)
		if err != nil {
			lastErr = err
			continue
		}
		if id != "" {
			return id, running, nil
		}
	}
	if lastErr != nil {
		return "", false, lastErr
	}
	return "", false, fmt.Errorf("nginx de borda não encontrado")
}

func activate(ctx context.Context, config map[string]string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	id, running, err := edgeContainer()
	if err != nil {
		return err
	}
	if !running {
		return fmt.Errorf("nginx de borda ainda não está em execução")
	}
	// Comandos e serviço são fixos; o pedido não aceita comandos nem caminhos.
	for _, args := range [][]string{{"exec", id, "nginx", "-t"}, {"exec", id, "nginx", "-s", "reload"}} {
		if output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("falha ao ativar HTTPS local: %s: %w", output, err)
		}
	}
	return network.SyncHostDNSRoutes(config)
}
