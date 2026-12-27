package integrationsites

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bindnet/backend/internal/integrationsites/publishing"
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, publishing.ErrNotOwner):
		return http.StatusForbidden
	case errors.Is(err, publishing.ErrConflict):
		return http.StatusConflict
	case strings.HasPrefix(err.Error(), "o nginx recusou") || strings.HasPrefix(err.Error(), "falha ao emitir"):
		return http.StatusBadGateway
	}
	return http.StatusBadRequest
}

func respond(w http.ResponseWriter, value any, err error, status int) {
	w.Header().Set("Cache-Control", "no-store")
	var conflict *publishing.ConflictError
	if errors.As(err, &conflict) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "conflicts": conflict.Domains})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
