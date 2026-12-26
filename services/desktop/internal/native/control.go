package native

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type ServiceState struct {
	Name    string
	Running bool
	Status  string
}

// Installed diz se há Bindnet sem Docker neste computador; não precisa de permissões.
func Installed() bool {
	_, err := os.Stat(UnitDir + "/" + Target)
	return err == nil
}

// Control executa start, stop ou restart em todos os serviços.
func Control(ctx context.Context, action string) error {
	if !Installed() {
		if action == "stop" {
			return nil
		}
		return errors.New("o Bindnet sem Docker não está instalado neste computador")
	}
	return systemctl(ctx, Arguments(action)...)
}

// Arguments são os do systemctl para uma ação. Parar só o alvo devolvia antes de os serviços
// acabarem; nomeando-os, o systemctl espera por todos.
func Arguments(action string) []string {
	if action == "stop" {
		return []string{action, Target, "bindnet-*.service"}
	}
	return []string{action, Target}
}

// States lê o estado dos serviços permanentes; as tarefas únicas acabam e não contam.
func States(ctx context.Context) ([]ServiceState, error) {
	output, err := exec.CommandContext(ctx, "systemctl", "show", "--property=Id,Type,ActiveState,SubState", "bindnet-*.service", "--all").Output()
	if err != nil {
		return nil, fmt.Errorf("systemctl show: %w", err)
	}
	return parseStates(string(output)), nil
}

func parseStates(text string) []ServiceState {
	var states []ServiceState
	for block := range strings.SplitSeq(strings.TrimSpace(text), "\n\n") {
		values := map[string]string{}
		for line := range strings.Lines(block) {
			key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			values[key] = value
		}
		name := strings.TrimSuffix(strings.TrimPrefix(values["Id"], "bindnet-"), ".service")
		if name == "" || values["Type"] == "oneshot" || strings.Contains(name, "@") {
			continue
		}
		states = append(states, ServiceState{name, values["ActiveState"] == "active", values["SubState"]})
	}
	return states
}

func systemctl(ctx context.Context, arguments ...string) error {
	if text, err := exec.CommandContext(ctx, "systemctl", arguments...).CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl %s: %s: %w", arguments[0], strings.TrimSpace(string(text)), err)
	}
	return nil
}

// PanelURL é o painel visto deste computador; env pode ser nil.
func PanelURL(env map[string]string) string {
	return "http://" + bridgeIP + ":" + Expand("${FRONTEND_PORT:-9090}", env)
}

// panelReady só aceita quando a API também responde: sem sessão, a resposta certa é 401.
func panelReady(ctx context.Context, address string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/api/auth/me", nil)
	if err != nil {
		return false
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false
	}
	response.Body.Close()
	return response.StatusCode == http.StatusUnauthorized
}
