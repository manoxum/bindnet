// Package native instala e controla o Bindnet sem Docker: cada serviço do docker-compose passa a
// unidade systemd, com o sistema de ficheiros da sua imagem e a mesma rede interna.
//
// O docker-compose continua a ser a única definição dos serviços: vai dentro do instalador,
// ainda com as variáveis por resolver, e é convertido na instalação.
package native

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

const (
	StateDir   = "/var/lib/bindnet"
	ConfigDir  = "/etc/bindnet"
	UnitDir    = "/etc/systemd/system"
	Program    = "/usr/local/lib/bindnet/bindnet-native"
	Target     = "bindnet.target"
	bridgeIP   = "10.91.0.1"
	bridgeName = "br-bindnet"
)

// Manifest acompanha os sistemas de ficheiros no pacote.
type Manifest struct {
	Version string           `json:"version"`
	Compose Compose          `json:"compose"`
	Images  map[string]Image `json:"images"` // por serviço
}

// Image é a parte da configuração da imagem que o arranque usa.
type Image struct {
	Root                         string // pasta em rootfs; serviços com a mesma imagem partilham-na
	Entrypoint, Cmd, Env         []string
	WorkingDir, User, StopSignal string
}

type Compose struct {
	Services map[string]Service `json:"services"`
}

type Service struct {
	Command     words                 `json:"command"`
	Entrypoint  words                 `json:"entrypoint"`
	Environment map[string]*string    `json:"environment"`
	EnvFile     []any                 `json:"env_file"`
	DependsOn   map[string]dependency `json:"depends_on"`
	Networks    map[string]*attached  `json:"networks"`
	NetworkMode string                `json:"network_mode"`
	Ports       ports                 `json:"ports"`
	Volumes     []volume              `json:"volumes"`
	Tmpfs       words                 `json:"tmpfs"`
	Devices     []device              `json:"devices"`
	CapAdd      []string              `json:"cap_add"`
	CapDrop     []string              `json:"cap_drop"`
	SecurityOpt []string              `json:"security_opt"`
	Sysctls     map[string]string     `json:"sysctls"`
	Healthcheck struct{ Test words }  `json:"healthcheck"`
	Privileged  bool                  `json:"privileged"`
	ReadOnly    bool                  `json:"read_only"`
	Restart     string                `json:"restart"`
	StopGrace   string                `json:"stop_grace_period"`
	MemLimit    string                `json:"mem_limit"`
	PidsLimit   int                   `json:"pids_limit"`
}

type dependency struct{ Condition string }

type attached struct {
	Address string   `json:"ipv4_address"`
	Aliases []string `json:"aliases"`
}

type volume struct {
	Type, Source, Target string
	ReadOnly             bool `json:"read_only"`
}

type device struct{ Source, Target string }

// words aceita as duas formas do compose: texto ou lista.
type words []string

func (w *words) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*w = strings.Fields(text)
		return nil
	}
	return json.Unmarshal(data, (*[]string)(w))
}

// port publica Target do serviço em Address:Published deste computador.
type port struct {
	Address   string `json:"host_ip"`
	Published string `json:"published"`
	Target    string `json:"target"`
}

type ports []port

func (p *ports) UnmarshalJSON(data []byte) error {
	var items []any
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	for _, item := range items {
		switch value := item.(type) {
		case string:
			// As variáveis também têm «:»; só contam os que estão fora de ${…}.
			parts := splitOutside(value)
			if len(parts) == 2 {
				parts = append([]string{""}, parts...)
			}
			if len(parts) != 3 {
				return fmt.Errorf("porta não suportada: %s", value)
			}
			*p = append(*p, port{parts[0], parts[1], parts[2]})
		case map[string]any:
			host, _ := value["host_ip"].(string)
			*p = append(*p, port{host, fmt.Sprint(value["published"]), fmt.Sprint(value["target"])})
		}
	}
	return nil
}

func splitOutside(text string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range text {
		switch {
		case r == '{':
			depth++
		case r == '}':
			depth--
		case r == ':' && depth == 0:
			parts = append(parts, text[start:i])
			start = i + 1
		}
	}
	return append(parts, text[start:])
}

// Excluded são os serviços que só servem o próprio Docker.
var excluded = map[string]bool{"docker-host-config": true}

// Portable tira do compose o que só existe na máquina onde foi gerado: a pasta do código, o Docker
// e os caminhos dos ficheiros de ambiente (na instalação há um só).
func (c Compose) Portable() Compose {
	services := map[string]Service{}
	for name, service := range c.Services {
		if excluded[name] {
			continue
		}
		if len(service.EnvFile) > 0 {
			service.EnvFile = []any{"bindnet.env"}
		}
		service.Volumes = slices.DeleteFunc(slices.Clone(service.Volumes), func(v volume) bool {
			return v.Target == "/workspace" || strings.HasSuffix(v.Source, "docker.sock")
		})
		services[name] = service
	}
	return Compose{services}
}

// Names devolve os serviços instalados, por ordem alfabética.
func (m Manifest) Names() []string {
	var names []string
	for name := range m.Compose.Services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
