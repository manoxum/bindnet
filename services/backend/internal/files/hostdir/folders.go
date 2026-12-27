package hostdir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxFolderDepth = 4
	maxFolders     = 500
)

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
	rel, err := CleanFolder(rel)
	if err != nil || rel == "" {
		return "", errFolder
	}
	root, err := h.Resolve("")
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
	parentPath, err := h.Resolve(filepath.Dir(rel))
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
