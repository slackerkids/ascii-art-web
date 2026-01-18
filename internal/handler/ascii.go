package handler

import (
	"log"
	"net/http"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/service"
)

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	text := r.FormValue("text")
	if text == "" {
		http.Error(w, "Text is required", http.StatusBadRequest)
		return
	}

	if err := service.IsASCII(text); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fontName := r.FormValue("fontname")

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
