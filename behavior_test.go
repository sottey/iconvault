package main

import (
	"database/sql"
	"fmt"
	"html"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	iconDB "github.com/sottey/iconvault/internal/db"
	"github.com/sottey/iconvault/internal/handlers"
	"github.com/sottey/iconvault/internal/scan"
)

func TestPaginationAndSearch(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := iconDB.InitSchema(db); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 12; i++ {
		if _, err := db.Exec(`INSERT INTO icons (path, filename, extension, tags, description) VALUES (?, ?, 'png', '', '')`, fmt.Sprintf("match & name-%d.png", i), fmt.Sprintf("match & name-%d.png", i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO icons (path, filename, extension, tags, description) VALUES ('other.svg', 'match & name.svg', 'svg', '', '')`); err != nil {
		t.Fatal(err)
	}
	tmpl := handlers.ParseTemplates("templates/layout.html", "templates/index.html")
	number := regexp.MustCompile(`(?:<a [^>]*>|<span aria-current="page" aria-disabled="true">)([0-9]+)</(?:a|span)>`)
	links := regexp.MustCompile(`href="([^"]+)"`)
	for _, search := range []bool{false, true} {
		for _, tc := range []struct {
			page int
			want []string
		}{
			{1, []string{"1", "2", "3", "4"}},
			{6, []string{"3", "4", "5", "6", "7", "8", "9"}},
			{12, []string{"9", "10", "11", "12"}},
		} {
			t.Run(fmt.Sprintf("search=%t/page=%d", search, tc.page), func(t *testing.T) {
				path := fmt.Sprintf("/?size=1&page=%d", tc.page)
				handler := handlers.ListIconsHandler(db, tmpl)
				last := 13
				if search {
					path = fmt.Sprintf("/search?q=match+%%26+name&type=png&type=jpg&size=1&page=%d", tc.page)
					handler = handlers.HandleSearch(db)
					last = 12
				}
				rr := httptest.NewRecorder()
				handler(rr, httptest.NewRequest("GET", path, nil))
				body := rr.Body.String()
				if rr.Code != 200 || !strings.Contains(body, "</html>") {
					t.Fatalf("bad response: %d %s", rr.Code, body)
				}
				if strings.Count(body, "<img ") != 1 {
					t.Fatalf("expected one result: %s", body)
				}
				want := tc.want
				if !search && tc.page == 12 {
					want = []string{"9", "10", "11", "12", "13"}
				}
				var got []string
				for _, match := range number.FindAllStringSubmatch(body, -1) {
					got = append(got, match[1])
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("pages %v, want %v", got, want)
				}
				if !strings.Contains(body, fmt.Sprintf(`aria-current="page" aria-disabled="true">%d</span>`, tc.page)) {
					t.Error("current page is not disabled")
				}
				seenFirst, seenLast := false, false
				for _, match := range links.FindAllStringSubmatch(body, -1) {
					u, err := url.Parse(html.UnescapeString(match[1]))
					if err != nil {
						t.Fatal(err)
					}
					q := u.Query()
					if q.Get("page") == "" {
						continue
					}
					seenFirst = seenFirst || q.Get("page") == "1"
					seenLast = seenLast || q.Get("page") == fmt.Sprint(last)
					if q.Get("size") != "1" {
						t.Error("lost page size")
					}
					if search && (u.Path != "/search" || q.Get("q") != "match & name" || !reflect.DeepEqual(q["type"], []string{"png", "jpg"})) {
						t.Errorf("lost search filters: %s", u)
					}
				}
				if tc.page > 1 && !seenFirst {
					t.Error("missing first-page destination")
				}
				if tc.page < last && !seenLast {
					t.Error("missing last-page destination")
				}
				if search {
					for _, want := range []string{`name="q" value="match &amp; name"`, `name="type" value="png"`, `name="type" value="jpg"`} {
						if !strings.Contains(body, want) {
							t.Errorf("missing filter form field: %s", want)
						}
					}
				}
			})
		}
	}
	for _, path := range []string{"/search?q=missing", "/search?q=match&type=webp", "/search?size=invalid&page=-1", "/search?size=1&page=9999"} {
		rr := httptest.NewRecorder()
		handlers.HandleSearch(db)(rr, httptest.NewRequest("GET", path, nil))
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), "</html>") {
			t.Errorf("%s failed: %s", path, rr.Body.String())
		}
		if strings.Contains(path, "missing") || strings.Contains(path, "webp") {
			if !strings.Contains(rr.Body.String(), "No results found.") {
				t.Error("missing empty result message")
			}
		}
	}
}

func TestScannerSkipsDotFiles(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := iconDB.InitSchema(db); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"visible.png", ".hidden.png", "._visible.png", "nested/visible.svg", "nested/.hidden.svg"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := scan.ScanAndSync(db, root, nil); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.Query("SELECT path FROM icons ORDER BY path")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			t.Fatal(err)
		}
		got = append(got, path)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"nested/visible.svg", "visible.png"}; !reflect.DeepEqual(got, want) {
		t.Errorf("scanned %v, want %v", got, want)
	}
}
