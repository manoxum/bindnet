package tunnel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bindnet/worker/internal/compose/systemd"
)

// Sem Docker cada tunel e uma instancia da unidade "bindnet-newt@", instalada
// com o Bindnet; aqui so se escreve o ambiente dela e se liga ou desliga.
const nativeTunnelDir = "/etc/bindnet/tunnels"

func nativeEnvPath(name string) string { return filepath.Join(nativeTunnelDir, name+".env") }

func nativeStart(ctx context.Context, name string, c credentials) error {
	path := nativeEnvPath(name)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		quote := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`").Replace
		content := fmt.Sprintf("PANGOLIN_ENDPOINT=\"%s\"\nNEWT_ID=\"%s\"\nNEWT_SECRET=\"%s\"\nDISABLE_CLIENTS=true\nDISABLE_SSH=true\nHEALTH_FILE=/run/%s/healthy\n",
			quote(c.Endpoint), quote(c.NewtID), quote(c.Secret), name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return err
		}
	}
	return systemd.TunnelControl(ctx, name, "enable", "--now")
}

func nativeDelete(ctx context.Context, name string) error {
	if _, err := os.Stat(nativeEnvPath(name)); os.IsNotExist(err) {
		return nil
	}
	if err := systemd.TunnelControl(ctx, name, "disable", "--now"); err != nil {
		return err
	}
	return os.Remove(nativeEnvPath(name))
}

// nativeStatus usa os mesmos campos do estado de um container.
func nativeStatus(ctx context.Context, name string) (map[string]any, error) {
	status := map[string]any{"running": false, "status": "", "image": image, "health": ""}
	if _, err := os.Stat(nativeEnvPath(name)); os.IsNotExist(err) {
		return status, nil
	}
	running, state, err := systemd.TunnelState(ctx, name)
	if err != nil {
		return nil, err
	}
	status["running"], status["status"] = running, state
	if running {
		status["health"] = "starting"
		if _, err := os.Stat("/proc/1/root/run/" + name + "/healthy"); err == nil {
			status["health"] = "healthy"
		}
	}
	return status, nil
}
