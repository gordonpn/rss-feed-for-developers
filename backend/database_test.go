package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"
)

type unavailableDatabase struct {
	cause          error
	attempts       int
	missingTimeout bool
}

func (*unavailableDatabase) Driver() driver.Driver { return nil }

func (c *unavailableDatabase) Connect(ctx context.Context) (driver.Conn, error) {
	c.attempts++
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 5*time.Second {
		c.missingTimeout = true
	}
	return nil, c.cause
}

func TestPingDatabaseClosesPoolAfterLastFailure(t *testing.T) {
	c := &unavailableDatabase{cause: errors.New("database is offline")}
	db := sql.OpenDB(c)
	defer db.Close()

	if err := pingDatabase(db, 0); !errors.Is(err, c.cause) {
		t.Fatalf("expected the last ping error; got %v", err)
	}
	if c.attempts != 5 || c.missingTimeout {
		t.Fatalf("expected 5 bounded attempts, got %d (missing timeout: %v)", c.attempts, c.missingTimeout)
	}
	if err := db.Ping(); err == nil || c.attempts != 5 {
		t.Fatal("exhausted pool accepted another connection attempt")
	}
}
