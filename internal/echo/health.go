package echo

import (
	"encoding/json"
	"net/http"
)

func NewHttpOps() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func (w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[any]any{ "status": "UP" })
	})

	return mux
}