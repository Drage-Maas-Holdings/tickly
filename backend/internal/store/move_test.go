package store_test

import (
	"errors"
	"testing"

	"tickly/backend/internal/store"
)

func TestOnlyForwardSingleStepsAreAllowed(t *testing.T) {
	statuses := []store.Status{
		store.StatusSubmitted,
		store.StatusTriaged,
		store.StatusAssigned,
		store.StatusInProgress,
		store.StatusResolved,
		store.StatusClosed,
	}
	allowed := map[[2]store.Status]bool{
		{store.StatusTriaged, store.StatusAssigned}:    true,
		{store.StatusAssigned, store.StatusInProgress}: true,
		{store.StatusInProgress, store.StatusResolved}: true,
		{store.StatusResolved, store.StatusClosed}:     true,
	}
	for _, from := range statuses {
		for _, to := range statuses {
			t.Run(string(from)+" to "+string(to), func(t *testing.T) {
				err := store.CheckMove(from, to, "Replaced the toner")
				if allowed[[2]store.Status{from, to}] {
					if err != nil {
						t.Fatalf("%s to %s gave %v, want allowed", from, to, err)
					}
					return
				}
				if !errors.Is(err, store.ErrMoveNotAllowed) {
					t.Fatalf("%s to %s gave %v, want ErrMoveNotAllowed", from, to, err)
				}
			})
		}
	}
}

func TestResolvingNeedsANote(t *testing.T) {
	for _, c := range []struct{ name, note string }{
		{"an empty note", ""},
		{"a blank note", "   "},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := store.CheckMove(store.StatusInProgress, store.StatusResolved, c.note)
			if !errors.Is(err, store.ErrNoteRequired) {
				t.Fatalf("got %v, want ErrNoteRequired", err)
			}
		})
	}
}
