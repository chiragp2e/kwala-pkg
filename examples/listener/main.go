package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chiragp2e/kwala-pkg/errs"
	"github.com/chiragp2e/kwala-pkg/kalp"
	"github.com/chiragp2e/kwala-pkg/logx"
	"github.com/chiragp2e/kwala-pkg/notify"
)

func main() {
	// Create logger
	logger := logx.New(os.Stdout, logx.LevelInfo)
	logger.Info("Starting Kalp Chain listener example")

	// Setup notification channels
	// Note: Replace with your actual webhook URLs
	slackURL := os.Getenv("SLACK_WEBHOOK_URL")
	teamsURL := os.Getenv("TEAMS_WEBHOOK_URL")

	var notifiers []notify.Notifier
	if slackURL != "" {
		slack := notify.NewSlack(slackURL)
		// Add rate limiting: max 3 notifications per 5 minutes for same message
		rateLimited := notify.NewRateLimited(slack, 5*time.Minute, 3)
		notifiers = append(notifiers, rateLimited)
		logger.Info("Slack notifications enabled")
	}

	if teamsURL != "" {
		teams := notify.NewTeams(teamsURL)
		rateLimited := notify.NewRateLimited(teams, 5*time.Minute, 3)
		notifiers = append(notifiers, rateLimited)
		logger.Info("Teams notifications enabled")
	}

	var notifier notify.Notifier
	if len(notifiers) > 0 {
		notifier = notify.NewMultiNotifier(notifiers...)
	}

	// Create HTTP block source
	// Note: Configure with your actual API endpoints
	blockEndpoint := os.Getenv("KALP_BLOCK_ENDPOINT")
	if blockEndpoint == "" {
		blockEndpoint = "http://localhost:8545/block/{block}" // Example endpoint
	}

	latestEndpoint := os.Getenv("KALP_LATEST_ENDPOINT")
	if latestEndpoint == "" {
		latestEndpoint = "http://localhost:8545/block/latest" // Example endpoint
	}

	source := kalp.NewHTTPSource(kalp.HTTPSourceConfig{
		BlockEndpoint:  blockEndpoint,
		LatestEndpoint: latestEndpoint,
		Headers: map[string]string{
			"Content-Type": "application/json",
			// Add authentication headers if needed
			// "Authorization": "Bearer " + os.Getenv("API_TOKEN"),
		},
		Timeout: 30 * time.Second,
	})

	// Create checkpoint store (in-memory for this example)
	// For production, implement a persistent store (database, file, etc.)
	checkpointStore := kalp.NewMemoryCheckpointStore()

	// Create listener
	listener := kalp.NewListener(source, kalp.Config{
		StartBlock:      1,               // Start from block 1 (or use 0 to resume from checkpoint)
		Confirmations:   3,               // Wait for 3 confirmations
		PollInterval:    5 * time.Second, // Poll every 5 seconds
		RetryAttempts:   3,               // Retry up to 3 times on errors
		RetryBackoff:    time.Second,     // Start with 1 second backoff
		CheckpointStore: checkpointStore,
	})

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info("Shutdown signal received, stopping listener...")
		cancel()
	}()

	// Track processed blocks for idempotency (simple in-memory set)
	processedBlocks := make(map[string]bool)

	// Start listening to blocks
	logger.Info("Starting block listener")
	if notifier != nil {
		notifier.Notify(ctx, notify.SeverityInfo, "Block listener started", map[string]string{
			"start_block": "1",
		})
	}

	err := listener.Listen(ctx, func(ctx context.Context, block *kalp.Block) error {
		// Generate idempotency key
		eventKey := kalp.EventKey(block)

		// Check if already processed (idempotency)
		if processedBlocks[eventKey] {
			logger.Info("Block already processed, skipping",
				logx.Uint64("block", block.Number),
				logx.String("hash", block.Hash),
			)
			return nil
		}

		// Process the block
		logger.Info("Processing block",
			logx.Uint64("block", block.Number),
			logx.String("hash", block.Hash),
			logx.Int64("timestamp", block.Timestamp),
			logx.Int("transactions", len(block.Transactions)),
		)

		// Example: Process transactions
		for i, tx := range block.Transactions {
			logger.Debug("Transaction",
				logx.Int("index", i),
				logx.String("hash", tx.Hash),
				logx.String("from", tx.From),
				logx.String("to", tx.To),
			)

			// Add your business logic here
			// e.g., check for specific events, update database, etc.
		}

		// Simulate some processing
		time.Sleep(100 * time.Millisecond)

		// Mark as processed
		processedBlocks[eventKey] = true

		// Send notification every 10 blocks
		if block.Number%10 == 0 && notifier != nil {
			notifier.Notify(ctx, notify.SeverityInfo, "Checkpoint reached", map[string]string{
				"block":        fmt.Sprintf("%d", block.Number),
				"transactions": fmt.Sprintf("%d", len(block.Transactions)),
			})
		}

		return nil
	})

	// Handle errors
	if err != nil && err != context.Canceled {
		logger.Error("Listener stopped with error", logx.Err(err))

		// Wrap error with context
		wrappedErr := errs.Wrap(err, errs.CodeInternal, "block listener failed").
			WithField("last_checkpoint", "check logs")

		// Send error notification
		if notifier != nil {
			notifier.Notify(context.Background(), notify.SeverityError, "Listener error", map[string]string{
				"error": wrappedErr.Error(),
				"code":  errs.GetCode(wrappedErr),
			})
		}

		os.Exit(1)
	}

	logger.Info("Listener stopped gracefully")
	if notifier != nil {
		notifier.Notify(context.Background(), notify.SeverityWarning, "Block listener stopped", nil)
	}
}
