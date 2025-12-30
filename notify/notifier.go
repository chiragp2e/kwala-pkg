package notify

import "context"

// Severity represents the severity level of a notification.
type Severity string

const (
	// SeverityInfo represents informational notifications.
	SeverityInfo Severity = "info"
	// SeverityWarning represents warning notifications.
	SeverityWarning Severity = "warning"
	// SeverityError represents error notifications.
	SeverityError Severity = "error"
)

// Notifier defines the interface for sending notifications.
type Notifier interface {
	// Notify sends a notification with the given severity, message, and optional fields.
	Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error
}

// MultiNotifier sends notifications to multiple notifiers.
type MultiNotifier struct {
	notifiers []Notifier
}

// NewMultiNotifier creates a notifier that sends to all provided notifiers.
func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{notifiers: notifiers}
}

// Notify sends the notification to all configured notifiers.
// Returns the first error encountered, but attempts all notifiers.
func (m *MultiNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	var firstErr error
	for _, n := range m.notifiers {
		if err := n.Notify(ctx, severity, message, fields); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

