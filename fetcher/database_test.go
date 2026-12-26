package main

import (
	"database/sql"
	"os"
	"testing"
	"time"

	types "github.com/gordonpn/rss-feed-for-developers/fetcher/pkg"
)

func TestInsertCommitsOrRollsBackWholeBatch(t *testing.T) {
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
	_, err = db.Exec(`CREATE TEMP TABLE posts (
		title text CHECK (title <> ''), link text, summary text,
		published timestamp, author text, id text UNIQUE
	)`)
	if err != nil {
		t.Fatal(err)
	}
	database := Database{connection: db}
	first := types.Post{ID: "1", Title: "First", Published: time.Now()}
	second := types.Post{ID: "2", Published: time.Now()}
	checkCount := func(want int) {
		t.Helper()
		var got int
		if err := db.QueryRow("SELECT count(*) FROM posts").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("got %d posts, want %d", got, want)
		}
	}
	if err := database.insert([]types.Post{first, second}); err == nil {
		t.Fatal("expected the empty title to fail")
	}
	checkCount(0)
	second.Title = "Second"
	if err := database.insert([]types.Post{first, second, first}); err != nil {
		t.Fatal(err)
	}
	checkCount(2)
}
