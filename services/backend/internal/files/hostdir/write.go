package hostdir

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Write grava o ficheiro na pasta sem substituir nada: "nome (1).ext" se ja existir.
func (h HostDir) Write(rel, name string, body io.Reader) (string, error) {
	dir, err := h.Resolve(rel)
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
