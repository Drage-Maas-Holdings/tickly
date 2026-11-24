package store_test

import (
	"testing"

	"tickly/backend/internal/store"
	"tickly/backend/internal/store/storetest"
)

func TestMemoryKeepsTheContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T) store.Store { return store.NewMemory() })
}
