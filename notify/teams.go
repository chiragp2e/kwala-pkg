package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// TeamsNotifier sends notifications to Microsoft Teams via Power Automate webhooks.
type TeamsNotifier struct {
	webhookURL string
	client     *http.Client
}

// NewTeams creates a new Teams notifier with the given webhook URL.
func NewTeams(webhookURL string) *TeamsNotifier {
	return &TeamsNotifier{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// NewTeamsWithClient creates a new Teams notifier with a custom HTTP client.
func NewTeamsWithClient(webhookURL string, client *http.Client) *TeamsNotifier {
	return &TeamsNotifier{
		webhookURL: webhookURL,
		client:     client,
	}
}

// teamsMessage represents a Microsoft Teams message card.
// Using MessageCard format for Workflows/Power Automate.
type teamsMessage struct {
	Type       string        `json:"@type"`
	Context    string        `json:"@context"`
	Summary    string        `json:"summary"`
	ThemeColor string        `json:"themeColor"`
	Title      string        `json:"title"`
	Sections   []teamsSection `json:"sections"`
}

type teamsSection struct {
	ActivityTitle string      `json:"activityTitle,omitempty"`
	Facts         []teamsFact `json:"facts,omitempty"`
}

type teamsFact struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Notify sends a notification to Microsoft Teams.
func (t *TeamsNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	color := t.severityColor(severity)
	
	var facts []teamsFact
	for k, v := range fields {
		facts = append(facts, teamsFact{
			Name:  k,
			Value: v,
		})
	}

	msg := teamsMessage{
		Type:       "MessageCard",
		Context:    "https://schema.org/extensions",
		Summary:    message,
		ThemeColor: color,
		Title:      fmt.Sprintf("[%s] Notification", severity),
		Sections: []teamsSection{
			{
				ActivityTitle: message,
				Facts:         facts,
			},
		},
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal Teams message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", t.webhookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create Teams request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send Teams notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("Teams API returned status %d", resp.StatusCode)
	}

	return nil
}

func (t *TeamsNotifier) severityColor(severity Severity) string {
	switch severity {
	case SeverityInfo:
		return "0078D4" // Blue
	case SeverityWarning:
		return "FFA500" // Orange
	case SeverityError:
		return "D13438" // Red
	default:
		return "808080" // Gray
	}
}

