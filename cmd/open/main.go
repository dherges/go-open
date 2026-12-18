package main

import (
	//"context"
	//"fmt"
	//"errors"
	"log/slog"
	"net/http"
	"os"
	//"os/signal"
	//"sync"
	//"time"
	"go-open/internal/echo"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := echo.NewHttpHandler(log)
	srv := &http.Server {
		Addr: 		":8080",
		Handler: 	handler,
	}
	err := srv.ListenAndServe()
	if err != nil {
		log.Error("Server failed to start!")
	}
}


/*
// main() + run() follows the pattern from Mat Ryer, Grafana Labs: https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/
func main() {
	ctx := context.Background()
	if err := run(ctx, os.Getenv, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, out *os.File) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	log := slog.New(slog.NewJSONHandler(out, nil))
	// XX: when multiple feature modules come in, split the http.Handler and http.ServeMux
	handler := echo.NewHttpHandler(log)
	srv := &http.Server{
		Addr:		":8080",
		Handler:	handler,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("Server failed to start", "err", err)
		}
		log.Info("Server shutting down...")
	}()
	log.Info("Server starting...")

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	wg.Wait()
	return nil
}
*/
