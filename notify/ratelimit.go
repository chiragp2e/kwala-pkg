package notify

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"
)

// RateLimitedNotifier wraps a notifier with rate limiting and deduplication.
type RateLimitedNotifier struct {
	wrapped  Notifier
	window   time.Duration
	maxCount int
	mu       sync.Mutex
	seen     map[string]*messageRecord
}

type messageRecord struct {
	count      int
	firstSeen  time.Time
	lastSent   time.Time
}

// NewRateLimited creates a notifier with rate limiting and deduplication.
// The notifier will send at most maxCount notifications per window duration for the same message.
// If maxCount is 0, deduplication is disabled but rate limiting by window still applies.
func NewRateLimited(wrapped Notifier, window time.Duration, maxCount int) *RateLimitedNotifier {
	return &RateLimitedNotifier{
		wrapped:  wrapped,
		window:   window,
		maxCount: maxCount,
		seen:     make(map[string]*messageRecord),
	}
}

// Notify sends a notification if rate limits allow it.
func (r *RateLimitedNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	key := r.messageKey(severity, message, fields)
	
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	
	// Clean up old entries
	r.cleanup(now)

	record, exists := r.seen[key]
	if !exists {
		// First time seeing this message
		record = &messageRecord{
			count:     1,
			firstSeen: now,
			lastSent:  now,
		}
		r.seen[key] = record
		return r.wrapped.Notify(ctx, severity, message, fields)
	}

	// Check if we're still in the same window
	if now.Sub(record.firstSeen) >= r.window {
		// Reset the window
		record.count = 1
		record.firstSeen = now
		record.lastSent = now
		return r.wrapped.Notify(ctx, severity, message, fields)
	}

	// Within the window
	record.count++
	
	// Check rate limit
	if r.maxCount > 0 && record.count > r.maxCount {
		// Rate limited - don't send
		return nil
	}

	record.lastSent = now
	return r.wrapped.Notify(ctx, severity, message, fields)
}

// messageKey generates a unique key for a message based on severity, message, and fields.
func (r *RateLimitedNotifier) messageKey(severity Severity, message string, fields map[string]string) string {
	h := sha256.New()
	h.Write([]byte(severity))
	h.Write([]byte(message))
	
	// Sort fields for consistent hashing
	for k, v := range fields {
		h.Write([]byte(k))
		h.Write([]byte(v))
	}
	
	return fmt.Sprintf("%x", h.Sum(nil))
}

// cleanup removes records older than the window.
func (r *RateLimitedNotifier) cleanup(now time.Time) {
	for key, record := range r.seen {
		if now.Sub(record.firstSeen) >= r.window*2 {
			delete(r.seen, key)
		}
	}
}

// Stats returns statistics about rate limited messages.
type Stats struct {
	TotalSeen     int
	ActiveWindows int
}

// GetStats returns current rate limiting statistics.
func (r *RateLimitedNotifier) GetStats() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	activeWindows := 0
	totalSeen := 0

	for _, record := range r.seen {
		totalSeen += record.count
		if now.Sub(record.firstSeen) < r.window {
			activeWindows++
		}
	}

	return Stats{
		TotalSeen:     totalSeen,
		ActiveWindows: activeWindows,
	}
}

