package boxes

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/files/naming"
	"bindnet/backend/internal/files/reply"
)

// RegisterRoutes: caixas de rececao (painel) e a pasta do host para onde
// copiam os ficheiros recebidos.
func RegisterRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service) {
	mux.HandleFunc("GET /api/files/boxes", session(func(w http.ResponseWriter, r *http.Request) {
		boxes, err := listBoxes(r.Context(), svc.DB)
		for i := range boxes {
			boxes[i].PublicURL = svc.PublicURL(r.Context(), "box/"+boxes[i].ID, boxes[i].PublicLink)
		}
		reply.JSON(w, boxes, err)
	}))
	mux.HandleFunc("POST /api/files/boxes", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name  string `json:"name"`
			Hours int    `json:"hours"`
			// PublicLink: tambem disponivel pelo link do gateway (Pangolin) da malha.
			PublicLink bool `json:"publicLink"`
			// HostFolder: pasta do host de destino ("" = so no painel).
			HostFolder string `json:"hostFolder"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil || req.Hours < 1 || req.Hours > 168 {
			http.Error(w, "nome e validade (1 a 168 horas) obrigatorios", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" || len(name) > 80 {
			name = "Caixa de rececao"
		}
		folder, err := svc.validHostFolder(req.HostFolder)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		box := DropBox{ID: naming.NewToken(), Name: name, ExpiresAt: time.Now().Add(time.Duration(req.Hours) * time.Hour), PublicLink: req.PublicLink, HostFolder: folder}
		_, err = svc.DB.ExecContext(r.Context(), `INSERT INTO file_drop_boxes (id, name, expires_at, public_link, host_folder) VALUES ($1, $2, $3, $4, $5)`,
			box.ID, box.Name, box.ExpiresAt, box.PublicLink, box.HostFolder)
		box.PublicURL = svc.PublicURL(r.Context(), "box/"+box.ID, box.PublicLink)
		reply.JSON(w, box, err)
	}))
	mux.HandleFunc("DELETE /api/files/boxes/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		// Fechar a caixa nao apaga o que ja chegou: os ficheiros ficam na lista.
		_, err := svc.DB.ExecContext(r.Context(), `DELETE FROM file_drop_boxes WHERE id = $1`, r.PathValue("id"))
		reply.JSON(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	registerFolderRoutes(mux, session, svc)
	registerBoxLinks(mux, svc)
}

// registerFolderRoutes: subpastas da pasta do host, para escolher o destino.
func registerFolderRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service) {
	mux.HandleFunc("GET /api/files/host-folders", session(func(w http.ResponseWriter, r *http.Request) {
		result := map[string]any{"available": svc.host.Available(), "root": svc.host.Label, "folders": []string{}}
		if svc.host.Available() {
			folders, err := svc.host.Folders()
			if err != nil {
				reply.JSON(w, nil, err)
				return
			}
			result["folders"] = folders
		}
		reply.JSON(w, result, nil)
	}))
	mux.HandleFunc("POST /api/files/host-folders", session(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			http.Error(w, "caminho obrigatorio", http.StatusBadRequest)
			return
		}
		if !svc.host.Available() {
			http.Error(w, "pasta do host nao montada (BINDNET_HOST_FILES_DIR)", http.StatusConflict)
			return
		}
		path, err := svc.host.Create(req.Path)
		reply.JSONStatus(w, map[string]string{"path": path}, err, http.StatusBadRequest)
	}))
}
