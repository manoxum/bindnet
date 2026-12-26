//go:build linux

package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"

	"bindnet/desktop/internal/native"
	"bindnet/desktop/internal/system"
)

// open é o que o atalho do menu faz: na primeira vez instala, com uma página que mostra o progresso.
func open(ctx context.Context) error {
	if native.Installed() && installedVersion() == version {
		states, err := native.States(ctx)
		if err != nil {
			return err
		}
		for _, state := range states {
			if !state.Running {
				if err := elevated(ctx, nil, "start"); err != nil {
					return err
				}
				break
			}
		}
		return system.Open(native.PanelURL(nil))
	}
	return setup(ctx)
}

func installedVersion() string {
	text, _ := exec.Command(native.Program, "version").Output()
	return strings.TrimSpace(string(text))
}

// elevated corre o próprio programa como administrador; o sistema pede a senha à pessoa.
func elevated(ctx context.Context, line func(string), commands ...string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, "pkexec", append([]string{self}, commands...)...)
	output, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	var failure strings.Builder
	command.Stderr = &failure
	if err := command.Start(); err != nil {
		return errors.New("falta o pkexec; num terminal, use: sudo " + self + " install")
	}
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		if line != nil {
			line(scanner.Text())
		}
	}
	if err := command.Wait(); err != nil {
		if text := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(failure.String()), "[bindnet-native]")); text != "" {
			return errors.New(text)
		}
		return errors.New("a autorização não foi dada")
	}
	return nil
}
