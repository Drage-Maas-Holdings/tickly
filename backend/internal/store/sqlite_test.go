package store_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"

	"tickly/backend/internal/store"
	"tickly/backend/internal/store/storetest"
)

func TestSQLiteKeepsTheContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T) store.Store { return opened(t)(store.NewSQLite(context.Background(), tempDB(t))) })
}

func TestSQLiteMigratesAVersionOneDatabase(t *testing.T) {
	ctx := context.Background()
	path := tempDB(t)
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE items (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
		created_at TEXT NOT NULL
	) STRICT;
	INSERT INTO items (name, created_at) VALUES ('milk', '2026-11-24T10:00:00Z');
	PRAGMA user_version = 1;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s := opened(t)(store.NewSQLite(ctx, path))

	read, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	var version int
	if err := read.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("user_version is %d, want 2", version)
	}
	var items int
	if err := read.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'items'").Scan(&items); err != nil {
		t.Fatal(err)
	}
	if items != 0 {
		t.Fatal("the items table is still there")
	}
	in, err := store.NewTicket("Printer jams", "", "hardware", "high")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTicket(ctx, 1, in); err != nil {
		t.Fatal(err)
	}
}

func TestSQLiteKeepsTicketsAcrossARestart(t *testing.T) {
	ctx := context.Background()
	path := tempDB(t)
	first := opened(t)(store.NewSQLite(ctx, path))
	in, err := store.NewTicket("Printer jams", "", "hardware", "high")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.CreateTicket(ctx, 1, in); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := opened(t)(store.NewSQLite(ctx, path))
	tickets, err := second.ListTickets(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 1 || tickets[0].Subject != "Printer jams" {
		t.Fatalf("after reopening got %+v", tickets)
	}
}

func TestSQLiteWritesTakeTurnsWithoutLockErrors(t *testing.T) {
	ctx := context.Background()
	s := opened(t)(store.NewSQLite(ctx, tempDB(t)))
	in, err := store.NewTicket("Printer jams", "", "hardware", "high")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 50)
	for range 50 {
		wg.Go(func() {
			if _, err := s.CreateTicket(ctx, 1, in); err != nil {
				errs <- err
			}
			if _, err := s.ListTickets(ctx, 1); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	tickets, err := s.ListTickets(ctx, 1)
	if err != nil || len(tickets) != 50 {
		t.Fatalf("got %d tickets, %v", len(tickets), err)
	}
}

func TestSQLiteUsesWALMode(t *testing.T) {
	path := tempDB(t)
	opened(t)(store.NewSQLite(context.Background(), path))
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode is %q, %v", mode, err)
	}
}

func tempDB(t *testing.T) string { return filepath.Join(t.TempDir(), "test.db") }

// opened fails the test when NewSQLite failed, and closes the store when the test ends.
func opened(t *testing.T) func(*store.SQLite, error) *store.SQLite {
	return func(s *store.SQLite, err error) *store.SQLite {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
}
