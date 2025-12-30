// Package kalp provides a block-based event listener for Kalp Chain with checkpointing.
//
// The listener processes blocks sequentially with at-least-once delivery guarantees,
// context cancellation, retry/backoff, and configurable confirmations.
//
// Block sources are pluggable via the BlockSource interface. The built-in HTTP source
// polls a configurable endpoint for block data.
//
// Example usage:
//
//	// Create HTTP source
//	source := kalp.NewHTTPSource(kalp.HTTPSourceConfig{
//	    BlockEndpoint:  "http://api.example.com/blocks/{block}",
//	    LatestEndpoint: "http://api.example.com/blocks/latest",
//	    Headers: map[string]string{
//	        "Authorization": "Bearer token",
//	    },
//	})
//
//	// Create in-memory checkpoint store
//	store := kalp.NewMemoryCheckpointStore()
//
//	// Create listener
//	listener := kalp.NewListener(source, kalp.Config{
//	    StartBlock:    1000,
//	    Confirmations: 3,
//	    PollInterval:  5 * time.Second,
//	    RetryAttempts: 3,
//	    RetryBackoff:  time.Second,
//	    CheckpointStore: store,
//	})
//
//	// Process blocks
//	err := listener.Listen(ctx, func(ctx context.Context, block *kalp.Block) error {
//	    // Process block
//	    return nil
//	})
package kalp

