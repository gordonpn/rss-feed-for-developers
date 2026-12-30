package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func connectDB(a *App, pgURI string) error {
	log.Info("Attempting to connect to database")
	db, err := sql.Open("postgres", pgURI)
	if err != nil {
		return err
	}
	if err := pingDatabase(db, time.Second); err != nil {
		return err
	}
	a.DB = db
	log.Info("Successfully connected to database")
	return nil
}

// pingDatabase keeps one connection pool across retries. The caller owns it
// on success; on failure there is no usable pool to keep.
func pingDatabase(db *sql.DB, backoff time.Duration) error {
	const attempts = 5
	var err error
	for i := 1; i <= attempts; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err == nil {
			return nil
		}
		if i < attempts {
			delay := time.Duration(i*i) * backoff
			log.Infof("Database connection attempt %d failed, retrying in %s", i, delay)
			time.Sleep(delay)
		}
	}
	db.Close()
	return fmt.Errorf("could not connect to database after %d attempts: %w", attempts, err)
}
