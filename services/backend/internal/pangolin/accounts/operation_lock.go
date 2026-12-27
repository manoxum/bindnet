package accounts

import (
	"net/http"

	"bindnet/backend/internal/pangolin/api"
)

// Consultas e progresso não aguardam downloads; mutações concorrentes falham cedo.
func (s *Service) withOperationLock(fn endpoint) endpoint {
	return func(w http.ResponseWriter, r *http.Request, c *api.Client) error {
		if r.Method == http.MethodGet {
			return fn(w, r, c)
		}
		if !s.Mutex.TryLock() {
			http.Error(w, "outra operação Pangolin está em andamento; aguarde o estado atual antes de repetir", http.StatusConflict)
			return nil
		}
		defer s.Mutex.Unlock()
		return fn(w, r, c)
	}
}
