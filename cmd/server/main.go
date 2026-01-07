package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func NewHelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello")
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", NewHelloHandler)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Graceful server shutdown
	go func() {
		<-ctx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		log.Println("[server] shutting down...")

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("[error] server shutdown: %v", err)
		}

		log.Printf("[server] server shutdown gracefully")
	}()

	// Start http server
	log.Printf("[server] HTTP server running at http://localhost%s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[fatal] HTTP server start: %v", err)
	}

}
