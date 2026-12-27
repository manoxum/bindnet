// Package hostnet reune o que steer e snx partilham: comandos, bridge e saltos do FORWARD.
package hostnet

import (
	"fmt"
	"os/exec"
	"strings"
)

// Run e substituivel nos testes; devolve a saida combinada.
var Run = func(stdin string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
