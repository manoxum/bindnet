//go:build linux

package native

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (g Generator) command(name string, service Service, image Image) (string, error) {
	words := append([]string{}, service.Entrypoint...)
	if len(words) == 0 {
		words = append(words, image.Entrypoint...)
	}
	if len(service.Command) > 0 {
		words = append(words, service.Command...)
	} else if len(service.Entrypoint) == 0 {
		words = append(words, image.Cmd...)
	}
	if len(words) == 0 {
		return "", fmt.Errorf("o serviço %s não tem comando", name)
	}
	for i := range words {
		words[i] = Expand(words[i], g.Env)
	}
	root := g.Root(image.Root)
	program, err := lookup(root, words[0], image.Env)
	if err != nil {
		return "", fmt.Errorf("serviço %s: %w", name, err)
	}
	words[0] = program
	// As imagens nginx registam em /dev/stdout, que no systemd é um socket e não se pode abrir por
	// caminho. Com um FIFO pelo meio pode, e o nginx continua a ser o processo principal.
	if _, err := os.Lstat(root + "/var/log/nginx"); err == nil {
		words = append([]string{"/bin/sh", "-c", `rm -f /tmp/log; mkfifo /tmp/log; cat /tmp/log & exec "$@" >/tmp/log 2>&1`, "sh"}, words...)
	}
	return quoteAll(words...), nil
}

// lookup procura o programa no PATH da imagem.
func lookup(root, program string, env []string) (string, error) {
	if filepath.IsAbs(program) {
		return program, nil
	}
	path := "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	for _, pair := range env {
		if value, found := strings.CutPrefix(pair, "PATH="); found {
			path = value
		}
	}
	for _, dir := range strings.Split(path, ":") {
		if _, err := os.Lstat(filepath.Join(root, dir, program)); err == nil {
			return filepath.Join(dir, program), nil
		}
	}
	return "", fmt.Errorf("%s não existe na imagem", program)
}

// quoteAll escreve uma linha de comando como o systemd a lê.
func quoteAll(words ...string) string {
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", "$$", "%", "%%", "\n", `\n`).Replace(word) + `"`
	}
	return strings.Join(quoted, " ")
}

func escape(path string) string {
	return strings.NewReplacer("%", "%%", " ", `\x20`, ":", `\:`).Replace(path)
}
