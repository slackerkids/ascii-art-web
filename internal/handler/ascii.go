package handler

import (
	"log"
	"net/http"
	"strings"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/service"
)

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// Check for unexpected fields
	allowedFields := map[string]bool{
		"text":     true,
		"fontname": true,
	}

	for key := range r.Form {
		if !allowedFields[key] {
			http.Error(w, "Unexpected field: "+key, http.StatusBadRequest)
			return
		}
	}

	text := r.Form.Get("text")
	if text == "" {
		http.Error(w, "Text is required", http.StatusBadRequest)
		return
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	if err := service.IsASCII(text); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fontName := r.Form.Get("fontname")

	if fontName == "" {
		fontName = "standard"
	}

	font, err := service.GetFont(fontName)
	if err != nil {
		http.Error(w, "Internal font", http.StatusInternalServerError)
		return
	}

	asciiText, err := font.AsciiString(text)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base.html", Page{Data: asciiText})
	if err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		log.Printf("template error: %v", err)
		return
	}
}
