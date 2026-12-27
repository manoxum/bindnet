package edge

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"bindnet/worker/internal/compose"
	"bindnet/worker/internal/compose/systemd"
)

// legacyEdgeService e o servico que o nginx de borda substituiu. Depois do
// deploy da versao nova ele fica orfao (fora do compose) e continua a
// ocupar as portas 80/443, impedindo o "nginx" de arrancar.
const legacyEdgeService = "nginx-ui"

// handleRetireLegacy para e remove o container orfao do nginx-ui DESTE
// projeto Compose. Rota fixa: nao aceita nomes nem parametros, nunca
// apaga volumes (docker rm sem -v) - o volume nginx_config e o mesmo do
// nginx novo. Chamada pelo job nginx-migrate antes de o nginx arrancar.
func handleRetireLegacy(w http.ResponseWriter, r *http.Request) {
	removed, err := retireLegacy(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"removed": removed})
}

func retireLegacy(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if systemd.Native {
		return []string{}, nil // o nginx-ui so existiu como container
	}
	output, err := exec.CommandContext(ctx, "docker", "ps", "-aq", "--no-trunc",
		"--filter", "label=com.docker.compose.project="+compose.ProjectName(),
		"--filter", "label=com.docker.compose.service="+legacyEdgeService).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("listar %s: %s: %w", legacyEdgeService, strings.TrimSpace(string(output)), err)
	}
	removed := []string{}
	for _, id := range strings.Fields(string(output)) {
		if out, err := exec.CommandContext(ctx, "docker", "stop", "-t", "15", id).CombinedOutput(); err != nil {
			return removed, fmt.Errorf("parar %s: %s: %w", legacyEdgeService, strings.TrimSpace(string(out)), err)
		}
		if out, err := exec.CommandContext(ctx, "docker", "rm", id).CombinedOutput(); err != nil {
			return removed, fmt.Errorf("remover %s: %s: %w", legacyEdgeService, strings.TrimSpace(string(out)), err)
		}
		log.Printf("[worker] container legado %s (%s) removido; volumes preservados", legacyEdgeService, id[:12])
		removed = append(removed, id[:12])
	}
	return removed, nil
}
