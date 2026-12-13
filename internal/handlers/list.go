package handlers

import (
	"bytes"
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

type Icon struct {
	ID                                           int
	Path, Filename, Extension, Tags, Description string
}

type ListPageData struct {
	galleryFilters
	Collections, Resolutions          []string
	Files, LastPage, requestedPages   int
	Icons                             []tile
	Page, PageSize, TotalPages, Total int
	Query, PageURL                    string
	Pages                             []int
	Types, Formats                    []string
}

func (data *ListPageData) bounds() (int, int) {
	data.TotalPages = max(1, 1+(data.Total-1)/data.PageSize)
	if data.Page > data.TotalPages {
		data.Page = 1
	}
	// A metadata edit can invalidate multiple pages loaded with Load more.
	data.LastPage = data.Page + min(max(data.requestedPages, 1)-1, data.TotalPages-data.Page)
	end := data.Total
	if data.LastPage < data.TotalPages {
		end = data.LastPage * data.PageSize
	}
	return (data.Page - 1) * data.PageSize, end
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
			galleryFilters: galleryFilters{
				Appearance: q.Get("appearance"), Resolution: q.Get("resolution"),
				Collection: q.Get("collection"), Metadata: q.Get("metadata"), Grouped: q.Get("group") == "1",
			},
			Page: max(1, page), PageSize: size, Query: strings.TrimSpace(q.Get("q")),
			Types: q["type"], Formats: []string{"png", "svg", "webp", "ico", "jpg", "jpeg"},
		}
		if r.Header.Get("X-Gallery") == "results" {
			data.requestedPages, _ = strconv.Atoi(r.Header.Get("X-Gallery-Pages"))
		}
		if err := galleryPage(r.Context(), db, &data); err != nil {
			http.Error(w, "Could not load icons", http.StatusInternalServerError)
			return
		}
		params := data.params()
		params.Set("size", strconv.Itoa(size))
		params["type"] = data.Types
		if data.Query != "" {
			params.Set("q", data.Query)
		}
		data.PageURL = r.URL.Path + "?" + params.Encode()
		data.Pages = pageNumbers(data.Page, data.TotalPages)

		w.Header().Set("Vary", "X-Gallery, X-Gallery-Pages")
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
