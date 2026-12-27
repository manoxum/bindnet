package pages

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

const Head = `<!doctype html><html lang="pt"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow"><meta name="referrer" content="no-referrer"><title>{{.Title}}</title><style>{{.CSS}}</style></head>
<body><div class="blob b1"></div><div class="blob b2"></div><main>`

const Tail = `<p class="foot">Partilhado com Bindnet</p></main>{{if .Script}}<script>{{.Script}}</script>{{end}}</body></html>`

type Data struct {
	Title, Name, Icon, Size, Kind string
	Downloads                     int
	Expires                       string
	Gone                          bool
	CSS                           template.CSS
	Script                        template.JS
}

var File = template.Must(template.New("file").Parse(Head + `
{{if .Gone}}<div class="gone"><div class="icon">🔒</div><h1>Link indisponível</h1><p class="sub">Este ficheiro já não está partilhado ou o link foi renovado.</p></div>
{{else}}<div class="icon">{{.Icon}}</div><h1>{{.Name}}</h1><p class="sub">Alguém partilhou este ficheiro consigo.</p>
<div class="chips"><span class="chip">{{.Size}}</span><span class="chip">{{.Kind}}</span>{{if .Downloads}}<span class="chip">{{.Downloads}} descarga(s)</span>{{end}}</div>
<a class="btn" id="dl" href="?download=1">⬇ Descarregar</a>{{end}}` + Tail))

// WantsHTML: um browser a abrir o link ve a pagina; curl/wget e o `?download=1`
// continuam a receber o ficheiro diretamente.
func WantsHTML(r *http.Request) bool {
	if r.URL.Query().Get("download") != "" || r.URL.Query().Get("view") != "" {
		return false
	}
	return r.URL.Query().Get("page") == "1" || strings.Contains(r.Header.Get("Accept"), "text/html")
}

// IconFor escolhe um simbolo e um rotulo pela extensao do ficheiro.
func IconFor(name string) (string, string) {
	ext := strings.ToLower(filepath.Ext(name))
	groups := []struct {
		icon, kind string
		exts       string
	}{
		{"🖼️", "Imagem", ".png .jpg .jpeg .gif .webp .svg .heic .bmp"},
		{"🎞️", "Vídeo", ".mp4 .mkv .mov .avi .webm"},
		{"🎵", "Áudio", ".mp3 .wav .flac .ogg .m4a"},
		{"📦", "Arquivo", ".zip .rar .7z .tar .gz .tgz"},
		{"📊", "Folha de cálculo", ".xls .xlsx .csv .ods"},
		{"📝", "Documento", ".doc .docx .odt .txt .md .rtf .pdf"},
		{"📱", "Aplicação", ".apk .ipa .exe .msi .dmg .deb"},
	}
	for _, g := range groups {
		for _, e := range strings.Fields(g.exts) {
			if e == ext {
				return g.icon, g.kind
			}
		}
	}
	return "📄", "Ficheiro"
}

func Render(w http.ResponseWriter, t *template.Template, status int, d Data) {
	d.CSS = CSS
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; form-action 'none'")
	w.WriteHeader(status)
	_ = t.Execute(w, d)
}
