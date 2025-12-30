// Package notify provides notification channels with support for Slack and Microsoft Teams.
//
// The Notifier interface supports sending messages with severity levels to various channels.
// Built-in implementations include Slack incoming webhooks and Microsoft Teams workflows.
//
// Rate limiting and deduplication are supported via the RateLimited wrapper to prevent
// notification spam.
//
// Example usage:
//
//	slack := notify.NewSlack("https://hooks.slack.com/services/YOUR/WEBHOOK/URL")
//	teams := notify.NewTeams("https://prod-xx.workflow.office.com/workflows/YOUR/WEBHOOK")
//
//	// Add rate limiting
//	limited := notify.NewRateLimited(slack, 5*time.Minute, 3)
//
//	limited.Notify(ctx, notify.SeverityError, "Service is down", map[string]string{
//	    "service": "api",
//	    "region": "us-east-1",
//	})
package notify

