package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/service"
)

func AsciiHandler(w http.ResponseWriter, r *http.Request) {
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

	err = tmpl.ExecuteTemplate(w, "base.html", Page{Data: asciiText})
	if err != nil {
		fmt.Printf("Executing template: %v", err)
	}
}
