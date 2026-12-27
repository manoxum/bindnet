package viewer

import (
	"mime"
	"path/filepath"
	"strings"
)

// Pre-visualizacao direta na pagina do link: imagem, video, audio, PDF e texto.
// O conteudo continua a vir em fluxo da aba dona, com `?view=1` (sem entrar no
// historico) e com o tipo decidido aqui pela extensao, nunca pelo ficheiro.

var previewExts = map[string]string{
	"image": ".png .jpg .jpeg .gif .webp .avif .bmp .ico .svg",
	"video": ".mp4 .webm .mov .m4v .ogv",
	"audio": ".mp3 .wav .ogg .m4a .flac .aac .opus",
	"pdf":   ".pdf",
	"text": ".txt .md .json .csv .tsv .sql .log .xml .yaml .yml .toml .ini .conf .sh .py .js .ts .tsx .jsx " +
		".go .rs .java .c .h .cpp .css .html .htm .srt .diff .patch",
}

// viewTypes: tipos que o Go nem sempre conhece (depende do mime do sistema).
var viewTypes = map[string]string{
	".m4a": "audio/mp4", ".opus": "audio/ogg", ".flac": "audio/flac", ".aac": "audio/aac",
	".avif": "image/avif", ".webp": "image/webp", ".mov": "video/quicktime", ".m4v": "video/mp4", ".ogv": "video/ogg",
}

// PreviewKind devolve image|video|audio|pdf|text, ou "" se nao houver pre-visualizacao.
func PreviewKind(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	for kind, exts := range previewExts {
		for _, e := range strings.Fields(exts) {
			if e == ext {
				return kind
			}
		}
	}
	return ""
}

func ViewContentType(name, kind string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch kind {
	case "text":
		return "text/plain; charset=utf-8"
	case "pdf":
		return "application/pdf"
	}
	if t, ok := viewTypes[ext]; ok {
		return t
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}
