package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"go-open/internal/echo"
)

// main() + run() follows the pattern from Mat Ryer, Grafana Labs
// -- link: https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/
func main() {
	ctx := context.Background()
	if err := run(ctx, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Operations HTTP interface
	opsHandler := echo.NewHttpOps()
	opsServer := &http.Server {
		Addr:		":9000",
		Handler:	opsHandler,
	}

	// API HTTP interface
	apiHandler := echo.NewHttpHandler(log)
	apiServer := &http.Server {
		Addr: 		":8080",
		Handler: 	apiHandler,
	}


	errCh := make(chan error, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Info("Operations Server starting...")
		if err := opsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("Operations Server failed to start!")
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Info("API Server starting...")
		if err := apiServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("API Server failed to start!")
		}
	}()

	// Wait for EITHER an OS signal (ctx.Done) OR a startup/runtime error from either server
	var runErr error
	select {
	case <-ctx.Done():
		log.Info("Shutdown signal received")
	case err := <-errCh:
		log.Error("Server error triggered shutdown", "err", err)
		runErr = err
	}

	// Gracefully shut down both servers
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err1 := apiServer.Shutdown(shutdownCtx)
	err2 := opsServer.Shutdown(shutdownCtx)

	// Wait for both server goroutines to finish exiting
	wg.Wait()

	return errors.Join(runErr, err1, err2)
}
