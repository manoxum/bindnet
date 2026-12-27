package localservices

import (
	"os"
	"path/filepath"
)

// upgradeLegacy reescreve um site que ainda tem exatamente o conteudo
// gerado por uma versao antiga; um site editado a mao e preservado.
func upgradeLegacy(root string, s site) (bool, error) {
	path := filepath.Join(root, "sites-available", s.name)
	current, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, old := range legacySites {
		if old.name == s.name && string(current) == configuration(old) {
			if err := os.WriteFile(path, []byte(configuration(s)), 0644); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

func install(root string, s site) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	path := filepath.Join(root, "sites-available", s.name)
	// Um arquivo existente nunca é substituído, mesmo se foi desativado pela UI.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(configuration(s))
	closeErr := file.Close()
	if writeErr != nil {
		os.Remove(path)
		return writeErr
	}
	if closeErr != nil {
		os.Remove(path)
		return closeErr
	}
	// Link relativo funciona tanto no backend quanto no container Nginx.
	return os.Symlink("../sites-available/"+s.name, filepath.Join(root, "sites-enabled", s.name))
}
