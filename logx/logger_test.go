package logx

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLogger_Levels(t *testing.T) {
	tests := []struct {
		name      string
		minLevel  Level
		logLevel  Level
		shouldLog bool
	}{
		{"debug logs at debug level", LevelDebug, LevelDebug, true},
		{"info logs at debug level", LevelDebug, LevelInfo, true},
		{"debug does not log at info level", LevelInfo, LevelDebug, false},
		{"info logs at info level", LevelInfo, LevelInfo, true},
		{"warn logs at info level", LevelInfo, LevelWarn, true},
		{"error logs at warn level", LevelWarn, LevelError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := New(&buf, tt.minLevel)

			msg := "test message"
			switch tt.logLevel {
			case LevelDebug:
				logger.Debug(msg)
			case LevelInfo:
				logger.Info(msg)
			case LevelWarn:
				logger.Warn(msg)
			case LevelError:
				logger.Error(msg)
			}

			output := buf.String()
			if tt.shouldLog && output == "" {
				t.Errorf("expected log output but got none")
			}
			if !tt.shouldLog && output != "" {
				t.Errorf("expected no log output but got: %s", output)
			}
		})
	}
}

func TestLogger_Fields(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, LevelInfo)

	logger.Info("test message",
		String("string_field", "value"),
		Int("int_field", 42),
		Bool("bool_field", true),
	)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log entry: %v", err)
	}

	if entry["message"] != "test message" {
		t.Errorf("message = %v, want %v", entry["message"], "test message")
	}
	if entry["level"] != "INFO" {
		t.Errorf("level = %v, want INFO", entry["level"])
	}
	if entry["string_field"] != "value" {
		t.Errorf("string_field = %v, want value", entry["string_field"])
	}
	if entry["int_field"] != float64(42) { // JSON unmarshals numbers as float64
		t.Errorf("int_field = %v, want 42", entry["int_field"])
	}
	if entry["bool_field"] != true {
		t.Errorf("bool_field = %v, want true", entry["bool_field"])
	}
}

func TestLogger_ErrorField(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, LevelError)

	testErr := errors.New("test error")
	logger.Error("error occurred", Err(testErr))

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log entry: %v", err)
	}

	if entry["error"] != "test error" {
		t.Errorf("error = %v, want 'test error'", entry["error"])
	}
}

func TestLogger_With(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, LevelInfo)

	childLogger := logger.With(String("service", "api"), Int("version", 1))
	childLogger.Info("request received", String("path", "/users"))

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log entry: %v", err)
	}

	if entry["service"] != "api" {
		t.Errorf("service = %v, want api", entry["service"])
	}
	if entry["version"] != float64(1) {
		t.Errorf("version = %v, want 1", entry["version"])
	}
	if entry["path"] != "/users" {
		t.Errorf("path = %v, want /users", entry["path"])
	}
}

func TestLogger_WithChaining(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, LevelInfo)

	child1 := logger.With(String("service", "api"))
	child2 := child1.With(String("request_id", "123"))
	child2.Info("processing")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log entry: %v", err)
	}

	if entry["service"] != "api" {
		t.Errorf("service = %v, want api", entry["service"])
	}
	if entry["request_id"] != "123" {
		t.Errorf("request_id = %v, want 123", entry["request_id"])
	}
}

func TestLogger_Concurrency(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, LevelInfo)

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			logger.Info("concurrent log", Int("goroutine", id))
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 10 {
		t.Errorf("expected 10 log lines, got %d", len(lines))
	}
}

func TestNoop(t *testing.T) {
	logger := Noop()
	// Should not panic
	logger.Debug("test")
	logger.Info("test")
	logger.Warn("test")
	logger.Error("test")
	child := logger.With(String("key", "value"))
	child.Info("test")
}

func TestLevel_String(t *testing.T) {
	tests := []struct {
		level Level
		want  string
	}{
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
		{Level(999), "UNKNOWN"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.want {
			t.Errorf("Level(%d).String() = %v, want %v", tt.level, got, tt.want)
		}
	}
}

