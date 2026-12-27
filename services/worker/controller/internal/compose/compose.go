// Package compose reune as operacoes de docker/docker compose do worker:
// controle de ciclo de vida dos containers do stack, execucao de comandos
// no container do hotspot e resolucao da interface AP real do create_ap.
// E a camada de orquestracao Docker, sem logica de dominio (hotspot/rede).
package compose

const composeProjectName = "bindnet"

func composeArgs(args ...string) []string {
	return composeArgsWithFiles(nil, args...)
}

func composeArgsWithFiles(extraFiles []string, args ...string) []string {
	base := []string{
		"compose",
		"--project-name", composeProjectName,
		"--project-directory", "/workspace",
		"--env-file", EnvPath(),
		"-f", "/workspace/docker-compose.services.yml",
	}
	for _, file := range extraFiles {
		base = append(base, "-f", file)
	}
	return append(base, args...)
}

// ProjectName devolve o nome do projeto Compose deste stack.
func ProjectName() string {
	return composeProjectName
}
