package handlers

import (
	"bytes"
	"database/sql"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Icon struct {
	ID                                           int
	Path, Filename, Extension, Tags, Description string
}

type ListPageData struct {
	Icons                             []Icon
	Page, PageSize, TotalPages, Total int
	Query, PageURL                    string
	Pages                             []int
	Types, Formats                    []string
}

func (data *ListPageData) offset() int {
	data.TotalPages = max(1, 1+(data.Total-1)/data.PageSize)
	if data.Page > data.TotalPages {
		data.Page = 1
	}
	return (data.Page - 1) * data.PageSize
}

func ListIconsHandler(db *sql.DB, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		page, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("size"))
		if size <= 0 {
			size = 25
		}
		data := ListPageData{
			Page: max(1, page), PageSize: size, Query: strings.TrimSpace(q.Get("q")),
			Types: q["type"], Formats: []string{"png", "svg", "webp", "ico", "jpg", "jpeg"},
		}
		if err := galleryPage(r.Context(), db, &data); err != nil {
			http.Error(w, "Could not load icons", http.StatusInternalServerError)
			return
		}
		params := url.Values{"size": {strconv.Itoa(size)}, "type": data.Types}
		if data.Query != "" {
			params.Set("q", data.Query)
		}
		data.PageURL = r.URL.Path + "?" + params.Encode()
		data.Pages = pageNumbers(data.Page, data.TotalPages)

		w.Header().Set("Vary", "X-Gallery")
		view := "layout"
		if r.Header.Get("X-Gallery") == "results" {
			view = "results"
		}
		var rendered bytes.Buffer
		if err := tmpl.ExecuteTemplate(&rendered, view, data); err != nil {
			http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = rendered.WriteTo(w)
	}
}
