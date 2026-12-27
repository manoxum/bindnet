package systemd

import (
	"context"
	"fmt"
	"strings"
)

func tunnelUnit(name string) string { return "bindnet-newt@" + name + ".service" }

// TunnelControl liga ou desliga a unidade de um tunel; name ja vem validado.
func TunnelControl(ctx context.Context, name string, action ...string) error {
	args := append(append([]string{"systemctl"}, action...), tunnelUnit(name))
	if output, err := hostCommand(ctx, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func TunnelState(ctx context.Context, name string) (bool, string, error) {
	state, err := UnitState(ctx, tunnelUnit(name))
	return state["ActiveState"] == "active", state["SubState"], err
}
