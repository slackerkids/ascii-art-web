package handler

import (
	"fmt"
	"html/template"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html")
	if err != nil {
		fmt.Printf("parsing template: %v", err)
	}

	err = tmpl.ExecuteTemplate(w, "base.html", Page{Data: ""})
	if err != nil {
		fmt.Printf("Executing template: %v", err)
	}
}
