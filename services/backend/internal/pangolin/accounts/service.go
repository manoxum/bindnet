package accounts

import (
	"context"
	"database/sql"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/workerapi"
)

type eventRecorder interface {
	Record(context.Context, string, string, map[string]any)
}

// Service guarda o que todos os subdominios partilham: contas, worker,
// auditoria e o bloqueio das mutacoes.
type Service struct {
	DB     *sql.DB
	Worker *workerapi.Client
	admin  *auth.Administrator
	Audit  eventRecorder
	Mutex  sync.Mutex
}

func New(db *sql.DB, worker *workerapi.Client, admin *auth.Administrator, audit eventRecorder) *Service {
	return &Service{DB: db, Worker: worker, admin: admin, Audit: audit}
}

type endpoint func(http.ResponseWriter, *http.Request, *api.Client) error

func (s *Service) Register(mux *http.ServeMux, path string, fn endpoint) {
	path = strings.Replace(path, "/api/tunnels/", "/api/tunnels/accounts/{accountId}/", 1)
	mux.HandleFunc(path, auth.RequireSession(s.admin, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !accountPattern.MatchString(r.PathValue("accountId")) {
			http.Error(w, "conta inválida", 400)
			return
		}
		c, err := LoadConfig(r.Context(), s.DB, r.PathValue("accountId"))
		if err != nil {
			http.Error(w, "não foi possível ler a configuração Pangolin", 500)
			return
		}
		if err = c.Validate(); err != nil {
			http.Error(w, "configure a integração Pangolin antes de continuar", 409)
			return
		}
		if err = s.withOperationLock(fn)(w, r, api.New(c)); err != nil {
			http.Error(w, err.Error(), 502)
		}
	}))
}
func (s *Service) Record(r *http.Request, event string, id int) {
	user, _ := auth.SessionUser(r, s.admin)
	s.Audit.Record(r.Context(), event, user, map[string]any{"section": "pangolin", "accountId": r.PathValue("accountId"), "id": id})
}

var accountPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func ConnectorPath(account string, id int) string {
	return "/tunnels/" + account + "/" + strconv.Itoa(id)
}
