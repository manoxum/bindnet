// Package respond escreve as respostas do broker.
package respond

import (
	"encoding/json"
	"net/http"
)

// JSON responde com data codificado.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
