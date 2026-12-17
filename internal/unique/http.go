package unique

import (
	"fmt"
	"html"
	"net/http"
)

func NewUniqueHttp() *http.Server {
	mux := http.NewServeMux()

	mux.Handle("/", http.NotFoundHandler())
	mux.HandleFunc("/api/hello", func (w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
	})

	return &http.Server{
		Addr:              ":8080",
		Handler:           mux,
	}
}
