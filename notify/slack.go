package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// SlackNotifier sends notifications to Slack via incoming webhooks.
type SlackNotifier struct {
	webhookURL string
	client     *http.Client
}

// NewSlack creates a new Slack notifier with the given webhook URL.
func NewSlack(webhookURL string) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewSlackWithClient creates a new Slack notifier with a custom HTTP client.
func NewSlackWithClient(webhookURL string, client *http.Client) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		client:     client,
	}
}

// slackMessage represents a Slack incoming webhook message.
type slackMessage struct {
	Text        string            `json:"text,omitempty"`
	Attachments []slackAttachment `json:"attachments,omitempty"`
}

type slackAttachment struct {
	Color  string       `json:"color,omitempty"`
	Text   string       `json:"text,omitempty"`
	Fields []slackField `json:"fields,omitempty"`
}

type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// Notify sends a notification to Slack.
func (s *SlackNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	color := s.severityColor(severity)

	var slackFields []slackField
	for k, v := range fields {
		slackFields = append(slackFields, slackField{
			Title: k,
			Value: v,
			Short: true,
		})
	}

	msg := slackMessage{
		Attachments: []slackAttachment{
			{
				Color:  color,
				Text:   message,
				Fields: slackFields,
			},
		},
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create Slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Slack notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack API returned status %d", resp.StatusCode)
	}

	return nil
}

func (s *SlackNotifier) severityColor(severity Severity) string {
	switch severity {
	case SeverityInfo:
		return "good"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "danger"
	default:
		return "#808080"
	}
}

// FormatMessage formats a message with fields for plain text display.
func FormatMessage(message string, fields map[string]string) string {
	if len(fields) == 0 {
		return message
	}

	var parts []string
	parts = append(parts, message)
	for k, v := range fields {
		parts = append(parts, fmt.Sprintf("%s: %s", k, v))
	}
	return strings.Join(parts, "\n")
}
