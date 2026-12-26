//go:build linux

package native

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Generator converte o compose em ficheiros de unidade e de ambiente.
type Generator struct {
	Manifest Manifest
	Env      map[string]string
	Network  Network
	Root     func(root string) string // onde está um sistema de ficheiros
}

func UnitName(service string) string { return "bindnet-" + service + ".service" }
func rootOf(root string) string      { return StateDir + "/rootfs/" + root }
func envFile(service string) string  { return ConfigDir + "/services/" + service + ".env" }
func volumeDir(name string) string   { return StateDir + "/volumes/" + name }

// Files devolve o conteúdo de cada ficheiro, por caminho.
func (g Generator) Files() (map[string]string, error) {
	files := map[string]string{}
	var units []string
	for _, name := range g.Manifest.Names() {
		unit, err := g.unit(name)
		if err != nil {
			return nil, err
		}
		files[filepath.Join(UnitDir, UnitName(name))] = unit
		files[envFile(name)] = g.environment(name)
		units = append(units, UnitName(name))
	}
	files[filepath.Join(UnitDir, "bindnet-network.service")] = networkUnit
	files[filepath.Join(UnitDir, "bindnet-names@.service")] = namesUnit
	files[filepath.Join(UnitDir, "bindnet-ready@.service")] = readyUnit
	files[filepath.Join(UnitDir, "bindnet-newt@.service")] = newtUnit
	files[filepath.Join(UnitDir, Target)] = "[Unit]\nDescription=Bindnet\nWants=" + strings.Join(units, " ") +
		"\nAfter=network.target\n\n[Install]\nWantedBy=multi-user.target\n"
	files[ConfigDir+"/resolv.conf"] = "nameserver " + namesAddress + "\noptions ndots:0\n"
	return files, nil
}

func (g Generator) unit(name string) (string, error) {
	service, image := g.Manifest.Compose.Services[name], g.Manifest.Images[name]
	var unit, run []string
	add := func(format string, values ...any) { run = append(run, fmt.Sprintf(format, values...)) }
	unit = append(unit, "[Unit]", "Description=Bindnet: "+name, "PartOf="+Target, "Requires=bindnet-network.service", "StartLimitIntervalSec=0")
	after := []string{"bindnet-network.service"}
	for _, other := range slices.Sorted(maps.Keys(service.DependsOn)) {
		if excluded[other] {
			continue
		}
		after = append(after, UnitName(other))
		kind := "Wants"
		switch service.DependsOn[other].Condition {
		case "service_completed_successfully":
			kind = "Requires"
		case "service_healthy":
			after = append(after, "bindnet-ready@"+other+".service")
			unit = append(unit, "Requires=bindnet-ready@"+other+".service")
		}
		unit = append(unit, kind+"="+UnitName(other))
	}
	host := service.NetworkMode == "host"
	if !host {
		after = append(after, "bindnet-names@"+name+".service")
		unit = append(unit, "Wants=bindnet-names@"+name+".service")
	}
	unit = append(unit, "After="+strings.Join(after, " "), "")

	command, err := g.command(name, service, image)
	if err != nil {
		return "", err
	}
	add("ExecStart=%s", command)
	if service.Restart == "no" {
		add("Type=oneshot\nRemainAfterExit=yes\nTimeoutStartSec=10min")
	} else {
		add("Type=exec\nRestart=always\nRestartSec=2")
	}
	grace := service.StopGrace
	if grace == "" {
		grace = "10s"
	}
	// Como o Docker: o sinal vai só ao processo principal e o resto morre com ele.
	add("KillMode=mixed\nTimeoutStopSec=%s", grace)
	if image.StopSignal != "" {
		add("KillSignal=%s", image.StopSignal)
	}
	if image.User != "" {
		user, group, _ := strings.Cut(image.User, ":")
		add("User=%s", user)
		if group != "" {
			add("Group=%s", group)
		}
	}
	add("RootDirectory=%s\nMountAPIVFS=yes\nEnvironmentFile=%s", rootOf(image.Root), envFile(name))
	if image.WorkingDir != "" {
		add("WorkingDirectory=%s", image.WorkingDir)
	}
	if host {
		add("BindReadOnlyPaths=/etc/resolv.conf /etc/hosts")
	} else {
		add("NetworkNamespacePath=/run/netns/bindnet-%s\nBindReadOnlyPaths=%s/resolv.conf:/etc/resolv.conf", name, ConfigDir)
	}
	writable := g.mounts(name, service, add)
	confine(service, writable, add)
	return strings.Join(unit, "\n") + "\n[Service]\n" + strings.Join(run, "\n") + "\n", nil
}

// environment junta imagem, env_file e compose, por esta ordem.
func (g Generator) environment(name string) string {
	service, values := g.Manifest.Compose.Services[name], map[string]string{}
	for _, pair := range g.Manifest.Images[name].Env {
		key, value, _ := strings.Cut(pair, "=")
		values[key] = value
	}
	if len(service.EnvFile) > 0 {
		maps.Copy(values, g.Env)
	}
	for key, value := range service.Environment {
		if value == nil {
			values[key] = g.Env[key]
		} else {
			values[key] = Expand(*value, g.Env)
		}
	}
	if name == "worker" {
		values["BINDNET_RUNTIME"] = "native"
	}
	keys := slices.Collect(maps.Keys(values))
	sort.Strings(keys)
	var out strings.Builder
	for _, key := range keys {
		fmt.Fprintf(&out, "%s=\"%s\"\n", key, strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`", "\n", " ").Replace(values[key]))
	}
	return out.String()
}
