package handler

import (
	"html/template"
	"net/http"
)

type Page struct {
	Data any
}

var tmpl = template.Must(template.ParseFiles("templates/base.html"))

func New() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", HomeHandler)
	mux.HandleFunc("POST /ascii-art", AsciiHandler)

	return mux
}
