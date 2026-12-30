package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

type recoveringDatabase struct {
	driver.Conn
	attempts int
	closed   bool
}

func (*recoveringDatabase) Driver() driver.Driver { return nil }
func (c *recoveringDatabase) Connect(context.Context) (driver.Conn, error) {
	c.attempts++
	if c.attempts < 3 {
		return nil, errors.New("not ready yet")
	}
	return c, nil
}
func (c *recoveringDatabase) Close() error {
	c.closed = true
	return nil
}

func TestPingDatabaseRetriesUntilReady(t *testing.T) {
	c := new(recoveringDatabase)
	db := sql.OpenDB(c)
	defer db.Close()
	if err := pingDatabase(db, 0); err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil || c.attempts != 3 || c.closed {
		t.Fatalf("pool not usable: ping=%v attempts=%d closed=%v", err, c.attempts, c.closed)
	}
	fetcher := Database{connection: db}
	if err := fetcher.Close(); err != nil || !c.closed {
		t.Fatalf("expected fetcher to close the connection, got error=%v closed=%v", err, c.closed)
	}
}
