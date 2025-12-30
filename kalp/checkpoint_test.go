package kalp

import (
	"context"
	"testing"
)

func TestMemoryCheckpointStore(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryCheckpointStore()

	t.Run("initial checkpoint is zero", func(t *testing.T) {
		checkpoint, err := store.GetCheckpoint(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if checkpoint != 0 {
			t.Errorf("expected initial checkpoint 0, got %d", checkpoint)
		}
	})

	t.Run("save and retrieve checkpoint", func(t *testing.T) {
		err := store.SaveCheckpoint(ctx, 100)
		if err != nil {
			t.Fatalf("failed to save checkpoint: %v", err)
		}

		checkpoint, err := store.GetCheckpoint(ctx)
		if err != nil {
			t.Fatalf("failed to get checkpoint: %v", err)
		}
		if checkpoint != 100 {
			t.Errorf("expected checkpoint 100, got %d", checkpoint)
		}
	})

	t.Run("update checkpoint", func(t *testing.T) {
		err := store.SaveCheckpoint(ctx, 200)
		if err != nil {
			t.Fatalf("failed to save checkpoint: %v", err)
		}

		checkpoint, err := store.GetCheckpoint(ctx)
		if err != nil {
			t.Fatalf("failed to get checkpoint: %v", err)
		}
		if checkpoint != 200 {
			t.Errorf("expected checkpoint 200, got %d", checkpoint)
		}
	})
}

