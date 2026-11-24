// Package store holds the domain types and the Store interface that the API calls.
//
// The API never names a database. Each backend is an adapter in this package that
// satisfies Store and passes the contract suite in storetest. cmd/server/main.go is the
// only file that picks an adapter.
package store

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxNameLength is the longest item name, in characters.
const MaxNameLength = 200

// ErrInvalidName is returned by NewItemName for an empty or too long name.
var ErrInvalidName = errors.New("the name must be 1 to 200 characters")

// ItemName is a validated, trimmed item name. Build one with NewItemName.
type ItemName struct{ value string }

// NewItemName trims the name and checks its length.
func NewItemName(raw string) (ItemName, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return ItemName{}, ErrInvalidName
	}
	return ItemName{value: name}, nil
}

// String returns the name.
func (n ItemName) String() string { return n.value }

// Item is one stored item.
type Item struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

// Store is every read and write the API needs. Its methods are operations, not queries.
type Store interface {
	ListItems(ctx context.Context) ([]Item, error)
	CreateItem(ctx context.Context, name ItemName) (Item, error)
	// Ping reports whether the store can serve requests. /healthz calls it.
	Ping(ctx context.Context) error
}
