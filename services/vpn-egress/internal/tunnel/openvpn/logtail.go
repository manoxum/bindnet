package openvpn

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
)

// logTail guarda so o fim do que o OpenVPN escreve (nivel verb baixo, sem
// segredos) para explicar porque saiu, em vez de um generico «exited».
type logTail struct {
	mu  sync.Mutex
	buf []byte
}

const logTailMax = 2048

func (t *logTail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > logTailMax {
		t.buf = t.buf[len(t.buf)-logTailMax:]
	}
	return len(p), nil
}

var logStamp = regexp.MustCompile(`^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d( us=\d+)? `)

// reason devolve a ultima linha util do OpenVPN, sem a data, ate 160 caracteres.
// «Exiting due to fatal error» nao explica nada: nesse caso usa a linha anterior
// (a causa real, por exemplo «TLS Error» ou «Options error»).
func (t *logTail) reason() string {
	t.mu.Lock()
	lines := bytes.Split(bytes.TrimSpace(t.buf), []byte("\n"))
	t.mu.Unlock()
	useful := []string{}
	for i := len(lines) - 1; i >= 0 && len(useful) < 4; i-- {
		line := logStamp.ReplaceAllString(strings.TrimSpace(string(lines[i])), "")
		if line != "" {
			useful = append(useful, line)
		}
	}
	if len(useful) == 0 {
		return ""
	}
	// Salta as linhas genericas finais e fica com a primeira que explica algo.
	line := useful[len(useful)-1]
	for _, candidate := range useful {
		if !strings.HasPrefix(candidate, "Exiting due to fatal error") && !strings.HasPrefix(candidate, "All connections have been connect-retry-max") {
			line = candidate
			break
		}
	}
	if len(line) > 160 {
		line = line[:160]
	}
	return line
}
