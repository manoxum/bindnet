package client

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// Target e a quem ligar. Trusted e a impressao digital que a pessoa confirmou.
type Target struct {
	Server   string
	Port     int
	Username string
	Password string
	Trusted  string
}

// SNX e o cliente instalado na imagem.
type SNX struct {
	Program  string
	StateDir string // onde o SNX lembra os certificados aceites
}

const patience = 90 * time.Second

// Connect faz uma tentativa. Com sucesso o SNX fica a correr sozinho em segundo plano.
func (s SNX) Connect(ctx context.Context, target Target) (Session, error) {
	// O SNX nao volta a perguntar por um certificado que ja aceitou: sem esta memoria
	// pergunta sempre, e quem confere a impressao digital somos nos.
	if known, err := filepath.Glob(filepath.Join(s.StateDir, "*.db")); err == nil {
		for _, file := range known {
			_ = os.Remove(file)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	args := []string{"-s", target.Server, "-u", target.Username}
	if target.Port != 0 {
		args = append(args, "-p", strconv.Itoa(target.Port))
	}
	cmd := exec.CommandContext(ctx, s.Program, args...)
	terminal, err := startOnPTY(cmd)
	if err != nil {
		return Session{}, err
	}
	defer terminal.Close()
	talk := &dialog{password: target.Password, trusted: target.Trusted}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		buffer := make([]byte, 4096)
		for {
			// Acaba com um erro de leitura quando o ultimo dono do terminal o fecha.
			n, err := terminal.Read(buffer)
			if answer := talk.feed(string(buffer[:n])); answer != "" {
				_, _ = terminal.WriteString(answer)
			}
			if talk.failure != nil {
				_ = cmd.Process.Kill()
			}
			if err != nil {
				return
			}
		}
	}()
	_ = cmd.Wait()
	select {
	case <-finished:
	case <-time.After(time.Second):
		// Ligado, o processo que fica em segundo plano pode manter o terminal aberto.
		terminal.Close()
		<-finished
	}
	if ctx.Err() != nil && !talk.up() && talk.failure == nil {
		return Session{}, errors.New("o gateway demorou demais a responder")
	}
	return talk.result()
}

// Disconnect termina a sessao. Sem sessao, nao faz nada.
func (s SNX) Disconnect() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = exec.CommandContext(ctx, s.Program, "-d").Run()
}
