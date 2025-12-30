# kwala-pkg

A production-ready Go module providing essential utilities for blockchain and backend services:

- **`logx`**: Structured JSON logging with levels and fields
- **`errs`**: Typed error handling with wrapping and context
- **`notify`**: Notification channels (Slack, Microsoft Teams) with rate limiting
- **`kalp`**: Block-based event listener for Kalp Chain with checkpointing

## Features

### 🎯 Core Principles

- **Minimal Dependencies**: Uses Go standard library; no heavy frameworks
- **Production-Ready**: Battle-tested patterns with proper error handling
- **Well-Documented**: Comprehensive GoDoc and examples
- **Fully Tested**: Extensive unit tests with >90% coverage

### 📦 Packages

#### `logx` - Structured Logging

- JSON-formatted logs
- Leveled logging (Debug, Info, Warn, Error)
- Structured fields
- Thread-safe
- Context-aware

#### `errs` - Typed Errors

- Error codes for classification
- Error wrapping with cause chains
- Structured fields for context
- Compatible with `errors.Is` and `errors.As`
- Helper functions for error inspection

#### `notify` - Notifications

- Slack incoming webhooks
- Microsoft Teams (Power Automate/Workflows)
- Rate limiting and deduplication
- Severity levels (Info, Warning, Error)
- Multi-notifier support

#### `kalp` - Block Listener

- Sequential block processing
- Configurable confirmations
- Automatic checkpointing
- Retry with exponential backoff
- Context cancellation
- Pluggable block sources
- HTTP polling source included
- At-least-once delivery guarantees

## Installation

```bash
go get kwala-pkg
```

## Quick Start

### Structured Logging

```go
import "kwala-pkg/logx"

logger := logx.New(os.Stdout, logx.LevelInfo)
logger.Info("Server started", 
    logx.String("host", "localhost"),
    logx.Int("port", 8080),
)

// Add persistent fields
apiLogger := logger.With(logx.String("service", "api"))
apiLogger.Error("Request failed", logx.Err(err))
```

### Typed Errors

```go
import "kwala-pkg/errs"

// Create typed error
err := errs.New("DATABASE_ERROR", "failed to connect").
    WithField("host", "localhost").
    WithField("port", 5432)

// Wrap errors
wrappedErr := errs.Wrap(err, "SERVICE_ERROR", "service initialization failed")

// Check error codes
if errs.HasCode(err, "DATABASE_ERROR") {
    // Handle database errors
}

// Extract fields
fields := errs.GetFields(wrappedErr)
```

### Notifications

```go
import "kwala-pkg/notify"

// Create notifiers
slack := notify.NewSlack("https://hooks.slack.com/services/YOUR/WEBHOOK")
teams := notify.NewTeams("https://prod-xx.workflow.office.com/workflows/YOUR/WEBHOOK")

// Add rate limiting (max 3 notifications per 5 minutes)
rateLimited := notify.NewRateLimited(slack, 5*time.Minute, 3)

// Send notifications
err := rateLimited.Notify(ctx, notify.SeverityError, 
    "Service is down", 
    map[string]string{
        "service": "api",
        "region": "us-east-1",
    },
)
```

### Block Listener

```go
import "kwala-pkg/kalp"

// Create HTTP block source
source := kalp.NewHTTPSource(kalp.HTTPSourceConfig{
    BlockEndpoint:  "http://api.example.com/blocks/{block}",
    LatestEndpoint: "http://api.example.com/blocks/latest",
    Headers: map[string]string{
        "Authorization": "Bearer YOUR_TOKEN",
    },
})

// Create checkpoint store
checkpoint := kalp.NewMemoryCheckpointStore()

// Create listener
listener := kalp.NewListener(source, kalp.Config{
    StartBlock:      1,
    Confirmations:   3,
    PollInterval:    5 * time.Second,
    RetryAttempts:   3,
    RetryBackoff:    time.Second,
    CheckpointStore: checkpoint,
})

// Start listening
err := listener.Listen(ctx, func(ctx context.Context, block *kalp.Block) error {
    // Generate idempotency key
    key := kalp.EventKey(block)
    
    // Check if already processed
    if alreadyProcessed(key) {
        return nil
    }
    
    // Process block
    log.Printf("Block %d: %d transactions", block.Number, len(block.Transactions))
    
    // Mark as processed
    markProcessed(key)
    
    return nil
})
```

## Configuration

### Logger Configuration

```go
// Console logger with info level
logger := logx.New(os.Stdout, logx.LevelInfo)

// File logger
file, _ := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
logger := logx.New(file, logx.LevelDebug)

// Noop logger (for testing)
logger := logx.Noop()
```

### Notifier Configuration

```go
// Single notifier with rate limiting
notifier := notify.NewRateLimited(
    notify.NewSlack(webhookURL),
    5*time.Minute,  // Window
    3,              // Max count per window
)

// Multiple notifiers
multi := notify.NewMultiNotifier(
    notify.NewSlack(slackURL),
    notify.NewTeams(teamsURL),
)
```

### Listener Configuration

```go
config := kalp.Config{
    // Start from block 1000 (or 0 to resume from checkpoint)
    StartBlock: 1000,
    
    // Wait for 3 confirmations before processing
    Confirmations: 3,
    
    // Poll for new blocks every 5 seconds
    PollInterval: 5 * time.Second,
    
    // Retry up to 3 times on transient errors
    RetryAttempts: 3,
    
    // Start with 1s backoff, doubles on each retry (exponential)
    RetryBackoff: time.Second,
    
    // Checkpoint store for persistence
    CheckpointStore: kalp.NewMemoryCheckpointStore(),
}
```

### HTTP Source Configuration

```go
source := kalp.NewHTTPSource(kalp.HTTPSourceConfig{
    // Endpoint template for fetching blocks
    // {block} is replaced with actual block number
    BlockEndpoint: "https://api.example.com/blocks/{block}",
    
    // Endpoint for fetching latest block number
    LatestEndpoint: "https://api.example.com/blocks/latest",
    
    // Custom headers (authentication, content-type, etc.)
    Headers: map[string]string{
        "Authorization": "Bearer YOUR_TOKEN",
        "Content-Type":  "application/json",
    },
    
    // Request timeout (default: 30s)
    Timeout: 30 * time.Second,
})
```

## API Response Format

The HTTP block source expects JSON responses in the following format:

### Latest Block Endpoint

Response should include one of these fields for block number:
- `number`, `block_number`, `blockNumber`
- `height`, `block_height`, `blockHeight`

Example:
```json
{
  "number": 12345,
  "hash": "0xabc123..."
}
```

### Block Endpoint

Response should include:
- Block number (same fields as above)
- Optional: `hash`, `block_hash`, or `blockHash`
- Optional: `timestamp` (Unix seconds)
- Optional: `transactions` or `txs` (array)

Example:
```json
{
  "number": 12345,
  "hash": "0xabc123...",
  "timestamp": 1705315800,
  "transactions": [
    {
      "hash": "0xtx1...",
      "from": "0xaddr1...",
      "to": "0xaddr2...",
      "value": "1000000000000000000"
    }
  ]
}
```

The source is flexible and will extract data from various common field names.

## Examples

See the [`examples/`](./examples/) directory for complete working examples:

- **[listener/](./examples/listener/)**: Full-featured blockchain listener with Slack/Teams notifications

## Testing

Run all tests:

```bash
go test ./... -v
```

Run tests with coverage:

```bash
go test ./... -cover
```

## Project Structure

```
kwala-pkg/
├── logx/              # Structured logging
│   ├── logger.go
│   ├── logger_test.go
│   └── doc.go
├── errs/              # Typed errors
│   ├── errors.go
│   ├── errors_test.go
│   └── doc.go
├── notify/            # Notifications
│   ├── notifier.go
│   ├── slack.go
│   ├── teams.go
│   ├── ratelimit.go
│   ├── *_test.go
│   └── doc.go
├── kalp/              # Block listener
│   ├── listener.go
│   ├── source.go
│   ├── http_source.go
│   ├── checkpoint.go
│   ├── *_test.go
│   └── doc.go
├── examples/          # Usage examples
│   └── listener/
├── go.mod
└── README.md
```

## Production Deployment

### Checkpoint Persistence

For production, implement a persistent `CheckpointStore`:

```go
type DatabaseCheckpointStore struct {
    db *sql.DB
}

func (d *DatabaseCheckpointStore) GetCheckpoint(ctx context.Context) (uint64, error) {
    var checkpoint uint64
    err := d.db.QueryRowContext(ctx, 
        "SELECT block_number FROM checkpoints WHERE id = 1",
    ).Scan(&checkpoint)
    if err == sql.ErrNoRows {
        return 0, nil
    }
    return checkpoint, err
}

func (d *DatabaseCheckpointStore) SaveCheckpoint(ctx context.Context, blockNumber uint64) error {
    _, err := d.db.ExecContext(ctx,
        "INSERT INTO checkpoints (id, block_number) VALUES (1, $1) ON CONFLICT (id) DO UPDATE SET block_number = $1",
        blockNumber,
    )
    return err
}
```

### Idempotency

Implement distributed idempotency checking:

```go
func processBlock(ctx context.Context, block *kalp.Block) error {
    key := kalp.EventKey(block)
    
    // Check Redis or database
    processed, err := redis.Exists(ctx, "processed:"+key).Result()
    if err != nil {
        return err
    }
    if processed {
        return nil // Already processed
    }
    
    // Process block
    // ...
    
    // Mark as processed (with TTL)
    redis.Set(ctx, "processed:"+key, "1", 7*24*time.Hour)
    return nil
}
```

### Graceful Shutdown

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

go func() {
    <-sigChan
    log.Println("Shutting down...")
    cancel()
}()

listener.Listen(ctx, handler)
```

### Monitoring

```go
// Add Prometheus metrics
var (
    blocksProcessed = promauto.NewCounter(prometheus.CounterOpts{
        Name: "blocks_processed_total",
        Help: "Total number of blocks processed",
    })
    
    processingDuration = promauto.NewHistogram(prometheus.HistogramOpts{
        Name: "block_processing_duration_seconds",
        Help: "Block processing duration in seconds",
    })
)

handler := func(ctx context.Context, block *kalp.Block) error {
    timer := prometheus.NewTimer(processingDuration)
    defer timer.ObserveDuration()
    
    // Process block
    // ...
    
    blocksProcessed.Inc()
    return nil
}
```

## Requirements

- Go 1.22 or higher
- No external dependencies (uses only Go standard library)

## License

This is a proprietary module for internal use.

## Contributing

For internal contributors:

1. Write tests for new features
2. Ensure all tests pass: `go test ./...`
3. Follow Go best practices and conventions
4. Update documentation and examples
5. Add GoDoc comments for public APIs

## Support

For issues or questions, please contact the development team.

