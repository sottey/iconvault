package main

import (
	"database/sql"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	iconDB "github.com/sottey/iconvault/internal/db"
	"github.com/sottey/iconvault/internal/handlers"
)

func variantCatalog(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := iconDB.InitSchema(db); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO icons(path,filename,extension,tags,description) VALUES
	('a/mail-dark.png','mail-dark.png','png','work',''),
	('b/mail-light.png','mail-light.png','png','',''),
	('a/mail.png','mail.png','png','',''),
	('a/mail_light@2x.svg','mail_light@2x.svg','svg',NULL,NULL),
	('a/mail-dark-mode.png','mail-dark-mode.png','png','',''),
	('cloud-2x.png','cloud-2x.png','png','',''),
	('cloud-10x.png','cloud-10x.png','png','','')`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestVariantGallery(t *testing.T) {
	handler := handlers.HandleSearch(variantCatalog(t))
	for _, tc := range []struct {
		query string
		tiles int
		want  []string
	}{
		{"", 7, []string{"7 icons"}},
		{"group=1", 4, []string{"7 icons · 4 results", "3 variants", "2 variants", `alt="cloud-10x.png"`}},
		{"group=1&size=1", 1, []string{`alt="mail.png"`, "3 variants", "group=1", "page=2"}},
		{"group=1&size=1&page=2", 1, []string{`alt="mail-light.png"`}},
		{"group=1&collection=a&appearance=light&resolution=2x&metadata=untagged&type=svg", 1, []string{`alt="mail_light@2x.svg"`}},
		{"group=1&appearance=dark&metadata=tagged", 1, []string{`alt="mail-dark.png"`}},
		{"group=1&appearance=default&collection=a", 2, []string{`alt="mail-dark-mode.png"`}},
		{"group=1&collection=.&resolution=2x", 1, []string{`alt="cloud-2x.png"`}},
		{"group=1&metadata=untagged&appearance=dark", 0, []string{"No results found."}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/search?"+tc.query, nil)
			rec := httptest.NewRecorder()
			handler(rec, req)
			body := rec.Body.String()
			if rec.Code != 200 || strings.Count(body, `class="tile"`) != tc.tiles {
				t.Fatalf("status %d, wanted %d tiles", rec.Code, tc.tiles)
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
	req := httptest.NewRequest("GET", "/search?group=1&size=1", nil)
	req.Header.Set("X-Gallery", "results")
	req.Header.Set("X-Gallery-Pages", "2")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if strings.Count(rec.Body.String(), `class="tile"`) != 2 || !strings.Contains(rec.Body.String(), `size=1&page=3">Load more`) {
		t.Error("refresh lost loaded range or next page")
	}
}

func TestVariantMetadata(t *testing.T) {
	db := variantCatalog(t)
	r := chi.NewRouter()
	r.Post("/edit/{id}", handlers.HandleEditPost(db))
	post := func(id string, live bool) int {
		values := url.Values{"tags": {" personal, work "}, "description": {" test & check "}}
		req := httptest.NewRequest("POST", "/edit/"+id, strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if live {
			req.Header.Set("X-Gallery", "save")
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	if post("3", true) != 204 || post("999", true) != 404 {
		t.Fatal("unexpected panel save status")
	}
	var tags, desc, sibling string
	if err := db.QueryRow("SELECT tags,description,(SELECT tags FROM icons WHERE id=1) FROM icons WHERE id=3").Scan(&tags, &desc, &sibling); err != nil {
		t.Fatal(err)
	}
	if tags != "personal, work" || desc != "test & check" || sibling != "work" {
		t.Fatal("wrong variant metadata")
	}
	if post("3", false) != 303 {
		t.Fatal("standalone editor should redirect")
	}
}
