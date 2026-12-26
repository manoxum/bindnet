// Package config guarda as preferências deste programa e, no porta-chaves do sistema, a sessão.
package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

const (
	DefaultServer = "https://admin.bindnet.local.com"
	service       = "com.bindnet.Desktop"
)

type Config struct {
	Server string `json:"server"`
	dir    string
}

// Dir é a pasta privada do programa.
func Dir() (string, error) {
	if dir := os.Getenv("BINDNET_DESKTOP_DIR"); dir != "" {
		return dir, os.MkdirAll(dir, 0o700)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "bindnet-desktop")
	return dir, os.MkdirAll(dir, 0o700)
}

func Load(dir string) Config {
	config := Config{dir: dir}
	if data, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil {
		_ = json.Unmarshal(data, &config)
	}
	if config.Server == "" {
		config.Server = DefaultServer
	}
	return config
}

func (c Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.dir, "config.json"), data, 0o600)
}

// Entrar e sair logo a seguir não podem trocar de ordem no porta-chaves.
var keychain sync.Mutex

// Token lê a sessão do servidor; vazio se não houver.
func Token(server string) string {
	keychain.Lock()
	defer keychain.Unlock()
	token, err := keyring.Get(service, server)
	if err != nil && err != keyring.ErrNotFound {
		log.Printf("porta-chaves indisponível, a sessão terá de ser iniciada: %v", err)
	}
	return token
}

// SaveToken guarda só a sessão; a senha nunca é guardada. Vazio apaga.
func SaveToken(server, token string) {
	keychain.Lock()
	defer keychain.Unlock()
	var err error
	if token == "" {
		if err = keyring.Delete(service, server); err == keyring.ErrNotFound {
			err = nil
		}
	} else {
		err = keyring.Set(service, server, token)
	}
	if err != nil {
		log.Printf("a sessão só dura até sair, sem porta-chaves: %v", err)
	}
}

// Downloads é a pasta onde ficam os ficheiros recebidos.
func Downloads() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(downloadsDir(home), "Bindnet")
}
