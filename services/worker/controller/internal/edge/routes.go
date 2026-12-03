// Package edge aplica apenas a ativação fixa dos serviços HTTPS locais.
package edge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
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
}

func activate(ctx context.Context, config map[string]string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	id, running, err := compose.ServiceContainerRunning("nginx-ui")
	if err != nil {
		return err
	}
	if !running {
		return fmt.Errorf("nginx-ui ainda não está em execução")
	}
	// Comandos e serviço são fixos; o pedido não aceita comandos nem caminhos.
	for _, args := range [][]string{{"exec", id, "nginx", "-t"}, {"exec", id, "nginx", "-s", "reload"}} {
		if output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("falha ao ativar HTTPS local: %s: %w", output, err)
		}
	}
	return network.SyncHostDNSRoutes(config)
}
