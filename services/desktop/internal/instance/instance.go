// Package instance garante um só programa por pessoa e deixa o segundo mostrar a janela do primeiro.
package instance

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Header leva o segredo que só o dono da pasta privada consegue ler.
const Header = "X-Bindnet-Control"

type Descriptor struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

type Instance struct {
	dir  string
	lock *os.File
}

// Acquire devolve nil sem erro quando já há outro programa aberto.
func Acquire(dir string) (*Instance, error) {
	lock, err := os.OpenFile(filepath.Join(dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	taken, err := lockFile(lock)
	if err != nil || !taken {
		lock.Close()
		return nil, err
	}
	return &Instance{dir, lock}, nil
}

func (i *Instance) Publish(descriptor Descriptor) error {
	data, err := json.Marshal(descriptor)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(i.dir, "control.json"), data, 0o600)
}

func (i *Instance) Close() {
	_ = os.Remove(filepath.Join(i.dir, "control.json"))
	_ = i.lock.Close()
}

// Ask pede uma ação (show ou quit) ao programa que já está aberto.
func Ask(dir, action string) error {
	var failure error
	// Pode estar ainda a arrancar.
	for range 20 {
		if failure = ask(dir, action); failure == nil {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return failure
}

func ask(dir, action string) error {
	data, err := os.ReadFile(filepath.Join(dir, "control.json"))
	if err != nil {
		return err
	}
	var descriptor Descriptor
	if err := json.Unmarshal(data, &descriptor); err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, descriptor.URL+"/control/"+action, bytes.NewReader(nil))
	if err != nil {
		return err
	}
	request.Header.Set(Header, descriptor.Secret)
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}} // sem proxy: é este computador
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return errors.New("o Bindnet aberto recusou o pedido")
	}
	return nil
}
