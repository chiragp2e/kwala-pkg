# Kalp Chain Listener Example

This example demonstrates how to use the `kwala-pkg` module to build a production-ready blockchain block listener with notifications.

## Features Demonstrated

- **Block Listening**: Sequential processing of blocks with configurable confirmations
- **Checkpointing**: Automatic state persistence for resuming from last processed block
- **Retry Logic**: Exponential backoff retry on transient errors
- **Notifications**: Slack and Microsoft Teams integration with rate limiting
- **Structured Logging**: JSON-formatted logs with contextual fields
- **Error Handling**: Typed errors with wrapping and context
- **Graceful Shutdown**: Proper cleanup on SIGINT/SIGTERM
- **Idempotency**: Example pattern for at-least-once processing

## Configuration

Set these environment variables before running:

```bash
# Kalp Chain API endpoints
export KALP_BLOCK_ENDPOINT="http://your-api.com/blocks/{block}"
export KALP_LATEST_ENDPOINT="http://your-api.com/blocks/latest"

# Notification webhooks (optional)
export SLACK_WEBHOOK_URL="https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
export TEAMS_WEBHOOK_URL="https://prod-xx.workflow.office.com/workflows/YOUR/WEBHOOK"
```

## Running

```bash
cd examples/listener
go run main.go
```

## Expected Output

```json
{"timestamp":"2024-01-15T10:30:00Z","level":"INFO","message":"Starting Kalp Chain listener example"}
{"timestamp":"2024-01-15T10:30:00Z","level":"INFO","message":"Slack notifications enabled"}
{"timestamp":"2024-01-15T10:30:00Z","level":"INFO","message":"Starting block listener"}
{"timestamp":"2024-01-15T10:30:05Z","level":"INFO","message":"Processing block","block":1,"hash":"0xabc123...","timestamp":1705315800,"transactions":5}
{"timestamp":"2024-01-15T10:30:05Z","level":"INFO","message":"Processing block","block":2,"hash":"0xdef456...","timestamp":1705315805,"transactions":3}
...
```

## Customization

### Persistent Checkpoint Store

For production, implement a persistent `CheckpointStore`:

```go
type FileCheckpointStore struct {
    path string
}

func (f *FileCheckpointStore) GetCheckpoint(ctx context.Context) (uint64, error) {
    data, err := os.ReadFile(f.path)
    if err != nil {
        if os.IsNotExist(err) {
            return 0, nil
        }
        return 0, err
    }
    var checkpoint uint64
    _, err = fmt.Sscanf(string(data), "%d", &checkpoint)
    return checkpoint, err
}

func (f *FileCheckpointStore) SaveCheckpoint(ctx context.Context, blockNumber uint64) error {
    return os.WriteFile(f.path, []byte(fmt.Sprintf("%d", blockNumber)), 0644)
}
```

### Custom Block Source

Implement the `BlockSource` interface for other data sources:

```go
type MyCustomSource struct {
    // your fields
}

func (m *MyCustomSource) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
    // your implementation
}

func (m *MyCustomSource) GetBlock(ctx context.Context, blockNumber uint64) (*kalp.Block, error) {
    // your implementation
}
```

### Processing Logic

Add your business logic in the block handler:

```go
err := listener.Listen(ctx, func(ctx context.Context, block *kalp.Block) error {
    // Filter transactions by criteria
    for _, tx := range block.Transactions {
        if tx.To == "0xYourAddress" {
            // Handle specific transaction
        }
    }
    
    // Update database
    // Send events
    // etc.
    
    return nil
})
```

## Error Handling

The example demonstrates proper error handling:

1. **Transient Errors**: Automatically retried with exponential backoff
2. **Permanent Errors**: Logged and notified, then exit
3. **Context Cancellation**: Graceful shutdown on SIGINT/SIGTERM

## Idempotency

The example uses an in-memory map for idempotency. For production:

```go
// Use Redis, database, or distributed cache
func isProcessed(eventKey string) bool {
    // Check if block was already processed
}

func markProcessed(eventKey string) error {
    // Mark block as processed
}
```

## Monitoring

The listener sends notifications for:

- Startup/shutdown events
- Checkpoint milestones (every 10 blocks)
- Errors and failures
- Rate-limited to avoid spam (max 3 per 5 minutes per message)

## Production Considerations

1. **Checkpoint Store**: Use persistent storage (database, Redis, etc.)
2. **Idempotency**: Use distributed cache for idempotency checks
3. **Monitoring**: Add metrics (Prometheus, DataDog, etc.)
4. **Alerting**: Configure Slack/Teams webhooks for critical errors
5. **Logging**: Send logs to centralized logging system
6. **Deployment**: Run as a systemd service or Kubernetes deployment
7. **Health Checks**: Add HTTP health endpoint for liveness/readiness probes

