// Package archive lê os perfis OpenVPN do ZIP que o Jantit entrega.
package archive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Profile struct{ Name, Raw string }

// O ZIP é lido em memória: nenhum caminho do fornecedor é extraído no disco.
func Read(data []byte) ([]Profile, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(archive.File) > 64 {
		return nil, fmt.Errorf("arquivo ZIP do Jantit inválido")
	}
	profiles := []Profile{}
	var total uint64
	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}
		total += file.UncompressedSize64
		if file.UncompressedSize64 > 128<<10 || total > 2<<20 {
			return nil, fmt.Errorf("arquivo ZIP do Jantit excede o limite")
		}
		if !strings.HasSuffix(strings.ToLower(file.Name), ".ovpn") {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("perfil do ZIP indisponível")
		}
		raw, readErr := io.ReadAll(io.LimitReader(reader, (128<<10)+1))
		reader.Close()
		if readErr != nil || len(raw) > 128<<10 {
			return nil, fmt.Errorf("perfil do ZIP inválido")
		}
		// O fornecedor inclui DNS + IP como remotes alternativos. O importador do
		// Bindnet fixa e valida o primeiro IPv4 público; os alternativos são removidos.
		lines := strings.Split(string(raw), "\n")
		kept, remote, block := []string{}, false, false
		for _, line := range lines {
			value := strings.TrimSpace(line)
			if strings.HasPrefix(value, "<") {
				block = !strings.HasPrefix(value, "</")
			}
			fields := strings.Fields(value)
			if !block && len(fields) > 0 && fields[0] == "remote" {
				if remote {
					continue
				}
				remote = true
			}
			kept = append(kept, line)
		}
		if !remote {
			return nil, fmt.Errorf("perfil do Jantit sem servidor remoto")
		}
		name := file.Name[strings.LastIndex(file.Name, "/")+1:]
		profiles = append(profiles, Profile{Name: name, Raw: strings.Join(kept, "\n")})
	}
	if len(profiles) == 0 {
		return nil, fmt.Errorf("ZIP sem perfis OpenVPN")
	}
	sort.Slice(profiles, func(i, j int) bool {
		left, right := strings.Contains(profiles[i].Name, "-udp-"), strings.Contains(profiles[j].Name, "-udp-")
		if left != right {
			return left
		}
		return profiles[i].Name < profiles[j].Name
	})
	return profiles, nil
}
