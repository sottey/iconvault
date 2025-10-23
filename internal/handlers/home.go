package handlers

import (
	"net/http"
)

var homeTmpl = ParseTemplates(
	"templates/layout.html",
	"templates/index.html",
)

func HandleHome(w http.ResponseWriter, r *http.Request) {
	err := homeTmpl.ExecuteTemplate(w, "layout", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
