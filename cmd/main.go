
package main

import (
	"errors"
	"log"
	"net/http"
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ku4ka778/PulseCheck/internal/config"
	"github.com/ku4ka778/PulseCheck/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	srv := server.New(cfg)

	errChan := make(chan error, 1)

	go func() {
		errChan <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-errChan:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}
    shutdownCtx, cancel := context.WithTimeout(
        context.Background(),
        cfg.ShutdownTimeout,
    )
    defer cancel()
}
