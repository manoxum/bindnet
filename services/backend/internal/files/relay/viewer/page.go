package viewer

import (
	"encoding/json"
	"html/template"
	"net/http"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/pages"
	"bindnet/backend/internal/files/relay/hub"
)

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

// ServePage mostra a pagina de descarga e pre-visualizacao de uma partilha (ou «indisponivel»).
func ServePage(w http.ResponseWriter, s *hub.Share) {
	if s == nil {
		pages.Render(w, pages.File, http.StatusNotFound, pages.Data{Title: "Link indisponível", Gone: true})
		return
	}
	d := viewerData{Name: s.Name, Folder: s.Kind == "folder", Items: s.Items, Size: naming.HumanSize(s.SizeBytes), Downloads: s.Downloads, Online: s.Online}
	for i, e := range s.Entries {
		d.Files = append(d.Files, viewerFile{I: i, Path: e.Path, Size: naming.HumanSize(e.Size), Bytes: e.Size, Kind: PreviewKind(e.Path)})
	}
	raw, _ := json.Marshal(d) // escapa < > & : seguro dentro de <script>
	page := viewerPageData{Title: s.Name, Name: s.Name, Icon: "📁", Action: "⬇ Descarregar tudo (.zip)", CSS: viewerCSS, Data: template.JS(raw), Script: viewerScript}
	page.Chips = []string{naming.HumanSize(s.SizeBytes)}
	if d.Folder {
		page.Chips = append([]string{plural(s.Items, "ficheiro")}, page.Chips...)
	} else {
		icon, kind := pages.IconFor(s.Name)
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
