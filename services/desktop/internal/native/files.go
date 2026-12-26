//go:build linux

package native

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
)

const linkPath = "/usr/local/bin/bindnet-native"

// Window é a memória da compressão: grande para reconhecer o que as imagens têm em comum.
const Window = 128 << 20

// extract abre o pacote (manifest.json e uma pasta por imagem). O tar do sistema trata de donos, ligações e capacidades.
func extract(ctx context.Context, payload io.Reader, target string) (Manifest, error) {
	var manifest Manifest
	reader, err := zstd.NewReader(payload, zstd.WithDecoderMaxWindow(Window))
	if err != nil {
		return manifest, err
	}
	defer reader.Close()
	command := exec.CommandContext(ctx, "tar", "--extract", "--file=-", "--numeric-owner", "--same-permissions", "--same-owner",
		"--xattrs", "--xattrs-include=*", "--directory="+target)
	command.Stdin = reader
	if text, err := command.CombinedOutput(); err != nil {
		return manifest, fmt.Errorf("%w: %s", err, text)
	}
	data, err := os.ReadFile(target + "/manifest.json")
	if err == nil {
		err = json.Unmarshal(data, &manifest)
	}
	return manifest, err
}

// prepareVolumes cria as pastas dos dados. Como no Docker, um volume novo começa com o que a imagem tem nesse caminho.
func prepareVolumes(manifest Manifest, env map[string]string) error {
	for _, name := range manifest.Names() {
		for _, volume := range manifest.Compose.Services[name].Volumes {
			source := Expand(volume.Source, env)
			if filepath.IsAbs(source) {
				if err := prepareShared(source, env["HOME"]); err != nil {
					return err
				}
				continue
			}
			target := volumeDir(source)
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			existing, err := os.ReadDir(target)
			if err != nil {
				return err
			}
			initial := rootOf(manifest.Images[name].Root) + volume.Target
			if info, err := os.Stat(initial); err != nil || !info.IsDir() || len(existing) > 0 {
				continue
			}
			if text, err := exec.Command("cp", "-a", initial+"/.", target).CombinedOutput(); err != nil {
				return fmt.Errorf("preparar %s: %w: %s", source, err, text)
			}
		}
	}
	return nil
}

// prepareShared cria uma pasta do computador que falte, com o dono da pasta pessoal se for lá dentro.
func prepareShared(path, home string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	if filepath.Dir(path) == home {
		return ownLike(path, home)
	}
	return nil
}

func installProgram() error {
	self, err := os.Executable()
	if err != nil || self == Program {
		return err
	}
	source, err := os.Open(self)
	if err != nil {
		return err
	}
	defer source.Close()
	if err := os.MkdirAll(filepath.Dir(Program), 0o755); err != nil {
		return err
	}
	target, err := os.OpenFile(Program+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	if err := errors.Join(err, target.Close()); err != nil {
		return err
	}
	_ = os.Remove(linkPath)
	return errors.Join(os.Rename(Program+".new", Program), os.Symlink(Program, linkPath))
}

func writeFile(path, content string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".new"
	if err := os.WriteFile(temporary, []byte(content), mode); err != nil {
		return err
	}
	return errors.Join(os.Chmod(temporary, mode), os.Rename(temporary, path))
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", " ")
	if err != nil {
		return err
	}
	return writeFile(path, string(data), 0o600)
}
