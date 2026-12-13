package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/sottey/iconvault/internal/handlers"
	"github.com/sottey/iconvault/internal/scan"
)

func fileCatalog(t *testing.T) (*sql.DB, string, http.Handler) {
	t.Helper()
	db := variantCatalog(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mail-dark.png", "mail.png", "unindexed.png"} {
		if err := os.WriteFile(filepath.Join(root, "a", name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r := chi.NewRouter()
	r.Post("/edit/{id}", handlers.HandleEditPost(db, root))
	r.Post("/delete", handlers.HandleDelete(db, root))
	return db, root, r
}

func postFiles(t *testing.T, r http.Handler, path string, values url.Values, want int) {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if path == "/delete" {
		req.Header.Set("X-Gallery", "delete")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s: got %d want %d: %s", path, rec.Code, want, rec.Body.String())
	}
}

func TestRenameAndRescan(t *testing.T) {
	db, root, r := fileCatalog(t)
	original := "a/mail-dark.png"
	for _, name := range []string{"Mail-dark.png", "new #1%.png"} {
		postFiles(t, r, "/edit/1", url.Values{"original": {original}, "filename": {name}, "tags": {"work"}, "description": {"updated"}}, 303)
		original = "a/" + name
		data, err := os.ReadFile(filepath.Join(root, original))
		if err != nil || string(data) != "mail-dark.png" {
			t.Fatal("renamed file missing or changed", err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "a/mail-dark.png")); !os.IsNotExist(err) {
		t.Fatal("old file still present")
	}
	if err := scan.ScanAndSync(db, root, nil); err != nil {
		t.Fatal(err)
	}
	var count, id int
	var filename, tags, description string
	if err := db.QueryRow("SELECT count(*),id,filename,tags,description FROM icons WHERE path=?", original).Scan(&count, &id, &filename, &tags, &description); err != nil || count != 1 || id != 1 || filename != "new #1%.png" || tags != "work" || description != "updated" {
		t.Fatal("incorrect catalog after rename", err)
	}
}

func TestRejectedRename(t *testing.T) {
	db, root, r := fileCatalog(t)
	for name, status := range map[string]int{"": 400, "../bad.png": 400, ".hidden.png": 400, "bad.svg": 400, "mail.png": 409, "unindexed.png": 409} {
		postFiles(t, r, "/edit/1", url.Values{"original": {"a/mail-dark.png"}, "filename": {name}, "tags": {"changed"}}, status)
	}
	for _, name := range []string{"mail-dark.png", "mail.png", "unindexed.png"} {
		data, err := os.ReadFile(filepath.Join(root, "a", name))
		if err != nil || string(data) != name {
			t.Fatal("unexpected file change", name, err)
		}
	}
	var tags, path string
	if err := db.QueryRow("SELECT path,tags FROM icons WHERE id=1").Scan(&path, &tags); err != nil || path != "a/mail-dark.png" || tags != "work" {
		t.Fatal("unexpected catalog change", err)
	}
}

func TestBatchDelete(t *testing.T) {
	db, root, r := fileCatalog(t)
	postFiles(t, r, "/delete", url.Values{"id": {"1", "3"}, "path": {"a/mail-dark.png", "a/mail.png"}}, 204)
	entries, err := os.ReadDir(filepath.Join(root, "a"))
	if err != nil || len(entries) != 1 || entries[0].Name() != "unindexed.png" {
		t.Fatal("wrong files remaining", entries, err)
	}
	if err := scan.ScanAndSync(db, root, nil); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM icons WHERE id IN (1,3) OR path IN ('a/mail-dark.png','a/mail.png')").Scan(&count); err != nil || count != 0 {
		t.Fatal("deleted icons still indexed", err)
	}
}

func TestBatchDeleteRollback(t *testing.T) {
	db, root, r := fileCatalog(t)
	for _, tc := range []struct {
		id, path string
		status   int
	}{
		{"1", "a/mail-dark.png", 400},
		{"3", "a/stale.png", 409},
		{"4", "a/mail_light@2x.svg", 500}, // missing on disk after first file has been staged
	} {
		postFiles(t, r, "/delete", url.Values{"id": {"1", tc.id}, "path": {"a/mail-dark.png", tc.path}}, tc.status)
		var count int
		if err := db.QueryRow("SELECT count(*) FROM icons").Scan(&count); err != nil || count != 7 {
			t.Fatal("catalog rollback failed", err)
		}
		data, err := os.ReadFile(filepath.Join(root, "a/mail-dark.png"))
		if err != nil || string(data) != "mail-dark.png" {
			t.Fatal("file rollback failed", err)
		}
	}
}

func TestRenameCommitRollback(t *testing.T) {
	db, root, r := fileCatalog(t)
	// Force the commit to fail after the new path has been created.
	_, err := db.Exec(`PRAGMA foreign_keys=ON;
 CREATE TABLE allowed (path TEXT PRIMARY KEY);
 CREATE TABLE pending (path TEXT REFERENCES allowed(path) DEFERRABLE INITIALLY DEFERRED);
 CREATE TRIGGER reject_rename AFTER UPDATE OF path ON icons
 BEGIN INSERT INTO pending VALUES (NEW.path); END;`)
	if err != nil {
		t.Fatal(err)
	}
	postFiles(t, r, "/edit/1", url.Values{"original": {"a/mail-dark.png"}, "filename": {"new.png"}}, 500)
	if _, err := os.Stat(filepath.Join(root, "a/new.png")); !os.IsNotExist(err) {
		t.Fatal("new file survived failed commit")
	}
	data, err := os.ReadFile(filepath.Join(root, "a/mail-dark.png"))
	if err != nil || string(data) != "mail-dark.png" {
		t.Fatal("file rollback failed", err)
	}
	var path string
	if err := db.QueryRow("SELECT path FROM icons WHERE id=1").Scan(&path); err != nil || path != "a/mail-dark.png" {
		t.Fatal("catalog rollback failed", err)
	}
}
