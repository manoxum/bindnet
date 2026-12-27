package hostdir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HostDir e a pasta do host (BINDNET_HOST_FILES_DIR, montada em /host-files
// no backend) para onde as caixas de rececao copiam os ficheiros recebidos.
// O backend so escreve dentro dela: caminhos relativos, sem "..", sem seguir
// ligacoes simbolicas para fora.
type HostDir struct {
	Root string
	// Label e o caminho no host, so para mostrar no painel.
	Label string
}

var (
	errFolder      = errors.New("pasta invalida (caminho relativo dentro da pasta do host, sem ..)")
	ErrUnavailable = errors.New("pasta do host nao montada (BINDNET_HOST_FILES_DIR)")
)

// Available indica se a pasta do host esta montada.
func (h HostDir) Available() bool {
	if h.Root == "" {
		return false
	}
	info, err := os.Stat(h.Root)
	return err == nil && info.IsDir()
}

// CleanFolder normaliza um caminho relativo ("" e "." = a propria raiz).
func CleanFolder(rel string) (string, error) {
	rel = strings.Trim(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"), "/")
	if rel == "" || rel == "." {
		return "", nil
	}
	clean := filepath.ToSlash(filepath.Clean(rel))
	if clean == ".." || strings.HasPrefix(clean, "../") || len(clean) > 240 {
		return "", errFolder
	}
	for _, part := range strings.Split(clean, "/") {
		if strings.ContainsFunc(part, func(r rune) bool { return r < 32 || r == 127 }) {
			return "", errFolder
		}
	}
	return clean, nil
}

// Resolve devolve o caminho absoluto de uma pasta existente, garantindo que
// (depois de resolver ligacoes simbolicas) continua dentro da raiz.
func (h HostDir) Resolve(rel string) (string, error) {
	rel, err := CleanFolder(rel)
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(h.Root)
	if err != nil {
		return "", fmt.Errorf("pasta do host indisponivel: %w", err)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, rel))
	if err != nil {
		return "", fmt.Errorf("pasta %q inexistente", rel)
	}
	if path != root && !strings.HasPrefix(path, root+string(os.PathSeparator)) {
		return "", errFolder
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return "", fmt.Errorf("%q nao e uma pasta", rel)
	}
	return path, nil
}
