package kalp

import (
	"context"
	"sync"
)

// CheckpointStore defines the interface for persisting listener state.
type CheckpointStore interface {
	// GetCheckpoint retrieves the last processed block number.
	// Returns 0 if no checkpoint exists.
	GetCheckpoint(ctx context.Context) (uint64, error)
	
	// SaveCheckpoint persists the last processed block number.
	SaveCheckpoint(ctx context.Context, blockNumber uint64) error
}

// MemoryCheckpointStore is an in-memory implementation of CheckpointStore.
// Useful for testing or ephemeral listeners.
type MemoryCheckpointStore struct {
	mu         sync.RWMutex
	checkpoint uint64
}

// NewMemoryCheckpointStore creates a new in-memory checkpoint store.
func NewMemoryCheckpointStore() *MemoryCheckpointStore {
	return &MemoryCheckpointStore{}
}

// GetCheckpoint retrieves the last processed block number.
func (m *MemoryCheckpointStore) GetCheckpoint(ctx context.Context) (uint64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.checkpoint, nil
}

// SaveCheckpoint persists the last processed block number.
func (m *MemoryCheckpointStore) SaveCheckpoint(ctx context.Context, blockNumber uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checkpoint = blockNumber
	return nil
}

