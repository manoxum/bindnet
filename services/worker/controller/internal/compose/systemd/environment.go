package systemd

import (
	"os"
	"strings"
)

// Environment reutiliza o ambiente do servico, como faz o "docker exec".
// Vem do ficheiro da unidade e nao de /proc/<pid>/environ, que o nginx e o
// redis apagam ao mudar o titulo do processo.
func Environment(unit string) []string {
	service := strings.TrimSuffix(strings.TrimPrefix(unit, "bindnet-"), ".service")
	data, err := os.ReadFile("/proc/1/root/etc/bindnet/services/" + service + ".env")
	if err != nil {
		return os.Environ()
	}
	return parseEnvironment(string(data))
}

func parseEnvironment(text string) []string {
	var pairs []string
	unescape := strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, "$", "\\`", "`")
	for _, line := range strings.Split(text, "\n") {
		if key, value, found := strings.Cut(line, "="); found {
			pairs = append(pairs, key+"="+unescape.Replace(strings.TrimSuffix(strings.TrimPrefix(value, `"`), `"`)))
		}
	}
	return pairs
}
