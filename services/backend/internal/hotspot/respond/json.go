// Package respond escreve as respostas HTTP das rotas do hotspot.
package respond

import (
	"encoding/json"
	"net/http"
)

// JSON e um atalho para respostas JSON (Content-Type + encode).
func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
