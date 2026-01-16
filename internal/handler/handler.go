package handler

import "net/http"

type Page struct {
	Data any
}

func New() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", HomeHandler)
	mux.HandleFunc("/ascii-art", AsciiHandler)

	return mux
}
