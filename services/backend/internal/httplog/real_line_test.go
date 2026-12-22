package httplog

import (
	"bufio"
	"os"
	"testing"
)

// Linhas produzidas por um nginx real com confBody (HTTPLOG_SAMPLE aponta
// para o ficheiro); sem a variavel, o teste e ignorado.
func TestParseRealNginxLines(t *testing.T) {
	path := os.Getenv("HTTPLOG_SAMPLE")
	if path == "" {
		t.Skip("HTTPLOG_SAMPLE nao definido")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	n := 0
	for scanner.Scan() {
		r, ok := parseLine(scanner.Bytes())
		if !ok || r.Status == 0 || r.Method == "" {
			t.Fatalf("linha nao interpretada: %s", scanner.Text())
		}
		t.Logf("%+v", r)
		n++
	}
	if n == 0 {
		t.Fatal("amostra vazia")
	}
}
