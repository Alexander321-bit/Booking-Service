package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    address,
		Handler: handler,
	}
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, req *http.Request) {
		_, err := w.Write([]byte("Hello\n"))
		if err != nil {
			log.Error("failed to write response", "error", err)
			return
		}
		log.Info("handler called successfully", slog.String("method", req.Method))
	})
	mux.HandleFunc("GET /{name}", func(w http.ResponseWriter, req *http.Request) {
		_, err := w.Write([]byte("Hello, " + req.PathValue("name") + "!\n"))
		if err != nil {
			log.Error("failed to write response", "error", err)
			return
		}
		log.Info("handler called successfully", "method", req.Method, "name", req.PathValue("name"))
	})
	server := NewServer("localhost:8081", mux)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
		}
		return
	case <-ctx.Done():
		log.Info("Shutting down server")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("failed to shutdown", "error", err)
		err = server.Close()
		if err != nil {
			log.Error("error while closing", "error", err)
		}
	}
	log.Info("Server closed")
}
