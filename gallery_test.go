package main

import (
	"database/sql"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"

	iconDB "github.com/sottey/iconvault/internal/db"
	"github.com/sottey/iconvault/internal/handlers"
)

func TestGallerySearch(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := iconDB.InitSchema(db); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO icons (path,filename,extension,tags,description) VALUES
	('misc/remote.png','remote.png','png','home','assistant'),
	('misc/my-home-assistant.png','my-home-assistant.png','png',NULL,NULL),
	('misc/home_assistant-dark.svg','home_assistant-dark.svg','svg','',''),
	('misc/home-assistant.png','home-assistant.png','png','',''),
	('ai_models/google.png','google.png','png','',''),
	('misc/gogle.png','gogle.png','png','','')`)
	if err != nil {
		t.Fatal(err)
	}
	handler := handlers.HandleSearch(db)
	images := regexp.MustCompile(`alt="([^"]+)"`)
	for _, tc := range []struct {
		query, options string
		want           []string
	}{
		{"Home Assistant", "", []string{"home-assistant.png", "home_assistant-dark.svg", "my-home-assistant.png", "remote.png"}},
		{"homeassistant", "", []string{"home-assistant.png", "home_assistant-dark.svg", "my-home-assistant.png"}},
		{"assist home", "&type=svg", []string{"home_assistant-dark.svg"}},
		{"dark homeassistant", "", []string{"home_assistant-dark.svg"}},
		{"home_assistant", "&size=1&page=2", []string{"home_assistant-dark.svg"}},
		{"ai models", "", []string{"google.png"}},
		{"gogle", "", []string{"gogle.png", "google.png"}},
		{"googel", "", []string{"google.png"}},
		{"home", "&type=ico", nil},
	} {
		t.Run(tc.query+tc.options, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/search?q="+url.QueryEscape(tc.query)+tc.options, nil)
			req.Header.Set("X-Gallery", "results")
			rec := httptest.NewRecorder()
			handler(rec, req)
			body := rec.Body.String()
			if rec.Code != 200 || strings.Contains(body, "<html") || !strings.Contains(body, `id="count"`) {
				t.Fatalf("invalid gallery fragment: %s", body)
			}
			var got []string
			for _, m := range images.FindAllStringSubmatch(body, -1) {
				got = append(got, m[1])
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
