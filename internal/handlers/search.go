package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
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

		query := "SELECT id, path, filename, extension, tags, description FROM icons"
		if len(where) > 0 {
			query += " WHERE " + strings.Join(where, " AND ")
		}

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

		data := struct {
			Query   string
			Types   []string
			Results []models.Icon
		}{
			Query:   q,
			Types:   types,
			Results: results,
		}

		err = searchTmpl.ExecuteTemplate(w, "layout", data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
