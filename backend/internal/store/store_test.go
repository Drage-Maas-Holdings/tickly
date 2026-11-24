package store_test

import (
	"errors"
	"strings"
	"testing"

	"tickly/backend/internal/store"
)

func TestTicketInputIsTrimmedAndLimited(t *testing.T) {
	in, err := store.NewTicket("  Printer jams  ", "", "hardware", "high")
	if err != nil || in.Subject != "Printer jams" {
		t.Fatalf("got subject %q, %v", in.Subject, err)
	}
	for _, raw := range []string{"", "   ", strings.Repeat("é", store.MaxSubjectLength+1)} {
		if _, err := store.NewTicket(raw, "", "hardware", "high"); !errors.Is(err, store.ErrInvalidSubject) {
			t.Errorf("NewTicket subject %q gave %v, want ErrInvalidSubject", raw, err)
		}
	}
	if _, err := store.NewTicket("Printer jams", strings.Repeat("é", store.MaxDescriptionLength+1), "hardware", "high"); !errors.Is(err, store.ErrInvalidDescription) {
		t.Errorf("a long description gave %v, want ErrInvalidDescription", err)
	}
	if _, err := store.NewTicket("Printer jams", "", "hardware", "high"); err != nil {
		t.Errorf("an empty description was refused: %v", err)
	}
}
