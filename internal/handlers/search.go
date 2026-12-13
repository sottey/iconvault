package handlers

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sottey/iconvault/internal/models"
)

var searchTmpl = ParseTemplates(
	"templates/layout.html",
	"templates/search.html",
)

func HandleSearch(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		types := r.URL.Query()["type"] // []string
		page, size := 1, 25
		if value, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && value > 0 {
			page = value
		}
		if value, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil && value > 0 {
			size = value
		}

		// Build query
		where := []string{}
		args := []any{}

		if q != "" {
			where = append(where, "(filename LIKE ? OR tags LIKE ? OR description LIKE ?)")
			like := "%" + q + "%"
			args = append(args, like, like, like)
		}

		if len(types) > 0 {
			placeholders := strings.Repeat("?,", len(types))
			placeholders = placeholders[:len(placeholders)-1]
			where = append(where, fmt.Sprintf("extension IN (%s)", placeholders))
			for _, t := range types {
				args = append(args, t)
			}
		}

		filter := ""
		if len(where) > 0 {
			filter = " WHERE " + strings.Join(where, " AND ")
		}
		var total int
		if err := db.QueryRow("SELECT COUNT(1) FROM icons"+filter, args...).Scan(&total); err != nil {
			http.Error(w, "DB count error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		totalPages := max(1, (total+size-1)/size)
		if page > totalPages {
			page = 1
		}
		query := "SELECT id, path, filename, extension, tags, description FROM icons" + filter + " ORDER BY id LIMIT ? OFFSET ?"
		args = append(args, size, (page-1)*size)

		rows, err := db.Query(query, args...)
		if err != nil {
			http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var results []models.Icon
		for rows.Next() {
			var icon models.Icon
			if err := rows.Scan(&icon.ID, &icon.Path, &icon.Filename, &icon.Extension, &icon.Tags, &icon.Description); err != nil {
				http.Error(w, "DB scan error: "+err.Error(), http.StatusInternalServerError)
				return
			}
			results = append(results, icon)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "DB read error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		params := url.Values{"q": {q}, "type": types, "size": {strconv.Itoa(size)}}

		data := struct {
			Query                      string
			Types                      []string
			Results                    []models.Icon
			Page, PageSize, TotalPages int
			Pages                      []int
			PageURL                    string
		}{
			Query:      q,
			Types:      types,
			Results:    results,
			Page:       page,
			PageSize:   size,
			TotalPages: totalPages,
			Pages:      pageNumbers(page, totalPages),
			PageURL:    "/search?" + params.Encode(),
		}

		var rendered bytes.Buffer
		err = searchTmpl.ExecuteTemplate(&rendered, "layout", data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = rendered.WriteTo(w)
	}
}
