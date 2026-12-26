package native

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func firewallUp(plan Network) error {
	for _, chain := range chains {
		if err := iptables(fmt.Sprintf(chain, "-N")); err != nil {
			return err
		}
	}
	for _, rule := range plan.rules() {
		if err := iptables(strings.Join(rule, " ")); err != nil {
			return err
		}
	}
	for _, hook := range hooks {
		if err := iptables(fmt.Sprintf(hook, "-I")); err != nil {
			return err
		}
	}
	return nil
}

// iptables usa o programa do serviço worker: o computador pode não o ter.
func iptables(line string) error {
	command := exec.Command("/sbin/iptables", append([]string{"-w"}, strings.Fields(line)...)...)
	if _, err := os.Stat(rootOf("worker") + "/usr/sbin/iptables"); err == nil {
		command.Path = "/usr/sbin/iptables"
	}
	command.Err = nil
	command.Dir = "/"
	command.SysProcAttr = &syscall.SysProcAttr{Chroot: rootOf("worker")}
	if text, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables %s: %s: %w", line, strings.TrimSpace(string(text)), err)
	}
	return nil
}
