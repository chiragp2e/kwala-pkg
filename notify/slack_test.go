package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSlackNotifier(t *testing.T) {
	ctx := context.Background()

	t.Run("successful notification", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify request
			if r.Method != "POST" {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
			}

			// Parse body
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("failed to read body: %v", err)
			}

			var msg slackMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				t.Fatalf("failed to unmarshal slack message: %v", err)
			}

			if len(msg.Attachments) == 0 {
				t.Error("expected attachments")
			}

			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		notifier := NewSlack(server.URL)
		err := notifier.Notify(ctx, SeverityInfo, "test message", map[string]string{
			"key": "value",
		})

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	t.Run("server error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		notifier := NewSlack(server.URL)
		err := notifier.Notify(ctx, SeverityError, "test", nil)

		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("severity colors", func(t *testing.T) {
		notifier := &SlackNotifier{}
		
		tests := []struct {
			severity Severity
			want     string
		}{
			{SeverityInfo, "good"},
			{SeverityWarning, "warning"},
			{SeverityError, "danger"},
			{Severity("unknown"), "#808080"},
		}

		for _, tt := range tests {
			got := notifier.severityColor(tt.severity)
			if got != tt.want {
				t.Errorf("severityColor(%v) = %v, want %v", tt.severity, got, tt.want)
			}
		}
	})

	t.Run("context cancellation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Never respond
			<-r.Context().Done()
		}))
		defer server.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		notifier := NewSlack(server.URL)
		err := notifier.Notify(ctx, SeverityInfo, "test", nil)

		if err == nil {
			t.Error("expected error due to cancelled context, got nil")
		}
	})
}

func TestNewSlackWithClient(t *testing.T) {
	customClient := &http.Client{}
	notifier := NewSlackWithClient("http://example.com", customClient)

	if notifier.client != customClient {
		t.Error("expected custom client to be used")
	}
}

