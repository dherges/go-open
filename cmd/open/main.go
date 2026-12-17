package main

import (
	"log"
	"go-open/internal/unique"
)

func main() {
	srv := unique.NewUniqueHttp()
	log.Printf("Starting Server on %s...", ":8080")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

}
