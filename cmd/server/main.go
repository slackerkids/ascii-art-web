package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/service"
)

type Data struct {
	AsciiText string
}

func NewHomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html")
	if err != nil {
		fmt.Printf("parsing template: %v", err)
	}

	err = tmpl.ExecuteTemplate(w, "base.html", Data{AsciiText: ""})
	if err != nil {
		fmt.Printf("Executing template: %v", err)
	}
}

func NewAsciiHandler(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("text")
	fontName := r.FormValue("fontname")

	if fontName == "" {
		fontName = "standard"
	}

	font, err := service.NewFont(fontName)
	if err != nil {
		log.Fatalf("creating font: %v", err)
	}

	asciiText, err := font.AsciiString(text)
	if err != nil {
		log.Fatalf("creating ascii text: %v", err)
	}

	tmpl, err := template.ParseFiles("templates/base.html")
	if err != nil {
		fmt.Printf("parsing template: %v", err)
	}

	err = tmpl.ExecuteTemplate(w, "base.html", Data{AsciiText: asciiText})
	if err != nil {
		fmt.Printf("Executing template: %v", err)
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	mux := http.NewServeMux()
	mux.HandleFunc("/", NewHomeHandler)
	mux.HandleFunc("/ascii-art", NewAsciiHandler)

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
