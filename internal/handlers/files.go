package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type fileChange struct {
	id                   int64
	path, staged, target string
}

// Keep the original in the same directory until SQLite commits. Staging also
// frees the old spelling for case-only renames on case-insensitive volumes.
func (c *fileChange) stage(root, name string) error {
	if !filepath.IsLocal(c.path) || filepath.Clean(c.path) != c.path {
		return errors.New("invalid catalog path")
	}
	c.path = filepath.Join(root, c.path)
	dir := filepath.Dir(c.path)
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir {
		return errors.New("invalid icon directory")
	}
	info, err := os.Lstat(c.path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("icon missing or not a regular file")
	}
	temp, err := os.MkdirTemp(dir, ".iconvault-")
	if err != nil {
		return err
	}
	staged := filepath.Join(temp, ".original")
	if err := os.Rename(c.path, staged); err != nil {
		os.Remove(temp)
		return err
	}
	c.staged = staged
	if name != "" {
		// Link fails if another file already occupies the requested name.
		target := filepath.Join(dir, name)
		if err := os.Link(staged, target); err != nil {
			return err
		}
		c.target = target
	}
	return nil
}

func (c fileChange) finish(committed bool) error {
	if c.staged == "" {
		return nil
	}
	if committed {
		if err := os.Remove(c.staged); err != nil {
			return err
		}
	} else {
		if c.target != "" {
			if err := os.Remove(c.target); err != nil {
				return err
			}
		}
		if err := os.Rename(c.staged, c.path); err != nil {
			return err
		}
	}
	return os.Remove(filepath.Dir(c.staged))
}

func HandleDelete(db *sql.DB, root string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gallery") != "delete" {
			http.Error(w, "Gallery request required.", 403)
			return
		}
		if err := r.ParseForm(); err != nil || len(r.PostForm["id"]) == 0 || len(r.PostForm["id"]) != len(r.PostForm["path"]) {
			http.Error(w, "Invalid selection.", 400)
			return
		}
		var changes []fileChange
		seen := make(map[int64]bool)
		for i, raw := range r.PostForm["id"] {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 || seen[id] {
				http.Error(w, "Invalid selection.", 400)
				return
			}
			seen[id] = true
			changes = append(changes, fileChange{id: id, path: r.PostForm["path"][i]})
		}
		applyChanges(w, db, root, changes, "", "", "")
	}
}

func validRename(path, name string) bool {
	ext := filepath.Ext(path)
	return ext != "" && filepath.Ext(name) == ext && !strings.HasPrefix(name, ".") &&
		!strings.ContainsAny(name, "/\\") && strings.IndexFunc(name, unicode.IsControl) < 0 &&
		strings.TrimSpace(strings.TrimSuffix(name, ext)) != ""
}

// A nonempty name edits one icon. Otherwise delete the entire selection.
// Match the original path as well as ID so a stale tab cannot delete a renamed icon.
func applyChanges(w http.ResponseWriter, db *sql.DB, root string, changes []fileChange, name, tags, description string) bool {
	root, err := filepath.EvalSymlinks(root)
	if err != nil || root == "" {
		http.Error(w, "Icon directory unavailable.", 500)
		return false
	}
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Catalog unavailable.", 500)
		return false
	}
	defer tx.Rollback()
	for _, c := range changes {
		var result sql.Result
		if name == "" {
			result, err = tx.Exec("DELETE FROM icons WHERE id=? AND path=?", c.id, c.path)
		} else {
			target := filepath.Join(filepath.Dir(c.path), name)
			result, err = tx.Exec(`UPDATE icons SET path=?,filename=?,tags=?,description=?
    WHERE id=? AND path=? AND NOT EXISTS (SELECT 1 FROM icons WHERE path=? AND id<>?)`, target, name, tags, description, c.id, c.path, target, c.id)
		}
		if err != nil {
			http.Error(w, "Could not update the catalog.", 500)
			return false
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			http.Error(w, "The icon changed or the name is already in use. Refresh and try again.", 409)
			return false
		}
	}
	for i := range changes {
		if err = changes[i].stage(root, name); err != nil {
			break
		}
	}
	if err == nil {
		err = tx.Commit()
	}
	var cleanup error
	for i := len(changes) - 1; i >= 0; i-- {
		if e := changes[i].finish(err == nil); e != nil {
			cleanup = errors.Join(cleanup, fmt.Errorf("%s: %w", changes[i].staged, e))
		}
	}
	if cleanup != nil {
		log.Printf("Icon file recovery required: %v", cleanup)
		http.Error(w, "File cleanup incomplete. Refresh and check the server log.", 500)
		return false
	}
	if err != nil {
		log.Printf("Icon file change failed: %v", err)
		if errors.Is(err, os.ErrExist) {
			http.Error(w, "A file with that name already exists.", 409)
		} else {
			http.Error(w, "Could not update icon files. Check the files and permissions.", 500)
		}
		return false
	}
	if name == "" {
		w.WriteHeader(http.StatusNoContent)
	}
	return true
}
