package kalp

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type mockBlockSource struct {
	mu             sync.Mutex
	latestBlock    uint64
	blocks         map[uint64]*Block
	getLatestCalls int
	getBlockCalls  int
	latestErr      error
	blockErr       error
}

func newMockBlockSource(latestBlock uint64) *mockBlockSource {
	blocks := make(map[uint64]*Block)
	for i := uint64(1); i <= latestBlock; i++ {
		blocks[i] = &Block{
			Number: i,
			Hash:   "hash-" + string(rune(i)),
		}
	}
	return &mockBlockSource{
		latestBlock: latestBlock,
		blocks:      blocks,
	}
}

func (m *mockBlockSource) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getLatestCalls++
	if m.latestErr != nil {
		return 0, m.latestErr
	}
	return m.latestBlock, nil
}

func (m *mockBlockSource) GetBlock(ctx context.Context, blockNumber uint64) (*Block, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getBlockCalls++
	if m.blockErr != nil {
		return nil, m.blockErr
	}
	block, ok := m.blocks[blockNumber]
	if !ok {
		return nil, errors.New("block not found")
	}
	return block, nil
}

func (m *mockBlockSource) addBlock(blockNumber uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blocks[blockNumber] = &Block{
		Number: blockNumber,
		Hash:   "hash-new",
	}
	m.latestBlock = blockNumber
}

func TestListener_DetermineStartBlock(t *testing.T) {
	ctx := context.Background()

	t.Run("from checkpoint", func(t *testing.T) {
		store := NewMemoryCheckpointStore()
		store.SaveCheckpoint(ctx, 100)

		source := newMockBlockSource(200)
		listener := NewListener(source, Config{
			StartBlock:      50,
			CheckpointStore: store,
		})

		startBlock, err := listener.determineStartBlock(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Should resume from checkpoint + 1
		if startBlock != 101 {
			t.Errorf("expected start block 101, got %d", startBlock)
		}
	})

	t.Run("from config", func(t *testing.T) {
		source := newMockBlockSource(200)
		listener := NewListener(source, Config{
			StartBlock: 50,
		})

		startBlock, err := listener.determineStartBlock(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if startBlock != 50 {
			t.Errorf("expected start block 50, got %d", startBlock)
		}
	})

	t.Run("default to 1", func(t *testing.T) {
		source := newMockBlockSource(200)
		listener := NewListener(source, Config{})

		startBlock, err := listener.determineStartBlock(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if startBlock != 1 {
			t.Errorf("expected start block 1, got %d", startBlock)
		}
	})
}

func TestListener_ProcessAvailableBlocks(t *testing.T) {
	ctx := context.Background()

	t.Run("process single block", func(t *testing.T) {
		source := newMockBlockSource(10)
		store := NewMemoryCheckpointStore()
		listener := NewListener(source, Config{
			StartBlock:      1,
			Confirmations:   0,
			CheckpointStore: store,
		})

		var processedBlocks []uint64
		handler := func(ctx context.Context, block *Block) error {
			processedBlocks = append(processedBlocks, block.Number)
			return nil
		}

		nextBlock, err := listener.processAvailableBlocks(ctx, 5, handler)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should process blocks 5-10
		if len(processedBlocks) != 6 {
			t.Errorf("expected 6 blocks processed, got %d", len(processedBlocks))
		}
		if nextBlock != 11 {
			t.Errorf("expected next block 11, got %d", nextBlock)
		}

		// Check checkpoint
		checkpoint, _ := store.GetCheckpoint(ctx)
		if checkpoint != 10 {
			t.Errorf("expected checkpoint 10, got %d", checkpoint)
		}
	})

	t.Run("respect confirmations", func(t *testing.T) {
		source := newMockBlockSource(10)
		listener := NewListener(source, Config{
			StartBlock:    1,
			Confirmations: 3,
		})

		var processedBlocks []uint64
		handler := func(ctx context.Context, block *Block) error {
			processedBlocks = append(processedBlocks, block.Number)
			return nil
		}

		nextBlock, err := listener.processAvailableBlocks(ctx, 1, handler)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Latest is 10, confirmations is 3, so should process up to 7
		if len(processedBlocks) != 7 {
			t.Errorf("expected 7 blocks processed (1-7), got %d", len(processedBlocks))
		}
		if nextBlock != 8 {
			t.Errorf("expected next block 8, got %d", nextBlock)
		}
	})

	t.Run("not enough confirmations", func(t *testing.T) {
		source := newMockBlockSource(2)
		listener := NewListener(source, Config{
			StartBlock:    1,
			Confirmations: 5,
		})

		handler := func(ctx context.Context, block *Block) error {
			return nil
		}

		nextBlock, err := listener.processAvailableBlocks(ctx, 1, handler)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Not enough blocks for confirmations, should not process anything
		if nextBlock != 1 {
			t.Errorf("expected next block still 1, got %d", nextBlock)
		}
	})
}

func TestListener_Retry(t *testing.T) {
	ctx := context.Background()

	t.Run("retry on transient error", func(t *testing.T) {
		source := newMockBlockSource(5)
		listener := NewListener(source, Config{
			StartBlock:    1,
			RetryAttempts: 3,
			RetryBackoff:  10 * time.Millisecond,
		})

		attempt := 0
		handler := func(ctx context.Context, block *Block) error {
			attempt++
			if attempt < 3 {
				return errors.New("transient error")
			}
			return nil
		}

		err := listener.processBlock(ctx, 1, handler)
		if err != nil {
			t.Fatalf("expected success after retries, got error: %v", err)
		}
		if attempt != 3 {
			t.Errorf("expected 3 attempts, got %d", attempt)
		}
	})

	t.Run("fail after max retries", func(t *testing.T) {
		source := newMockBlockSource(5)
		listener := NewListener(source, Config{
			StartBlock:    1,
			RetryAttempts: 2,
			RetryBackoff:  10 * time.Millisecond,
		})

		handler := func(ctx context.Context, block *Block) error {
			return errors.New("permanent error")
		}

		err := listener.processBlock(ctx, 1, handler)
		if err == nil {
			t.Error("expected error after max retries, got nil")
		}
	})
}

func TestListener_ContextCancellation(t *testing.T) {
	t.Run("listen respects context cancellation", func(t *testing.T) {
		source := newMockBlockSource(1000)
		listener := NewListener(source, Config{
			StartBlock:   1,
			PollInterval: 10 * time.Millisecond,
		})

		ctx, cancel := context.WithCancel(context.Background())

		processed := 0
		handler := func(ctx context.Context, block *Block) error {
			processed++
			if processed >= 5 {
				cancel()
			}
			return nil
		}

		err := listener.Listen(ctx, handler)
		if err != context.Canceled && !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled error, got %v", err)
		}
		if processed < 5 {
			t.Errorf("expected at least 5 blocks processed, got %d", processed)
		}
	})
}

func TestEventKey(t *testing.T) {
	block := &Block{
		Number: 123,
		Hash:   "0xabc",
	}

	key := EventKey(block)
	expected := "123:0xabc"
	if key != expected {
		t.Errorf("expected key %s, got %s", expected, key)
	}
}

func TestListener_DefaultConfig(t *testing.T) {
	source := newMockBlockSource(10)
	listener := NewListener(source, Config{})

	// Check that defaults are set
	if listener.config.PollInterval == 0 {
		t.Error("expected default PollInterval to be set")
	}
	if listener.config.RetryAttempts == 0 {
		t.Error("expected default RetryAttempts to be set")
	}
	if listener.config.RetryBackoff == 0 {
		t.Error("expected default RetryBackoff to be set")
	}
}

