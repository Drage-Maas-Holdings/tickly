package store

import (
	"context"
	"sync"
	"time"
)

// Memory keeps items in memory. The handler tests use it, and the development deploy
// serves from it until the project chooses a database. A restarted pod starts empty.
type Memory struct {
	mu     sync.Mutex
	items  []Item
	nextID int64
	now    func() time.Time
}

// NewMemory returns an empty store.
func NewMemory() *Memory {
	return &Memory{nextID: 1, now: func() time.Time { return time.Now().UTC() }}
}

// ListItems returns the items, oldest first.
func (m *Memory) ListItems(_ context.Context) ([]Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]Item, len(m.items))
	copy(items, m.items)
	return items, nil
}

// CreateItem stores a new item and returns it.
func (m *Memory) CreateItem(_ context.Context, name ItemName) (Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item := Item{ID: m.nextID, Name: name.String(), CreatedAt: m.now()}
	m.nextID++
	m.items = append(m.items, item)
	return item, nil
}

// Ping always succeeds.
func (m *Memory) Ping(_ context.Context) error { return nil }
