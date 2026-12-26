package remote

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"bindnet/desktop/internal/system"
)

const prefix = "bindnet-remote-"

// process é o agente a correr. Fechar a entrada dele é a ordem de sair.
type process struct {
	mu      sync.Mutex
	input   io.WriteCloser
	command *exec.Cmd
	last    json.RawMessage
}

func (p *process) write(line []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, _ = p.input.Write(append(line, '\n'))
}

func (p *process) close() {
	_ = p.input.Close()
	time.AfterFunc(2*time.Second, func() { _ = p.command.Process.Kill() })
}

type event struct {
	Status   json.RawMessage `json:"status"`
	Transfer *struct {
		ID      string `json:"id"`
		Sent    int64  `json:"sent"`
		Done    bool   `json:"done"`
		Error   string `json:"error"`
		Offline bool   `json:"offline"`
	} `json:"transfer"`
	Received *struct {
		Node string `json:"node"`
		Name string `json:"name"`
		Path string `json:"path"`
		Size int64  `json:"size"`
	} `json:"received"`
}

func launch(dir string, handle func(event), ended func(*process)) (*process, error) {
	program, err := extract(dir)
	if err != nil {
		return nil, err
	}
	command := exec.Command(program)
	system.Quiet(command)
	command.Stderr = log.Writer()
	input, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	p := &process{input: input, command: command}
	go func() {
		lines := bufio.NewScanner(output)
		lines.Buffer(nil, 1<<20)
		for lines.Scan() {
			var e event
			if json.Unmarshal(lines.Bytes(), &e) == nil {
				handle(e)
			}
		}
		if err := command.Wait(); err != nil {
			log.Printf("o agente de controle remoto terminou: %v", err)
		}
		ended(p)
	}()
	return p, nil
}

// extract põe na pasta do programa o agente que vem dentro deste executável.
func extract(dir string) (string, error) {
	name, suffix := runtime.GOOS+"/"+prefix+runtime.GOARCH, ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	data, err := binaries.ReadFile("bin/" + name + suffix)
	if err != nil {
		return "", errors.New("esta versão do programa não o inclui")
	}
	sum := sha256.Sum256(data)
	folder := filepath.Join(dir, "bin")
	target := filepath.Join(folder, prefix+hex.EncodeToString(sum[:8])+suffix)
	if saved, err := os.ReadFile(target); err == nil && sha256.Sum256(saved) == sum {
		return target, nil
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	// As versões anteriores já não servem.
	if old, err := os.ReadDir(folder); err == nil {
		for _, entry := range old {
			if strings.HasPrefix(entry.Name(), prefix) {
				_ = os.Remove(filepath.Join(folder, entry.Name()))
			}
		}
	}
	return target, os.WriteFile(target, data, 0o700)
}
