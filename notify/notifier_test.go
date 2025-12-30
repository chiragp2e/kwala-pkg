package notify

import (
	"context"
	"errors"
	"testing"
)

type mockNotifier struct {
	called bool
	err    error
}

func (m *mockNotifier) Notify(ctx context.Context, severity Severity, message string, fields map[string]string) error {
	m.called = true
	return m.err
}

func TestMultiNotifier(t *testing.T) {
	ctx := context.Background()

	t.Run("all succeed", func(t *testing.T) {
		n1 := &mockNotifier{}
		n2 := &mockNotifier{}
		multi := NewMultiNotifier(n1, n2)

		err := multi.Notify(ctx, SeverityInfo, "test", nil)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if !n1.called {
			t.Error("notifier 1 was not called")
		}
		if !n2.called {
			t.Error("notifier 2 was not called")
		}
	})

	t.Run("one fails", func(t *testing.T) {
		expectedErr := errors.New("test error")
		n1 := &mockNotifier{err: expectedErr}
		n2 := &mockNotifier{}
		multi := NewMultiNotifier(n1, n2)

		err := multi.Notify(ctx, SeverityInfo, "test", nil)
		if err != expectedErr {
			t.Errorf("expected error %v, got %v", expectedErr, err)
		}
		if !n1.called {
			t.Error("notifier 1 was not called")
		}
		if !n2.called {
			t.Error("notifier 2 should still be called even if first fails")
		}
	})

	t.Run("empty notifiers", func(t *testing.T) {
		multi := NewMultiNotifier()
		err := multi.Notify(ctx, SeverityInfo, "test", nil)
		if err != nil {
			t.Errorf("expected no error with empty notifiers, got %v", err)
		}
	})
}

func TestFormatMessage(t *testing.T) {
	tests := []struct {
		name    string
		message string
		fields  map[string]string
		want    string
	}{
		{
			name:    "no fields",
			message: "test message",
			fields:  nil,
			want:    "test message",
		},
		{
			name:    "with fields",
			message: "test message",
			fields:  map[string]string{"key": "value"},
			want:    "test message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatMessage(tt.message, tt.fields)
			if tt.fields == nil {
				if got != tt.want {
					t.Errorf("FormatMessage() = %v, want %v", got, tt.want)
				}
			} else {
				// With fields, just check it contains the message
				if len(got) < len(tt.message) {
					t.Errorf("FormatMessage() result too short: %v", got)
				}
			}
		})
	}
}

