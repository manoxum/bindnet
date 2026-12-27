package edge

import (
	"context"
	"encoding/json"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"bindnet/worker/internal/compose/systemd"
)

// App e um container da rede wnet com as etiquetas io.bindnet.app*, que
// declaram uma aplicacao compativel com a integracao automatica do
// Bindnet (ex.: KaxaFirme). So campos fixos saem daqui: nada de variaveis
// de ambiente nem outras etiquetas do container.
type App struct {
	App       string `json:"app"`
	Container string `json:"container"`
	Project   string `json:"project"`
	Service   string `json:"service"`
	Port      string `json:"port"`
	Pair      string `json:"pair"`
	Subdomain string `json:"subdomain"`
	Running   bool   `json:"running"`
	Image     string `json:"image"`
}

var (
	appLabelValue  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	portLabelValue = regexp.MustCompile(`^[0-9]{1,5}$`)
	pairLabelValue = regexp.MustCompile(`^/[A-Za-z0-9/_-]{1,200}$`)
	containerName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
)

type inspected struct {
	Name   string `json:"Name"`
	Config struct {
		Image  string            `json:"Image"`
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
	State struct {
		Running bool `json:"Running"`
	} `json:"State"`
}

func handleApps(w http.ResponseWriter, r *http.Request) {
	apps, err := scanApps(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(apps)
}

// scanApps lista os containers ligados a wnet que declaram io.bindnet.app.
func scanApps(ctx context.Context) ([]App, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if systemd.Native {
		return []App{}, nil // sem Docker nao ha containers na wnet
	}
	// Inclui os frontends do KaxaFirme anteriores as etiquetas
	// io.bindnet.app (deploys antigos): filtrados depois por legacyApp.
	output, err := exec.CommandContext(ctx, "docker", "ps", "-a", "-q", "--no-trunc",
		"--filter", "network=wnet", "--filter", "label=com.docker.compose.service=frontend").Output()
	if err != nil {
		return nil, err
	}
	labelled, err := exec.CommandContext(ctx, "docker", "ps", "-a", "-q", "--no-trunc",
		"--filter", "network=wnet", "--filter", "label=io.bindnet.app").Output()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var ids []string
	for _, id := range append(strings.Fields(string(labelled)), strings.Fields(string(output))...) {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	apps := []App{}
	if len(ids) == 0 {
		return apps, nil
	}
	data, err := exec.CommandContext(ctx, "docker", append([]string{"inspect"}, ids...)...).Output()
	if err != nil {
		return nil, err
	}
	var containers []inspected
	if err := json.Unmarshal(data, &containers); err != nil {
		return nil, err
	}
	for _, c := range containers {
		if app, ok := parseApp(c); ok {
			apps = append(apps, app)
		}
	}
	return apps, nil
}

// parseApp descarta containers com etiquetas fora do formato esperado.
func parseApp(c inspected) (App, bool) {
	labels := legacyApp(c)
	app := App{
		App:       labels["io.bindnet.app"],
		Container: strings.TrimPrefix(c.Name, "/"),
		Project:   labels["com.docker.compose.project"],
		Service:   labels["com.docker.compose.service"],
		Port:      labels["io.bindnet.app.port"],
		Pair:      labels["io.bindnet.app.pair"],
		Subdomain: labels["io.bindnet.app.subdomain"],
		Running:   c.State.Running,
		Image:     c.Config.Image,
	}
	if app.Port == "" {
		app.Port = "80"
	}
	if app.Subdomain == "" {
		app.Subdomain = app.App
	}
	if !appLabelValue.MatchString(app.App) || !appLabelValue.MatchString(app.Subdomain) ||
		!portLabelValue.MatchString(app.Port) || !containerName.MatchString(app.Container) ||
		(app.Pair != "" && !pairLabelValue.MatchString(app.Pair)) {
		return App{}, false
	}
	return app, true
}

// legacyApp devolve as etiquetas efetivas do container: as io.bindnet.app*
// declaradas ou, para um frontend do KaxaFirme sem elas, os valores
// conhecidos dessa aplicacao.
func legacyApp(c inspected) map[string]string {
	labels := map[string]string{}
	for key, value := range c.Config.Labels {
		labels[key] = value
	}
	if labels["io.bindnet.app"] == "" && labels["com.docker.compose.service"] == "frontend" &&
		strings.Contains(c.Config.Image, "kaxafirme-frontend") {
		labels["io.bindnet.app"] = "kaxafirme"
		labels["io.bindnet.app.port"] = "80"
		labels["io.bindnet.app.pair"] = "/api/integrations/bindnet/auto-pair"
	}
	return labels
}
