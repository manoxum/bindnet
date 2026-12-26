//go:build linux

package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// WaitReady repete a verificação de saúde de um serviço até passar.
func WaitReady(ctx context.Context, name string) error {
	manifest, err := installed()
	if err != nil {
		return err
	}
	env, err := readSettings()
	if err != nil {
		return err
	}
	check, err := healthCommand(manifest.Compose.Services[name].Healthcheck.Test, env)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	for deadline := time.Now().Add(2 * time.Minute); ; {
		text, err := inside(ctx, name, check)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil || time.Now().After(deadline) {
			return fmt.Errorf("%s não ficou pronto: %w: %s", name, err, strings.TrimSpace(text))
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func healthCommand(test []string, env map[string]string) ([]string, error) {
	if len(test) < 2 {
		return nil, errors.New("sem verificação de saúde")
	}
	command := make([]string, 0, len(test)+1)
	if test[0] == "CMD-SHELL" {
		command = append(command, "/bin/sh", "-c")
	}
	for _, word := range test[1:] {
		command = append(command, Expand(word, env))
	}
	return command, nil
}

// inside corre um programa no espaço do processo principal do serviço, com o ambiente dele.
func inside(ctx context.Context, name string, arguments []string) (string, error) {
	output, err := exec.CommandContext(ctx, "systemctl", "show", "--property=MainPID", "--value", UnitName(name)).Output()
	pid := strings.TrimSpace(string(output))
	if err != nil || pid == "0" || pid == "" {
		return "", errors.New("o serviço não está em execução")
	}
	// Não /proc/<pid>/environ: o redis e o nginx escrevem por cima com o título do processo.
	environment, err := os.ReadFile(envFile(name))
	if err != nil {
		return "", err
	}
	command := exec.CommandContext(ctx, "nsenter", append([]string{"--target", pid, "--mount", "--net", "--root", "--"}, arguments...)...)
	command.Env = parseEnvironment(string(environment))
	text, err := command.CombinedOutput()
	return string(text), err
}

// parseEnvironment lê o que Generator.environment escreve.
func parseEnvironment(text string) []string {
	var pairs []string
	unescape := strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, "$", "\\`", "`")
	for line := range strings.Lines(text) {
		if key, value, found := strings.Cut(strings.TrimSuffix(line, "\n"), "="); found {
			pairs = append(pairs, key+"="+unescape.Replace(strings.TrimSuffix(strings.TrimPrefix(value, `"`), `"`)))
		}
	}
	return pairs
}
