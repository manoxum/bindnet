package routing

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func (c Config) commands() [][]string {
	mark := strconv.FormatUint(uint64(c.Mark), 10)
	priority := 20000 + (int(c.Mark)-BaseMark)*2
	return [][]string{
		{"-4", "route", "replace", "table", mark, "default", "dev", c.Device},
		{"-4", "rule", "add", "priority", strconv.Itoa(priority + 1), "fwmark", mark, "prohibit"},
		{"-4", "rule", "add", "priority", strconv.Itoa(priority), "fwmark", mark, "table", mark},
	}
}

// Install never changes the main routing table. The second rule forbids a
// fallback through main if OpenVPN removes its device or its route disappears.
func (c Config) Install(ctx context.Context) error {
	if err := c.Validate(); err != nil {
		return err
	}
	c.Remove()
	for _, args := range c.commands() {
		if out, err := exec.CommandContext(ctx, "ip", args...).CombinedOutput(); err != nil {
			c.Remove()
			return fmt.Errorf("VPN %s routing: %s", c.Device, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func (c Config) Remove() {
	if c.Validate() != nil {
		return
	}
	commands := c.commands()
	for _, args := range commands[1:] {
		args = append([]string{}, args...)
		args[2] = "del"
		_ = exec.Command("ip", args...).Run()
	}
	_ = exec.Command("ip", "-4", "route", "flush", "table", strconv.FormatUint(uint64(c.Mark), 10)).Run()
}
