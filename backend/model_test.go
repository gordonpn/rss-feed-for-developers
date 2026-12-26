package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFeedSelectsPostsByNameAndNewestFirst(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run against PostgreSQL")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	// Deliberately change column order and add a column outside the feed.
	_, err = db.Exec(`CREATE TEMP TABLE posts (
		id text, extra int, author text, published timestamp, title text, summary text, link text
	);
	INSERT INTO posts VALUES
		('1', 0, 'A', now() - interval '1 day', 'Older post', 'One', 'https://example.org/1'),
		('2', 0, 'B', now(), 'Newer post', 'Two', 'https://example.org/2'),
		('3', 0, 'C', now() - interval '92 days', 'Expired post', 'Three', 'https://example.org/3')`)
	if err != nil {
		t.Fatal(err)
	}
	app := App{DB: db}
	w := httptest.NewRecorder()
	app.handleFeed()(w, httptest.NewRequest(http.MethodGet, "/feed", nil))
	body := w.Body.String()
	newer, older := strings.Index(body, "Newer post"), strings.Index(body, "Older post")
	if w.Code != http.StatusOK || newer < 0 || older <= newer || strings.Contains(body, "Expired post") {
		t.Fatalf("unexpected feed (%d): %s", w.Code, body)
	}
}
