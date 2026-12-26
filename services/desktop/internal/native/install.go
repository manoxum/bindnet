//go:build linux

package native

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

const manifestFile = StateDir + "/manifest.json"

// Install instala ou atualiza a partir do pacote e deixa o Bindnet a correr. Os dados ficam sempre.
func Install(ctx context.Context, payload io.Reader, report func(string)) error {
	if err := check(); err != nil {
		return err
	}
	staging := StateDir + "/rootfs.new"
	if err := errors.Join(os.RemoveAll(staging), os.MkdirAll(staging, 0o755)); err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	report("A copiar os serviços…")
	manifest, err := extract(ctx, payload, staging)
	if err != nil {
		return fmt.Errorf("o pacote não pôde ser aberto: %w", err)
	}
	report("A parar a versão anterior…")
	if err := Control(ctx, "stop"); err != nil {
		return err
	}
	if err := stopped(ctx); err != nil {
		return err
	}
	if err := errors.Join(os.RemoveAll(StateDir+"/rootfs"), os.Rename(staging, StateDir+"/rootfs")); err != nil {
		return err
	}
	if err := writeJSON(manifestFile, manifest); err != nil {
		return err
	}
	if err := installProgram(); err != nil {
		return err
	}
	report("A preparar os serviços…")
	return Apply(ctx, report)
}

// Apply volta a gerar as unidades com a configuração atual e inicia tudo.
func Apply(ctx context.Context, report func(string)) error {
	manifest, err := installed()
	if err != nil {
		return err
	}
	env, err := loadSettings(manifest, invokingHome())
	if err != nil {
		return err
	}
	network, err := Plan(manifest, env)
	if err != nil {
		return err
	}
	files, err := Generator{manifest, env, network, rootOf}.Files()
	if err != nil {
		return err
	}
	if err := Control(ctx, "stop"); err != nil {
		return err
	}
	for path, content := range files {
		mode := os.FileMode(0o644)
		if strings.HasSuffix(path, ".env") {
			mode = 0o600
		}
		if err := writeFile(path, content, mode); err != nil {
			return err
		}
	}
	if err := errors.Join(writeJSON(networkFile, network), os.MkdirAll(ConfigDir+"/tunnels", 0o700)); err != nil {
		return err
	}
	if err := prepareVolumes(manifest, env); err != nil {
		return err
	}
	if err := systemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	report("A iniciar o Bindnet…")
	if err := systemctl(ctx, "enable", Target); err != nil {
		return err
	}
	if err := Control(ctx, "start"); err != nil {
		return err
	}
	return waitPanel(ctx, env)
}

// check recusa o que o programa não consegue servir, antes de mexer em alguma coisa.
func check() error {
	if os.Geteuid() != 0 {
		return errors.New("a instalação precisa de permissões de administrador")
	}
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return errors.New("este sistema não usa o systemd, de que o Bindnet sem Docker precisa")
	}
	for _, tool := range []string{"tar", "nmcli"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("falta o programa %s (o Bindnet precisa do tar e do NetworkManager)", tool)
		}
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	for _, item := range interfaces {
		addresses, _ := item.Addrs()
		for _, address := range addresses {
			if strings.HasPrefix(address.String(), bridgeIP+"/") && item.Name != bridgeName {
				return errors.New("o Bindnet já está a correr em Docker neste computador; pare-o e retire-o antes de instalar sem Docker")
			}
		}
	}
	if _, err := os.Stat(manifestFile); err == nil {
		return nil // atualização: as portas são nossas
	}
	for _, port := range []string{"80", "443"} {
		listener, err := net.Listen("tcp", ":"+port)
		if err != nil {
			return fmt.Errorf("a porta %s já está a ser usada por outro programa", port)
		}
		listener.Close()
	}
	return nil
}

func waitPanel(ctx context.Context, env map[string]string) error {
	address := PanelURL(env)
	for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline); time.Sleep(time.Second) {
		if panelReady(ctx, address) {
			return nil
		}
	}
	return errors.New("os serviços foram instalados, mas o painel não respondeu; veja «journalctl -u 'bindnet-*'»")
}

func installed() (Manifest, error) {
	var manifest Manifest
	data, err := os.ReadFile(manifestFile)
	if errors.Is(err, os.ErrNotExist) {
		return manifest, errors.New("o Bindnet sem Docker não está instalado neste computador")
	}
	if err == nil {
		err = json.Unmarshal(data, &manifest)
	}
	return manifest, err
}
