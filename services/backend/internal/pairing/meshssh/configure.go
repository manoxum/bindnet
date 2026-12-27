package meshssh

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"bindnet/backend/internal/pairing/meshssh/gateway"
	"bindnet/backend/internal/pairing/meshssh/records"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/respond"
	"bindnet/backend/internal/pairing/store"
)

// configure grava o que este no oferece por SSH e a porta local.
func (s *SSH) configure(record func(r *http.Request, event, id string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Offer       bool   `json:"offer"`
			Trusted     bool   `json:"trusted"`
			Target      string `json:"target"`
			HostUser    string `json:"hostUser"`
			StartDir    string `json:"startDir"`
			Username    string `json:"username"`
			ForwardPort int    `json:"forwardPort"`
			NewPassword bool   `json:"newPassword"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		p, err := store.Get(ctx, s.DB, r.PathValue("id"))
		if err != nil || p.State != model.StateActive {
			http.Error(w, "emparelhamento ativo desconhecido", http.StatusNotFound)
			return
		}
		item, err := records.GetPeer(ctx, s.DB, p.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		item.Offer, item.Trusted = input.Offer, input.Trusted && input.Offer
		item.HostUser, item.StartDir = strings.TrimSpace(input.HostUser), strings.TrimSpace(input.StartDir)
		if target := strings.TrimSpace(input.Target); target != "" {
			item.Target = target
		}
		if item.Username = strings.TrimSpace(input.Username); item.Username == "" {
			item.Username = defaultSSHUser(p.PeerName)
		}
		if input.ForwardPort < 0 || input.ForwardPort > 65535 || (input.ForwardPort > 0 && input.ForwardPort < 1024) {
			http.Error(w, "porta local inválida (1024 a 65535, ou 0 para fechar)", http.StatusBadRequest)
			return
		}
		item.ForwardPort = input.ForwardPort
		if err := gateway.ValidateAccount(item); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if item.Offer {
			if known, exists := gateway.HostUserExists(item.HostUser); known && !exists {
				http.Error(w, "o utilizador "+item.HostUser+" não existe no host (ou não tem sessão de login)", http.StatusBadRequest)
				return
			}
		}
		password := ""
		if item.Offer && (input.NewPassword || item.PasswordHash == "") {
			if password, err = gateway.NewPassword(); err == nil {
				item.PasswordHash, err = gateway.HashPassword(password)
			}
			if err != nil {
				http.Error(w, "não foi possível gerar a senha", http.StatusInternalServerError)
				return
			}
		}
		if !item.Offer {
			item.PasswordHash = "" // desligar apaga a credencial
		}
		item.HasPassword = item.PasswordHash != ""
		if item.ForwardPort > 0 {
			if err := s.openForward(p.ID, item.ForwardPort); err != nil {
				http.Error(w, "não foi possível abrir a porta local "+strconv.Itoa(item.ForwardPort)+": "+err.Error(), http.StatusConflict)
				return
			}
		} else {
			s.closeForward(p.ID)
		}
		if err := records.SavePeer(ctx, s.DB, item); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		item.Listening = s.forwardListening(p.ID)
		record(r, "mesh_ssh_updated", p.ID)
		// A senha so sai aqui, uma vez: o Bindnet guarda apenas o hash.
		respond.JSON(w, http.StatusOK, map[string]any{"peer": sshView{SSHPeer: item, PeerName: p.PeerName}, "password": password})
	}
}
