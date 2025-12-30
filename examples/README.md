# Examples

This directory contains working examples demonstrating how to use `kwala-pkg`.

## Available Examples

### [listener/](./listener/)

A complete blockchain block listener example demonstrating:

- Block processing with sequential ordering
- Checkpoint persistence for resuming
- Retry logic with exponential backoff
- Slack and Microsoft Teams notifications
- Rate limiting to prevent notification spam
- Graceful shutdown handling
- Idempotency pattern for at-least-once processing
- Structured logging
- Error handling with typed errors

**Use Cases:**
- Blockchain event monitoring
- Transaction indexing
- Smart contract event processing
- Block data extraction
- Real-time blockchain analytics

## Running Examples

Each example includes its own README with specific instructions.

General pattern:

```bash
cd examples/listener
go run main.go
```

## Environment Variables

Most examples use environment variables for configuration. Check each example's README for specific variables needed.

Common variables:

```bash
# Blockchain API
export KALP_BLOCK_ENDPOINT="http://your-api.com/blocks/{block}"
export KALP_LATEST_ENDPOINT="http://your-api.com/blocks/latest"

# Notifications (optional)
export SLACK_WEBHOOK_URL="https://hooks.slack.com/services/..."
export TEAMS_WEBHOOK_URL="https://prod-xx.workflow.office.com/..."

# Logging
export LOG_LEVEL="info"  # debug, info, warn, error
```

## Testing Examples Locally

If you don't have a blockchain API available, you can create a mock HTTP server:

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
)

func main() {
    // Mock latest endpoint
    http.HandleFunc("/block/latest", func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(map[string]any{
            "number": 100,
            "hash":   "0xlatest",
        })
    })

    // Mock block endpoint
    http.HandleFunc("/block/", func(w http.ResponseWriter, r *http.Request) {
        blockNum := r.URL.Path[len("/block/"):]
        num, _ := strconv.Atoi(blockNum)
        
        json.NewEncoder(w).Encode(map[string]any{
            "number":    num,
            "hash":      fmt.Sprintf("0xblock%d", num),
            "timestamp": 1705315800 + int64(num)*15,
            "transactions": []map[string]any{
                {
                    "hash": fmt.Sprintf("0xtx%d-1", num),
                    "from": "0xaddr1",
                    "to":   "0xaddr2",
                },
            },
        })
    })

    fmt.Println("Mock server listening on :8545")
    http.ListenAndServe(":8545", nil)
}
```

Then set:
```bash
export KALP_BLOCK_ENDPOINT="http://localhost:8545/block/{block}"
export KALP_LATEST_ENDPOINT="http://localhost:8545/block/latest"
```

## Integration with Your Application

These examples are designed as starting points. To integrate into your application:

1. **Copy the relevant code** from the example into your project
2. **Adapt the configuration** to your needs
3. **Implement persistent storage** for checkpoints (database, Redis, etc.)
4. **Add your business logic** in the block handler
5. **Implement proper idempotency** using distributed cache/database
6. **Add monitoring and metrics** (Prometheus, DataDog, etc.)
7. **Set up proper error alerting**

## Best Practices

### Production Checklist

- [ ] Use persistent checkpoint store (database, Redis)
- [ ] Implement distributed idempotency checks
- [ ] Add comprehensive logging
- [ ] Set up error monitoring and alerting
- [ ] Add health check endpoints
- [ ] Configure graceful shutdown
- [ ] Add Prometheus metrics
- [ ] Set up log aggregation (ELK, Loki, etc.)
- [ ] Implement circuit breakers for external APIs
- [ ] Add rate limiting for API calls
- [ ] Configure proper retry strategies
- [ ] Set up backup and disaster recovery

### Error Handling

```go
err := listener.Listen(ctx, func(ctx context.Context, block *kalp.Block) error {
    // Return error for transient failures (will retry)
    if isTransientError(err) {
        return err
    }
    
    // Log and skip for permanent errors (won't retry)
    if isPermanentError(err) {
        logger.Error("Permanent error, skipping block", 
            logx.Uint64("block", block.Number),
            logx.Err(err),
        )
        return nil // Don't return error to avoid retry
    }
    
    return nil
})
```

### Idempotency

```go
// Use a distributed cache or database for production
type IdempotencyChecker interface {
    IsProcessed(ctx context.Context, key string) (bool, error)
    MarkProcessed(ctx context.Context, key string) error
}

func processBlock(ctx context.Context, block *kalp.Block, checker IdempotencyChecker) error {
    key := kalp.EventKey(block)
    
    processed, err := checker.IsProcessed(ctx, key)
    if err != nil {
        return err
    }
    if processed {
        return nil
    }
    
    // Process block
    if err := doProcessing(block); err != nil {
        return err
    }
    
    // Mark as processed
    return checker.MarkProcessed(ctx, key)
}
```

## Additional Resources

- [Main README](../README.md) - Package documentation
- [GoDoc](https://pkg.go.dev/kwala-pkg) - API reference
- Package-specific documentation:
  - [`logx` package](../logx/doc.go)
  - [`errs` package](../errs/doc.go)
  - [`notify` package](../notify/doc.go)
  - [`kalp` package](../kalp/doc.go)

