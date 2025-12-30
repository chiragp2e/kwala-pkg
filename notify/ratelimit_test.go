package notify

import (
	"context"
	"testing"
	"time"
)

type countingNotifier struct {
	count int
}

func (c *countingNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	c.count++
	return nil
}

func TestRateLimitedNotifier(t *testing.T) {
	ctx := context.Background()

	t.Run("first message always sent", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Minute, 3)

		err := limited.Notify(ctx, SeverityInfo, "test", nil)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if counter.count != 1 {
			t.Errorf("expected 1 call, got %d", counter.count)
		}
	})

	t.Run("duplicate within window rate limited", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 2)

		// Send same message multiple times
		for i := 0; i < 5; i++ {
			limited.Notify(ctx, SeverityInfo, "test", nil)
		}

		// Should only send 2 times (maxCount = 2)
		if counter.count != 2 {
			t.Errorf("expected 2 calls, got %d", counter.count)
		}
	})

	t.Run("different messages not rate limited", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 1)

		limited.Notify(ctx, SeverityInfo, "message1", nil)
		limited.Notify(ctx, SeverityInfo, "message2", nil)
		limited.Notify(ctx, SeverityInfo, "message3", nil)

		// All different messages should be sent
		if counter.count != 3 {
			t.Errorf("expected 3 calls, got %d", counter.count)
		}
	})

	t.Run("window reset allows new messages", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, 50*time.Millisecond, 1)

		// First message
		limited.Notify(ctx, SeverityInfo, "test", nil)
		if counter.count != 1 {
			t.Errorf("expected 1 call after first message, got %d", counter.count)
		}

		// Duplicate within window
		limited.Notify(ctx, SeverityInfo, "test", nil)
		if counter.count != 1 {
			t.Errorf("expected still 1 call (rate limited), got %d", counter.count)
		}

		// Wait for window to expire
		time.Sleep(60 * time.Millisecond)

		// Should be allowed again
		limited.Notify(ctx, SeverityInfo, "test", nil)
		if counter.count != 2 {
			t.Errorf("expected 2 calls after window reset, got %d", counter.count)
		}
	})

	t.Run("different severity creates different key", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 1)

		limited.Notify(ctx, SeverityInfo, "test", nil)
		limited.Notify(ctx, SeverityWarning, "test", nil)
		limited.Notify(ctx, SeverityError, "test", nil)

		// Different severities should all be sent
		if counter.count != 3 {
			t.Errorf("expected 3 calls, got %d", counter.count)
		}
	})

	t.Run("different fields create different key", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 1)

		limited.Notify(ctx, SeverityInfo, "test", map[string]string{"key": "value1"})
		limited.Notify(ctx, SeverityInfo, "test", map[string]string{"key": "value2"})

		// Different fields should create different messages
		if counter.count != 2 {
			t.Errorf("expected 2 calls, got %d", counter.count)
		}
	})

	t.Run("zero maxCount disables count limit", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 0)

		// Send same message multiple times
		for i := 0; i < 5; i++ {
			limited.Notify(ctx, SeverityInfo, "test", nil)
		}

		// With maxCount=0, no rate limiting is applied (all messages sent)
		if counter.count != 5 {
			t.Errorf("expected 5 calls (no rate limit), got %d", counter.count)
		}
	})

	t.Run("GetStats", func(t *testing.T) {
		counter := &countingNotifier{}
		limited := NewRateLimited(counter, time.Second, 5)

		// Send some messages
		limited.Notify(ctx, SeverityInfo, "test1", nil)
		limited.Notify(ctx, SeverityInfo, "test1", nil)
		limited.Notify(ctx, SeverityInfo, "test2", nil)

		stats := limited.GetStats()
		if stats.TotalSeen != 3 {
			t.Errorf("expected TotalSeen=3, got %d", stats.TotalSeen)
		}
		if stats.ActiveWindows != 2 {
			t.Errorf("expected ActiveWindows=2 (test1 and test2), got %d", stats.ActiveWindows)
		}
	})

	t.Run("cleanup old records", func(t *testing.T) {
		counter := &countingNotifier{}
		// Very short window for testing cleanup
		limited := NewRateLimited(counter, 10*time.Millisecond, 1)

		limited.Notify(ctx, SeverityInfo, "test", nil)
		
		// Wait for cleanup (window * 2)
		time.Sleep(25 * time.Millisecond)

		// Trigger cleanup by sending a new message
		limited.Notify(ctx, SeverityInfo, "other", nil)

		// Check that old record was cleaned up
		limited.mu.Lock()
		recordCount := len(limited.seen)
		limited.mu.Unlock()

		if recordCount > 1 {
			t.Errorf("expected cleanup to reduce records, got %d records", recordCount)
		}
	})
}

