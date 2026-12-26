package transfers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Nomes que o Windows reserva para dispositivos.
const reserved = " con prn aux nul com1 com2 com3 com4 com5 com6 com7 com8 com9 lpt1 lpt2 lpt3 lpt4 lpt5 lpt6 lpt7 lpt8 lpt9 "

// SafeName fica só com o nome, que vem de fora: sem pastas, sem ficheiros ocultos e válido em qualquer sistema.
func SafeName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	name = name[strings.LastIndex(name, "/")+1:]
	name = strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		if strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(strings.TrimLeft(name, ". "), ". ")
	extension := filepath.Ext(name)
	if len(extension) > 20 {
		extension = ""
	}
	stem := strings.TrimSuffix(name, extension)
	// Os sistemas aceitam 255 bytes; sobra espaço para «(n)» e «.part».
	for len(stem) > 180 {
		_, size := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-size]
	}
	if stem == "" {
		stem = "ficheiro"
	}
	if strings.Contains(reserved, " "+strings.ToLower(stem)+" ") {
		stem = "_" + stem
	}
	return stem + extension
}

// reserve cria um ficheiro novo na pasta, sem nunca substituir outro.
func reserve(folder, name string) (*os.File, string, error) {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, "", err
	}
	name = SafeName(name)
	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(name, extension)
	for number := 0; ; number++ {
		path := filepath.Join(folder, name)
		if number > 0 {
			path = filepath.Join(folder, fmt.Sprintf("%s (%d)%s", stem, number, extension))
		}
		if _, err := os.Lstat(path); err == nil {
			continue
		}
		file, err := os.OpenFile(path+".part", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			continue
		}
		return file, path, err
	}
}
