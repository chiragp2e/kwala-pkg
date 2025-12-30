package kalp

import (
	"context"
	"fmt"
	"time"
)

// Config configures the block listener behavior.
type Config struct {
	// StartBlock is the block number to start listening from.
	// If 0, will resume from checkpoint or start from block 1.
	StartBlock uint64

	// Confirmations is the number of confirmations to wait before processing a block.
	// Listener will process up to (latest - confirmations).
	Confirmations uint64

	// PollInterval is how often to check for new blocks.
	PollInterval time.Duration

	// RetryAttempts is the number of times to retry on transient errors.
	// Set to 0 to disable retries.
	RetryAttempts int

	// RetryBackoff is the initial backoff duration between retries.
	// Backoff doubles on each retry (exponential backoff).
	RetryBackoff time.Duration

	// CheckpointStore persists the last processed block.
	// If nil, no checkpointing is performed.
	CheckpointStore CheckpointStore
}

// BlockHandler is called for each block. Return an error to trigger retry.
// To support at-least-once processing with idempotency:
//   - Generate an idempotency key from block.Number and block.Hash
//   - Check if this block was already processed
//   - Process the block
//   - Mark as processed
type BlockHandler func(ctx context.Context, block *Block) error

// Listener processes blockchain blocks sequentially.
type Listener struct {
	source BlockSource
	config Config
}

// NewListener creates a new block listener.
func NewListener(source BlockSource, config Config) *Listener {
	// Set defaults
	if config.PollInterval == 0 {
		config.PollInterval = 5 * time.Second
	}
	if config.RetryAttempts == 0 {
		config.RetryAttempts = 3
	}
	if config.RetryBackoff == 0 {
		config.RetryBackoff = time.Second
	}

	return &Listener{
		source: source,
		config: config,
	}
}

// Listen starts processing blocks. Blocks until context is cancelled or an unrecoverable error occurs.
func (l *Listener) Listen(ctx context.Context, handler BlockHandler) error {
	// Determine starting block
	startBlock, err := l.determineStartBlock(ctx)
	if err != nil {
		return fmt.Errorf("failed to determine start block: %w", err)
	}

	currentBlock := startBlock
	ticker := time.NewTicker(l.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			// Process available blocks
			processed, err := l.processAvailableBlocks(ctx, currentBlock, handler)
			if err != nil {
				return fmt.Errorf("failed to process blocks: %w", err)
			}
			currentBlock = processed
		}
	}
}

// determineStartBlock figures out which block to start from.
func (l *Listener) determineStartBlock(ctx context.Context) (uint64, error) {
	// Check checkpoint first
	if l.config.CheckpointStore != nil {
		checkpoint, err := l.config.CheckpointStore.GetCheckpoint(ctx)
		if err != nil {
			return 0, fmt.Errorf("failed to get checkpoint: %w", err)
		}
		if checkpoint > 0 {
			// Resume from next block after checkpoint
			return checkpoint + 1, nil
		}
	}

	// Use configured start block
	if l.config.StartBlock > 0 {
		return l.config.StartBlock, nil
	}

	// Default to block 1
	return 1, nil
}

// processAvailableBlocks processes all blocks from currentBlock up to (latest - confirmations).
func (l *Listener) processAvailableBlocks(ctx context.Context, currentBlock uint64, handler BlockHandler) (uint64, error) {
	// Get latest block number
	latestBlock, err := l.retryGetLatest(ctx)
	if err != nil {
		return currentBlock, fmt.Errorf("failed to get latest block: %w", err)
	}

	// Calculate the highest block we should process (accounting for confirmations)
	targetBlock := latestBlock
	if l.config.Confirmations > 0 {
		if latestBlock > l.config.Confirmations {
			targetBlock = latestBlock - l.config.Confirmations
		} else {
			// Not enough blocks yet
			return currentBlock, nil
		}
	}

	// Process blocks sequentially
	for blockNum := currentBlock; blockNum <= targetBlock; blockNum++ {
		select {
		case <-ctx.Done():
			return currentBlock, ctx.Err()
		default:
		}

		// Fetch and process block with retries
		if err := l.processBlock(ctx, blockNum, handler); err != nil {
			return currentBlock, fmt.Errorf("failed to process block %d: %w", blockNum, err)
		}

		// Update checkpoint
		if l.config.CheckpointStore != nil {
			if err := l.config.CheckpointStore.SaveCheckpoint(ctx, blockNum); err != nil {
				return currentBlock, fmt.Errorf("failed to save checkpoint for block %d: %w", blockNum, err)
			}
		}

		currentBlock = blockNum + 1
	}

	return currentBlock, nil
}

// processBlock fetches and processes a single block with retry logic.
func (l *Listener) processBlock(ctx context.Context, blockNum uint64, handler BlockHandler) error {
	block, err := l.retryGetBlock(ctx, blockNum)
	if err != nil {
		return fmt.Errorf("failed to fetch block: %w", err)
	}

	// Call handler with retries
	err = l.retryHandler(ctx, block, handler)
	return err
}

// retryGetBlock fetches a block with retry logic.
func (l *Listener) retryGetBlock(ctx context.Context, blockNum uint64) (*Block, error) {
	var block *Block
	var err error

	backoff := l.config.RetryBackoff

	for attempt := 0; attempt <= l.config.RetryAttempts; attempt++ {
		block, err = l.source.GetBlock(ctx, blockNum)
		if err == nil {
			return block, nil
		}

		// Check if context was cancelled
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Last attempt, don't wait
		if attempt == l.config.RetryAttempts {
			break
		}

		// Wait with exponential backoff
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return nil, err
}

// retryHandler executes a handler with retry logic.
func (l *Listener) retryHandler(ctx context.Context, block *Block, handler BlockHandler) error {
	var err error

	backoff := l.config.RetryBackoff

	for attempt := 0; attempt <= l.config.RetryAttempts; attempt++ {
		err = handler(ctx, block)
		if err == nil {
			return nil
		}

		// Check if context was cancelled
		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Last attempt, don't wait
		if attempt == l.config.RetryAttempts {
			break
		}

		// Wait with exponential backoff
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return err
}

// retryGetLatest fetches the latest block number with retry logic.
func (l *Listener) retryGetLatest(ctx context.Context) (uint64, error) {
	var latest uint64
	var err error

	backoff := l.config.RetryBackoff

	for attempt := 0; attempt <= l.config.RetryAttempts; attempt++ {
		latest, err = l.source.GetLatestBlockNumber(ctx)
		if err == nil {
			return latest, nil
		}

		// Check if context was cancelled
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}

		// Last attempt, don't wait
		if attempt == l.config.RetryAttempts {
			break
		}

		// Wait with exponential backoff
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return 0, err
}

// EventKey generates an idempotency key for a block.
// This can be used by handlers to implement idempotent processing.
func EventKey(block *Block) string {
	return fmt.Sprintf("%d:%s", block.Number, block.Hash)
}
