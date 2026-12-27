package accounts

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pangolin/api"
)

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tunnels/accounts", auth.RequireSession(s.admin, s.listAccounts))
	mux.HandleFunc("POST /api/tunnels/accounts", auth.RequireSession(s.admin, s.createAccount))
	mux.HandleFunc("DELETE /api/tunnels/accounts/{accountId}", auth.RequireSession(s.admin, s.deleteAccount))
	mux.HandleFunc("GET /api/tunnels/accounts/{accountId}/config", auth.RequireSession(s.admin, s.getConfig))
	mux.HandleFunc("PUT /api/tunnels/accounts/{accountId}/config", auth.RequireSession(s.admin, s.putConfig))
	s.Register(mux, "POST /api/tunnels/test", s.test)
}
func (s *Service) listAccounts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rows, err := s.DB.QueryContext(r.Context(), `SELECT id,name,api_url,endpoint,org_id,api_key<>'' FROM pangolin_accounts ORDER BY name,id`)
	if err != nil {
		http.Error(w, "não foi possível listar as contas Pangolin", 500)
		return
	}
	defer rows.Close()
	result := []api.Config{}
	for rows.Next() {
		var c api.Config
		if err = rows.Scan(&c.ID, &c.Name, &c.APIURL, &c.Endpoint, &c.OrgID, &c.Configured); err != nil {
			http.Error(w, "não foi possível ler as contas", 500)
			return
		}
		result = append(result, c)
	}
	if rows.Err() != nil {
		http.Error(w, "não foi possível ler as contas", 500)
		return
	}
	WriteJSON(w, result)
}
func (s *Service) createAccount(w http.ResponseWriter, r *http.Request) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	var input configRequest
	if err := Decode(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	c, err := input.config(api.Config{})
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	token := make([]byte, 8)
	if _, err = rand.Read(token); err != nil {
		http.Error(w, "não foi possível gerar o identificador da conta", 500)
		return
	}
	c.ID = hex.EncodeToString(token)
	_, err = s.DB.ExecContext(r.Context(), `INSERT INTO pangolin_accounts(id,name,api_url,endpoint,org_id,api_key) VALUES($1,$2,$3,$4,$5,$6)`, c.ID, c.Name, c.APIURL, c.Endpoint, c.OrgID, c.APIKey)
	if err != nil {
		http.Error(w, "não foi possível guardar a conta Pangolin", 500)
		return
	}
	s.Record(r, "pangolin_account_created", 0)
	c.Configured = true
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	WriteJSON(w, c)
}
func (s *Service) deleteAccount(w http.ResponseWriter, r *http.Request) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	id := r.PathValue("accountId")
	result, err := s.DB.ExecContext(r.Context(), `DELETE FROM pangolin_accounts WHERE id=$1 AND NOT EXISTS(SELECT 1 FROM pangolin_account_sites WHERE account_id=$1) AND NOT EXISTS(SELECT 1 FROM pangolin_account_resources WHERE account_id=$1)`, id)
	if err != nil {
		http.Error(w, "não foi possível remover a conta", 500)
		return
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		http.Error(w, "remova os sites e recursos geridos antes de remover a conta", 409)
		return
	}
	s.Record(r, "pangolin_account_deleted", 0)
	w.WriteHeader(204)
}
