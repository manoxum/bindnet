package compose

import (
	"log"
	"net/http"
	"os/exec"

	"bindnet/worker/internal/compose/systemd"
)

// flushWriter repassa cada escrita imediatamente ao cliente, necessario
// para transmitir "docker logs -f" em tempo real em vez de bufferizar.
type flushWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

func handleContainerLogs(w http.ResponseWriter, r *http.Request) {
	service := r.PathValue("name")
	if !allowedContainers[service] {
		http.Error(w, "servico nao permitido", http.StatusForbidden)
		return
	}

	tail := r.URL.Query().Get("tail")
	if tail == "" {
		tail = "200"
	}
	since, follow := r.URL.Query().Get("since"), r.URL.Query().Get("follow") == "true"
	args := composeArgs("logs", "--tail", tail)
	if since != "" {
		// --since filtra por timestamp (RFC3339) - usado pelo "Limpar
		// logs" do painel (ver hotspot_logs.go em services/backend), sem
		// efeito quando ausente (comportamento igual ao de antes para
		// dns-provider e outros chamadores deste endpoint).
		args = append(args, "--since", since)
	}
	if follow {
		args = append(args, "-f")
	}
	args = append(args, service)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	flusher, _ := w.(http.Flusher)

	cmd := exec.CommandContext(r.Context(), "docker", args...)
	if systemd.Native {
		cmd = systemd.LogsCommand(r.Context(), service, tail, since, follow)
	}
	cmd.Stdout = flushWriter{w, flusher}
	cmd.Stderr = flushWriter{w, flusher}
	if err := cmd.Run(); err != nil {
		log.Printf("[worker] leitura dos logs de %s encerrou: %v", service, err)
	}
}
