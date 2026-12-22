// Package nginxconf le a configuracao do nginx-ui montada no backend.
//
// O nginx-ui ativa sites com symlinks ABSOLUTOS em sites-enabled
// (-> /etc/nginx/sites-available/x). No container do nginx isso resolve,
// mas no backend a mesma arvore esta montada noutro caminho (/nginx-config),
// entao o link aponta para um arquivo que nao existe aqui. ReadSite traduz
// esse alvo para dentro da raiz montada.
package nginxconf

import (
	"os"
	"path/filepath"
	"strings"
)

// ContainerRoot e onde o nginx ve a propria configuracao.
const ContainerRoot = "/etc/nginx/"

// ReadSite le um arquivo de site; se for um symlink absoluto para
// /etc/nginx/..., le o alvo equivalente dentro de root. Um link partido
// devolve um erro os.IsNotExist, que quem chama pode ignorar.
func ReadSite(root, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil || !os.IsNotExist(err) {
		return data, err
	}
	target, linkErr := os.Readlink(path)
	if linkErr != nil || !strings.HasPrefix(target, ContainerRoot) {
		return nil, err
	}
	return os.ReadFile(filepath.Join(root, strings.TrimPrefix(target, ContainerRoot)))
}
