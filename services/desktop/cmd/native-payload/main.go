// Command native-payload junta os serviços do Bindnet num só ficheiro, para o instalador sem Docker.
// Corre na máquina que compila, com as imagens já construídas («make native-payload»).
package main

import (
	"archive/tar"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"

	"bindnet/desktop/internal/native"
	"github.com/klauspost/compress/zstd"
)

// newtImage é a mesma versão que o worker usa em Docker (internal/tunnel).
const newtImage = "fosrl/newt:1.19.0"

func main() {
	log.SetFlags(0)
	log.SetPrefix("[native-payload] ")
	compose := flag.String("compose", "", "saída de «docker compose config --no-interpolate --format json»")
	output := flag.String("output", "", "ficheiro a criar")
	flag.Parse()
	if err := build(*compose, *output); err != nil {
		log.Fatal(err)
	}
}

type source struct {
	Services map[string]struct {
		Image string `json:"image"`
	} `json:"services"`
}

func build(composePath, output string) error {
	data, err := os.ReadFile(composePath)
	if err != nil {
		return err
	}
	env := map[string]string{}
	for _, pair := range os.Environ() {
		key, value, _ := strings.Cut(pair, "=")
		env[key] = value
	}
	manifest := native.Manifest{Version: env["VERSION"], Images: map[string]native.Image{}}
	var images source
	if err := errors.Join(json.Unmarshal(data, &manifest.Compose), json.Unmarshal(data, &images)); err != nil {
		return err
	}
	if manifest.Version == "" {
		return errors.New("falta VERSION no ambiente")
	}
	manifest.Compose = manifest.Compose.Portable()
	roots := map[string]string{newtImage: "newt"}
	order := []string{newtImage}
	for _, name := range manifest.Names() {
		reference := native.Expand(images.Services[name].Image, env)
		if roots[reference] == "" {
			roots[reference] = name
			order = append(order, reference)
		}
		image, err := inspect(reference)
		if err != nil {
			return err
		}
		image.Root = roots[reference]
		manifest.Images[name] = image
	}
	return write(output, manifest, order, roots)
}

func inspect(reference string) (native.Image, error) {
	var image native.Image
	text, err := exec.Command("docker", "image", "inspect", "--format", "{{json .Config}}", reference).Output()
	if err != nil {
		return image, fmt.Errorf("imagem %s em falta: %w", reference, err)
	}
	return image, json.Unmarshal(text, &image)
}

func write(output string, manifest native.Manifest, order []string, roots map[string]string) error {
	file, err := os.Create(output + ".new")
	if err != nil {
		return err
	}
	defer os.Remove(output + ".new")
	defer file.Close()
	compressed, err := zstd.NewWriter(file, zstd.WithWindowSize(native.Window), zstd.WithEncoderLevel(zstd.SpeedBetterCompression))
	if err != nil {
		return err
	}
	archive := tar.NewWriter(compressed)
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	if err := archive.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(data))}); err != nil {
		return err
	}
	if _, err := archive.Write(data); err != nil {
		return err
	}
	for _, reference := range order {
		log.Printf("a juntar %s", roots[reference])
		if err := export(archive, reference, roots[reference]); err != nil {
			return fmt.Errorf("%s: %w", reference, err)
		}
	}
	if err := errors.Join(archive.Close(), compressed.Close(), file.Close()); err != nil {
		return err
	}
	return os.Rename(output+".new", output)
}

// export copia o sistema de ficheiros da imagem; o contentor criado nunca chega a arrancar.
func export(archive *tar.Writer, reference, root string) error {
	id, err := exec.Command("docker", "create", "--network", "none", reference).Output()
	if err != nil {
		return err
	}
	container := strings.TrimSpace(string(id))
	defer func() { _ = exec.Command("docker", "rm", "--volumes", container).Run() }()
	command := exec.Command("docker", "export", container)
	stream, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}
	return errors.Join(copyRoot(archive, tar.NewReader(stream), root+"/"), command.Wait())
}

// unused são partes grandes das imagens sem uso nativo: o cliente Docker do worker e o compilador
// JIT do PostgreSQL, que é opcional (sem llvmjit.so o servidor não o tenta usar).
var unused = []string{"worker/usr/bin/docker", "worker/usr/libexec/docker/", "postgres/usr/lib/libLLVM",
	"postgres/usr/local/lib/postgresql/llvmjit", "postgres/usr/local/lib/postgresql/bitcode/"}

func skipped(name string) bool {
	return slices.ContainsFunc(unused, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

func copyRoot(archive *tar.Writer, reader *tar.Reader, root string) error {
	if err := archive.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: root, Mode: 0o755}); err != nil {
		return err
	}
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(header.Name, "./")
		if top, rest, _ := strings.Cut(name, "/"); name == "" || name == ".dockerenv" || rest != "" && (top == "dev" || top == "proc" || top == "sys") {
			continue // o systemd monta-os
		}
		header.Name = root + name
		if skipped(header.Name) {
			continue
		}
		if header.Typeflag == tar.TypeLink {
			header.Linkname = root + strings.TrimPrefix(header.Linkname, "/")
		}
		if err := archive.WriteHeader(header); err != nil {
			return err
		}
		if _, err := io.Copy(archive, reader); err != nil {
			return err
		}
	}
}
