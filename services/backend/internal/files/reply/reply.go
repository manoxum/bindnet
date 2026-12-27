package reply

import (
	"encoding/json"
	"io"
	"net/http"
)

func Decode(r io.Reader, out any) error { return json.NewDecoder(r).Decode(out) }

func JSON(w http.ResponseWriter, value any, err error) {
	JSONStatus(w, value, err, http.StatusInternalServerError)
}

func JSONStatus(w http.ResponseWriter, value any, err error, status int) {
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
