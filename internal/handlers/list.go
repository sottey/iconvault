package handlers

import (
	"bytes"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type Icon struct {
	ID          int
	Path        string
	Filename    string
	Extension   string
	Tags        string
	Description string
}

type ListPageData struct {
	Icons      []Icon
	Page       int
	PageSize   int
	TotalPages int
	Query      string
	Pages      []int
}

func ListIconsHandler(db *sql.DB, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("HANDLER: ListIconsHandler was called!")
		// Parse query params
		page := 1
		size := 25

		if p := r.URL.Query().Get("page"); p != "" {
			if pi, err := strconv.Atoi(p); err == nil && pi > 0 {
				page = pi
			}
		}

		if s := r.URL.Query().Get("size"); s != "" {
			if si, err := strconv.Atoi(s); err == nil && si > 0 {
				size = si
			}
		}

		// Count total icons
		var total int
		err := db.QueryRow("SELECT COUNT(1) FROM icons").Scan(&total)
		if err != nil {
			http.Error(w, "DB count error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Calculate offset
		offset := (page - 1) * size
		if offset >= total {
			offset = 0
			page = 1
		}

		// Fetch paged icons
		rows, err := db.Query(`SELECT id, path, filename, extension, tags, description FROM icons ORDER BY id LIMIT ? OFFSET ?`, size, offset)
		if err != nil {
			http.Error(w, "DB query error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var icons []Icon
		for rows.Next() {
			var icon Icon
			err := rows.Scan(&icon.ID, &icon.Path, &icon.Filename, &icon.Extension, &icon.Tags, &icon.Description)
			if err != nil {
				http.Error(w, "Row scan error: "+err.Error(), http.StatusInternalServerError)
				return
			}
			icons = append(icons, icon)
		}

		// Total pages
		totalPages := (total + size - 1) / size
		if totalPages < 1 {
			totalPages = 1
		}

		fmt.Printf("Handler values - Page: %d, PageSize: %d, TotalPages: %d\n", page, size, totalPages)

		pages := pageNumbers(page, totalPages)

		// Render
		data := ListPageData{
			Icons:      icons,
			Page:       page,
			PageSize:   size,
			TotalPages: totalPages,
			Query:      "",
			Pages:      pages,
		}

		var rendered bytes.Buffer
		err = tmpl.ExecuteTemplate(&rendered, "layout", data)
		if err != nil {
			http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = rendered.WriteTo(w)
	}
}
