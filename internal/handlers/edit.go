package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sottey/iconvault/internal/models"
)

var editTmpl = ParseTemplates(
	"templates/layout.html",
	"templates/edit.html",
)

func HandleEditGet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		var icon models.Icon
		query := `SELECT id, path, filename, extension, tags, description FROM icons WHERE id = ?`
		err = db.QueryRow(query, id).Scan(&icon.ID, &icon.Path, &icon.Filename, &icon.Extension, &icon.Tags, &icon.Description)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		} else if err != nil {
			http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err = editTmpl.ExecuteTemplate(w, "layout", icon)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func HandleEditPost(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		tags := strings.TrimSpace(r.FormValue("tags"))
		description := strings.TrimSpace(r.FormValue("description"))

		update := `UPDATE icons SET tags = ?, description = ? WHERE id = ?`
		result, err := db.ExecContext(r.Context(), update, tags, description, id)
		if err != nil {
			http.Error(w, "DB error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if n, err := result.RowsAffected(); err == nil && n == 0 {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Gallery") == "save" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
