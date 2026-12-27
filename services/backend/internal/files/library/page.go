package library

import (
	"net/http"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/pages"
	"bindnet/backend/internal/files/storage"
)

// serveFilePage mostra a pagina de descarga de um ficheiro (ou «indisponivel»).
func serveFilePage(w http.ResponseWriter, f *storage.File) {
	if f == nil {
		pages.Render(w, pages.File, http.StatusNotFound, pages.Data{Title: "Link indisponível", Gone: true})
		return
	}
	icon, kind := pages.IconFor(f.Name)
	pages.Render(w, pages.File, http.StatusOK, pages.Data{Title: f.Name, Name: f.Name, Icon: icon, Kind: kind, Size: naming.HumanSize(f.SizeBytes), Downloads: f.Downloads})
}
