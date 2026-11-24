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

func TestSQLiteKeepsItemsAcrossARestart(t *testing.T) {
	ctx := context.Background()
	path := tempDB(t)
	first, err := store.NewSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	name, _ := store.NewItemName("milk")
	if _, err := first.CreateItem(ctx, name); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second := opened(t)(store.NewSQLite(ctx, path))
	items, err := second.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "milk" {
		t.Fatalf("after reopening got %+v", items)
	}
}

func TestSQLiteWritesTakeTurnsWithoutLockErrors(t *testing.T) {
	ctx := context.Background()
	s := opened(t)(store.NewSQLite(ctx, tempDB(t)))
	name, _ := store.NewItemName("item")
	var wg sync.WaitGroup
	errs := make(chan error, 50)
	for range 50 {
		wg.Go(func() {
			if _, err := s.CreateItem(ctx, name); err != nil {
				errs <- err
			}
			if _, err := s.ListItems(ctx); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	items, err := s.ListItems(ctx)
	if err != nil || len(items) != 50 {
		t.Fatalf("got %d items, %v", len(items), err)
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
