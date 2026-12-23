package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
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

const (
	maxFolderDepth = 4
	maxFolders     = 500
)

var (
	errFolder          = errors.New("pasta invalida (caminho relativo dentro da pasta do host, sem ..)")
	errHostUnavailable = errors.New("pasta do host nao montada (BINDNET_HOST_FILES_DIR)")
)

// Available indica se a pasta do host esta montada.
func (h HostDir) Available() bool {
	if h.Root == "" {
		return false
	}
	info, err := os.Stat(h.Root)
	return err == nil && info.IsDir()
}

// cleanFolder normaliza um caminho relativo ("" e "." = a propria raiz).
func cleanFolder(rel string) (string, error) {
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

// resolve devolve o caminho absoluto de uma pasta existente, garantindo que
// (depois de resolver ligacoes simbolicas) continua dentro da raiz.
func (h HostDir) resolve(rel string) (string, error) {
	rel, err := cleanFolder(rel)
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

// Folders lista as subpastas (ate maxFolderDepth niveis), ignorando as ocultas.
func (h HostDir) Folders() ([]string, error) {
	root, err := filepath.EvalSymlinks(h.Root)
	if err != nil {
		return nil, err
	}
	folders := []string{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || path == root {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if strings.HasPrefix(d.Name(), ".") || len(folders) >= maxFolders {
			return fs.SkipDir
		}
		folders = append(folders, filepath.ToSlash(rel))
		if strings.Count(rel, string(os.PathSeparator)) >= maxFolderDepth-1 {
			return fs.SkipDir
		}
		return nil
	})
	sort.Strings(folders)
	return folders, err
}

// Create cria uma pasta (e as intermedias) dentro da raiz.
func (h HostDir) Create(rel string) (string, error) {
	rel, err := cleanFolder(rel)
	if err != nil || rel == "" {
		return "", errFolder
	}
	root, err := h.resolve("")
	if err != nil {
		return "", err
	}
	parent := filepath.Dir(rel)
	if parent != "." {
		if _, err := os.Stat(filepath.Join(root, parent)); errors.Is(err, fs.ErrNotExist) {
			if _, err := h.Create(parent); err != nil {
				return "", err
			}
		}
	}
	parentPath, err := h.resolve(filepath.Dir(rel))
	if err != nil {
		return "", err
	}
	path := filepath.Join(parentPath, filepath.Base(rel))
	if err := os.Mkdir(path, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	h.ownLikeRoot(path)
	return rel, nil
}

// Write grava o ficheiro na pasta sem substituir nada: "nome (1).ext" se ja existir.
func (h HostDir) Write(rel, name string, body io.Reader) (string, error) {
	dir, err := h.resolve(rel)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 0; i < 1000; i++ {
		candidate := name
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		path := filepath.Join(dir, candidate)
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = io.Copy(out, body)
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			_ = os.Remove(path)
			return "", err
		}
		h.ownLikeRoot(path)
		return path, nil
	}
	return "", fmt.Errorf("demasiados ficheiros com o nome %q", name)
}

// ownLikeRoot da ao que o backend (root) cria o dono da pasta do host, para o
// utilizador da maquina poder mexer nos ficheiros sem sudo.
func (h HostDir) ownLikeRoot(path string) {
	info, err := os.Stat(h.Root)
	if err != nil {
		return
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		_ = os.Lchown(path, int(st.Uid), int(st.Gid))
	}
}
