package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	iconDB "github.com/sottey/iconvault/internal/db"
	"github.com/sottey/iconvault/internal/handlers"
)

func TestListIconsRendering(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := iconDB.InitSchema(db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 26; i++ {
		if _, err := db.Exec(`INSERT INTO icons (path, filename, extension, tags, description) VALUES (?, ?, 'png', 'test tag', 'test description')`, fmt.Sprintf("folder/test-%d.png", i), fmt.Sprintf("test-%d.png", i)); err != nil {
			t.Fatal(err)
		}
	}

	tmpl := handlers.ParseTemplates("templates/layout.html", "templates/index.html")
	for _, url := range []string{"/", "/?page=2&size=25"} {
		t.Run(url, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handlers.ListIconsHandler(db, tmpl)(recorder, httptest.NewRequest(http.MethodGet, url, nil))
			body := recorder.Body.String()
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", recorder.Code, body)
			}
			for _, want := range []string{"Items per page:", "Search by filename, tags, or description", "</html>"} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q in response", want)
				}
			}
			if strings.Contains(body, "Template error:") {
				t.Errorf("template error in response: %s", body)
			}
			if url == "/" && !strings.Contains(body, `aria-label="Last page">&gt;&gt;</a>`) {
				t.Error("missing last-page link")
			}
			if url != "/" && !strings.Contains(body, `aria-label="First page">&lt;&lt;</a>`) {
				t.Error("missing first-page link")
			}
			first, last, count := 0, 24, 25
			if url != "/" {
				first, last, count = 25, 25, 1
			}
			if got := strings.Count(body, "<img "); got != count {
				t.Errorf("rendered %d icons, want %d", got, count)
			}
			for i := first; i <= last; i++ {
				for _, want := range []string{fmt.Sprintf(`src="/static/folder/test-%d.png"`, i), fmt.Sprintf(`alt="test-%d.png"`, i), fmt.Sprintf(`href="/edit/%d"`, i+1), "test tag", "test description"} {
					if !strings.Contains(body, want) {
						t.Errorf("missing %q", want)
					}
				}
			}
		})
	}

	t.Run("template failure", func(t *testing.T) {
		broken := template.Must(template.New("layout").Parse(`partial HTML {{.MissingField}}`))
		recorder := httptest.NewRecorder()
		handlers.ListIconsHandler(db, broken)(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", recorder.Code)
		}
		if strings.Contains(recorder.Body.String(), "partial HTML") {
			t.Error("template failure sent partial HTML")
		}
	})
}
