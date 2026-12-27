package compose

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// buildComposeFile declara o "build:" de cada servico; ele inclui o
// docker-compose.services.yml, entao e usado sozinho (sem -f duplicado).
const buildComposeFile = "/workspace/docker-compose.assets.build.yml"

// ensureImages garante que a imagem de cada servico exista localmente.
// As imagens sao privadas no registry (pull negado sem login), entao em vez
// de depender do pull, quando a imagem falta ela e construida a partir do
// codigo em /workspace. Chamar com lifecycleMutex ja tomado.
func ensureImages(services ...string) error {
	for _, service := range services {
		image, ok := serviceImage(service)
		if !ok || image == "" {
			continue
		}
		if exec.Command("docker", "image", "inspect", image).Run() == nil {
			continue
		}
		log.Printf("[worker] imagem %s ausente: construindo servico %s", image, service)
		args := []string{
			"compose",
			"--project-name", composeProjectName,
			"--project-directory", "/workspace",
			"--env-file", EnvPath(),
			"-f", buildComposeFile,
			"build", service,
		}
		if output, err := exec.Command("docker", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("build da imagem %s falhou: %s: %w", image, strings.TrimSpace(string(output)), err)
		}
	}
	return nil
}

// serviceImage resolve o nome final da imagem do servico via "compose config".
func serviceImage(service string) (string, bool) {
	output, err := exec.Command("docker", composeArgs("config", "--format", "json")...).Output()
	if err != nil {
		return "", false
	}
	var cfg struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	}
	if json.Unmarshal(output, &cfg) != nil {
		return "", false
	}
	image := cfg.Services[service].Image
	return image, image != ""
}
