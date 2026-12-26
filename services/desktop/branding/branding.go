// Package branding tem os ícones do programa, gerados dos SVG desta pasta.
package branding

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"runtime"
)

var (
	//go:embed bindnet-tray.png
	idle []byte
	//go:embed bindnet-tray-attention.png
	attention []byte
	//go:embed bindnet.png
	App []byte
)

// Tray devolve o ícone da bandeja no formato do sistema.
func Tray(waiting bool) []byte {
	icon := idle
	if waiting {
		icon = attention
	}
	if runtime.GOOS == "windows" {
		return ico(icon)
	}
	return icon
}

// ico embrulha um PNG de 64 px: o Windows só aceita .ico na bandeja.
func ico(png []byte) []byte {
	var out bytes.Buffer
	for _, field := range []any{uint16(0), uint16(1), uint16(1), byte(64), byte(64), byte(0), byte(0), uint16(1), uint16(32), uint32(len(png)), uint32(22)} {
		_ = binary.Write(&out, binary.LittleEndian, field)
	}
	out.Write(png)
	return out.Bytes()
}
