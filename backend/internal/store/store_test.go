package store_test

import (
	"errors"
	"strings"
	"testing"

	"tickly/backend/internal/store"
)

func TestItemNamesAreTrimmedAndLimited(t *testing.T) {
	name, err := store.NewItemName("  milk  ")
	if err != nil || name.String() != "milk" {
		t.Fatalf("got %q, %v", name.String(), err)
	}
	for _, raw := range []string{"", "   ", strings.Repeat("é", store.MaxNameLength+1)} {
		if _, err := store.NewItemName(raw); !errors.Is(err, store.ErrInvalidName) {
			t.Errorf("NewItemName(%q) gave %v, want ErrInvalidName", raw, err)
		}
	}
	if _, err := store.NewItemName(strings.Repeat("é", store.MaxNameLength)); err != nil {
		t.Errorf("a name of exactly %d characters was refused: %v", store.MaxNameLength, err)
	}
}
