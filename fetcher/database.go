package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	types "github.com/gordonpn/rss-feed-for-developers/fetcher/pkg"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

type Database struct {
	connection *sql.DB
}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Warn(fmt.Sprintf("Did not load .env file: %v", err))
	}
	log.SetLevel(log.DebugLevel)
}

func (database *Database) connect() error {
	host, exists := os.LookupEnv("POSTGRES_HOST")
	if !exists {
		host = "postgres"
	}
	user := os.Getenv("POSTGRES_NONROOT_USER")
	password := os.Getenv("POSTGRES_NONROOT_PASSWORD")
	dbname := "app_database"
	port := 5432
	pgURI := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=5", host, port, user, password, dbname)
	log.Info("Connecting to database...")
	db, err := sql.Open("postgres", pgURI)
	if err != nil {
		return err
	}
	if err := pingDatabase(db, time.Second); err != nil {
		return err
	}
	database.connection = db
	log.Info("Successfully connected to database")
	return nil
}

func (database *Database) Close() error {
	return database.connection.Close()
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

func (database *Database) insert(items []types.Post) error {
	log.Info("Inserting posts into database")
	for _, item := range items {
		query := `INSERT INTO posts (title, link, summary, published, author, id)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO NOTHING`
		_, err := database.connection.Exec(query, item.Title, item.Link, item.Description, item.Published, item.Author, item.ID)
		if err != nil {
			return err
		}
	}
	log.Info("Inserting posts into database: done")
	return nil
}
