// Package stack inicia e para o Bindnet instalado neste computador, pelo Docker Compose ou pelo systemd.
//
// Em Docker usa só as etiquetas dos contentores: não lê o .env, não recria contentores e não toca em volumes.
package stack

import (
	"context"
	"errors"
	"log"
	"os/exec"
	"sort"
	"strings"
	"time"

	"bindnet/desktop/internal/native"
	"bindnet/desktop/internal/system"
)

const (
	Absent  = "absent" // não há Docker, ou o Bindnet não está instalado aqui
	Running = "running"
	Partial = "partial"
	Stopped = "stopped"
)

type Service struct {
	Name    string `json:"name"`
	Running bool   `json:"running"`
}

type State struct {
	State    string    `json:"state"`
	Services []Service `json:"services"`
}

type Stack struct{ Project string }

const format = `{{index .Config.Labels "com.docker.compose.service"}}|{{.State.Running}}|{{.HostConfig.RestartPolicy.Name}}`

// Read devolve o estado; sem Docker acessível é Absent.
func (s Stack) Read(ctx context.Context) State {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if native.Installed() {
		return readNative(ctx)
	}
	ids, err := output(ctx, "ps", "--all", "--quiet", "--filter", "label=com.docker.compose.project="+s.Project)
	if err != nil || strings.TrimSpace(ids) == "" {
		return State{State: Absent, Services: []Service{}}
	}
	details, err := output(ctx, append([]string{"inspect", "--format", format}, strings.Fields(ids)...)...)
	if err != nil {
		return State{State: Absent, Services: []Service{}}
	}
	return parse(details)
}

func parse(details string) State {
	services := []Service{}
	for line := range strings.Lines(details) {
		fields := strings.Split(strings.TrimSpace(line), "|")
		// Sem política de reinício é uma tarefa única (migração, preparação): acaba e fica parada.
		if len(fields) != 3 || fields[2] == "no" || fields[2] == "" {
			continue
		}
		services = append(services, Service{fields[0], fields[1] == "true"})
	}
	return summarize(services)
}

func summarize(services []Service) State {
	up := 0
	for _, service := range services {
		if service.Running {
			up++
		}
	}
	sort.Slice(services, func(i, j int) bool { return services[i].Name < services[j].Name })
	state := Partial
	switch {
	case len(services) == 0:
		state = Absent
	case up == len(services):
		state = Running
	case up == 0:
		state = Stopped
	}
	return State{state, services}
}

// Control executa start, stop ou restart.
func (s Stack) Control(ctx context.Context, action string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var steps []string
	switch action {
	case "start", "stop":
		steps = []string{action}
	case "restart":
		// Parar e iniciar respeita a ordem das dependências; «compose restart» não.
		steps = []string{"stop", "start"}
	default:
		return errors.New("Ação desconhecida.")
	}
	if native.Installed() {
		return controlNative(ctx, action)
	}
	for _, step := range steps {
		log.Printf("docker compose %s (%s)", step, s.Project)
		if text, err := output(ctx, "compose", "--project-name", s.Project, step); err != nil {
			log.Printf("docker compose %s falhou: %v: %s", step, err, text)
			return errors.New("O Docker não conseguiu concluir a ação. " + lastLine(text))
		}
	}
	return nil
}

func output(ctx context.Context, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, "docker", arguments...)
	system.Quiet(command)
	text, err := command.CombinedOutput()
	return string(text), err
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
