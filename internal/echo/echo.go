package echo

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func NewHttpHandler(log *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/echo", func (w http.ResponseWriter, r *http.Request) {
		log.Info("Echoing...")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "created"})
	})

	return mux
}
