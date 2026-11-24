// Package storetest is the contract every Store adapter passes. Each adapter has a test
// that calls Run with a function returning a fresh, empty store.
package storetest

import (
	"context"
	"testing"

	"tickly/backend/internal/store"
)

// Run runs every contract test against stores made by fresh.
func Run(t *testing.T, fresh func(t *testing.T) store.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("a new store lists no items", func(t *testing.T) {
		items, err := fresh(t).ListItems(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 0 {
			t.Fatalf("got %d items, want 0", len(items))
		}
	})

	t.Run("created items list oldest first with distinct ids", func(t *testing.T) {
		s := fresh(t)
		for _, raw := range []string{"first", "second"} {
			name, err := store.NewItemName(raw)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateItem(ctx, name); err != nil {
				t.Fatal(err)
			}
		}
		items, err := s.ListItems(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 2 || items[0].Name != "first" || items[1].Name != "second" {
			t.Fatalf("got %+v", items)
		}
		if items[0].ID == items[1].ID {
			t.Fatal("two items share an id")
		}
		if items[0].CreatedAt.IsZero() {
			t.Fatal("an item has no creation time")
		}
	})

	t.Run("a store answers ping", func(t *testing.T) {
		if err := fresh(t).Ping(ctx); err != nil {
			t.Fatal(err)
		}
	})
}
