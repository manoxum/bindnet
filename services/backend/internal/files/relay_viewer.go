package files

import (
	"encoding/json"
	"html/template"
	"mime"
	"net/http"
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

// previewKind devolve image|video|audio|pdf|text, ou "" se nao houver pre-visualizacao.
func previewKind(name string) string {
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

func viewContentType(name, kind string) string {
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

type viewerFile struct {
	I    int    `json:"i"`
	Path string `json:"p"`
	Size string `json:"s"`
	// Bytes: tamanho exato, para a pre-visualizacao de texto saber se cortou.
	Bytes int64  `json:"n"`
	Kind  string `json:"t"`
}

type viewerData struct {
	Name      string       `json:"name"`
	Folder    bool         `json:"folder"`
	Items     int          `json:"items"`
	Size      string       `json:"size"`
	Downloads int          `json:"downloads"`
	Online    bool         `json:"online"`
	Files     []viewerFile `json:"files"`
}

var viewerPage = template.Must(template.New("viewer").Parse(`<!doctype html><html lang="pt"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow"><meta name="referrer" content="no-referrer"><title>{{.Title}}</title><style>{{.CSS}}</style></head>
<body class="vw"><div class="blob b1"></div><div class="blob b2"></div>
<main class="wide"><header class="vh"><div class="vicon">{{.Icon}}</div><div class="vt"><h1>{{.Name}}</h1><div class="chips">{{range .Chips}}<span class="chip">{{.}}</span>{{end}}</div></div>
<a class="btn sm" href="?download=1">{{.Action}}</a></header>
<div class="banner" id="banner" hidden>📡 O dispositivo que partilha está offline. Os ficheiros voltam a abrir quando ele voltar.</div>
<div class="tb" id="tb"><input id="q" type="search" placeholder="Procurar ficheiros…" aria-label="Procurar ficheiros">
<div class="seg" id="modes" role="group" aria-label="Modo de exploração"><button type="button" data-m="tree" title="Árvore">🌲 Árvore</button><button type="button" data-m="list" title="Lista">☰ Lista</button><button type="button" data-m="grid" title="Grelha com miniaturas">▦ Grelha</button></div>
<select id="sort" aria-label="Ordenar"><option value="name">Nome</option><option value="size">Tamanho</option><option value="type">Tipo</option></select></div>
<div class="view" id="view"></div>
<p class="foot">Partilhado com Bindnet</p></main>
<div class="lb" id="lb" hidden role="dialog" aria-modal="true"></div>
<script>window.__D={{.Data}};{{.Script}}</script></body></html>`))

type viewerPageData struct {
	Title, Name, Icon, Action string
	CSS                       template.CSS
	Chips                     []string
	Data                      template.JS
	Script                    template.JS
}

// serveRelayPage mostra a pagina de descarga e pre-visualizacao de uma partilha (ou «indisponivel»).
func serveRelayPage(w http.ResponseWriter, s *RelayShare) {
	if s == nil {
		renderPage(w, filePage, http.StatusNotFound, pageData{Title: "Link indisponível", Gone: true})
		return
	}
	d := viewerData{Name: s.Name, Folder: s.Kind == "folder", Items: s.Items, Size: humanSize(s.SizeBytes), Downloads: s.Downloads, Online: s.Online}
	for i, e := range s.Entries {
		d.Files = append(d.Files, viewerFile{I: i, Path: e.Path, Size: humanSize(e.Size), Bytes: e.Size, Kind: previewKind(e.Path)})
	}
	raw, _ := json.Marshal(d) // escapa < > & : seguro dentro de <script>
	page := viewerPageData{Title: s.Name, Name: s.Name, Icon: "📁", Action: "⬇ Descarregar tudo (.zip)", CSS: viewerCSS, Data: template.JS(raw), Script: viewerScript}
	page.Chips = []string{humanSize(s.SizeBytes)}
	if d.Folder {
		page.Chips = append([]string{plural(s.Items, "ficheiro")}, page.Chips...)
	} else {
		icon, kind := iconFor(s.Name)
		page.Icon, page.Action = icon, "⬇ Descarregar"
		page.Chips = append([]string{kind}, page.Chips...)
	}
	if s.Downloads > 0 {
		page.Chips = append(page.Chips, plural(s.Downloads, "descarga"))
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; media-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'")
	_ = viewerPage.Execute(w, page)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return itoa(n) + " " + word + "s"
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
