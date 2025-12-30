package errs

import (
	"errors"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	err := New("TEST_ERROR", "test message")

	if err.Code != "TEST_ERROR" {
		t.Errorf("Code = %v, want TEST_ERROR", err.Code)
	}
	if err.Message != "test message" {
		t.Errorf("Message = %v, want 'test message'", err.Message)
	}
	if err.Cause != nil {
		t.Errorf("Cause = %v, want nil", err.Cause)
	}
	if err.Fields == nil {
		t.Error("Fields should be initialized")
	}
}

func TestWrap(t *testing.T) {
	cause := errors.New("underlying error")
	err := Wrap(cause, "WRAPPER_ERROR", "wrapped error")

	if err.Code != "WRAPPER_ERROR" {
		t.Errorf("Code = %v, want WRAPPER_ERROR", err.Code)
	}
	if err.Cause != cause {
		t.Errorf("Cause = %v, want %v", err.Cause, cause)
	}
}

func TestError_WithField(t *testing.T) {
	err := New("TEST_ERROR", "test").
		WithField("key1", "value1").
		WithField("key2", 42)

	if err.Fields["key1"] != "value1" {
		t.Errorf("Fields[key1] = %v, want value1", err.Fields["key1"])
	}
	if err.Fields["key2"] != 42 {
		t.Errorf("Fields[key2] = %v, want 42", err.Fields["key2"])
	}
}

func TestError_WithFields(t *testing.T) {
	fields := map[string]any{
		"key1": "value1",
		"key2": 42,
		"key3": true,
	}
	err := New("TEST_ERROR", "test").WithFields(fields)

	for k, v := range fields {
		if err.Fields[k] != v {
			t.Errorf("Fields[%s] = %v, want %v", k, err.Fields[k], v)
		}
	}
}

func TestError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *Error
		contains []string
	}{
		{
			name: "simple error",
			err:  New("TEST_ERROR", "test message"),
			contains: []string{
				"[TEST_ERROR]",
				"test message",
			},
		},
		{
			name: "error with field",
			err:  New("TEST_ERROR", "test").WithField("key", "value"),
			contains: []string{
				"[TEST_ERROR]",
				"test",
				"key=value",
			},
		},
		{
			name: "error with cause",
			err:  Wrap(errors.New("cause"), "TEST_ERROR", "test"),
			contains: []string{
				"[TEST_ERROR]",
				"test",
				"cause",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errStr := tt.err.Error()
			for _, substr := range tt.contains {
				if !strings.Contains(errStr, substr) {
					t.Errorf("Error() = %q, should contain %q", errStr, substr)
				}
			}
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	cause := errors.New("underlying")
	err := Wrap(cause, "TEST_ERROR", "test")

	unwrapped := errors.Unwrap(err)
	if unwrapped != cause {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, cause)
	}
}

func TestError_Is(t *testing.T) {
	err1 := New("TEST_ERROR", "test1")
	err2 := New("TEST_ERROR", "test2")
	err3 := New("OTHER_ERROR", "test3")

	if !errors.Is(err1, err2) {
		t.Error("errors with same code should match with Is()")
	}
	if errors.Is(err1, err3) {
		t.Error("errors with different codes should not match with Is()")
	}
}

func TestHasCode(t *testing.T) {
	cause := New("CAUSE_ERROR", "cause")
	wrapped := Wrap(cause, "WRAPPER_ERROR", "wrapper")

	tests := []struct {
		name string
		err  error
		code string
		want bool
	}{
		{"nil error", nil, "ANY", false},
		{"direct match", cause, "CAUSE_ERROR", true},
		{"no match", cause, "OTHER_ERROR", false},
		{"wrapped match outer", wrapped, "WRAPPER_ERROR", true},
		{"wrapped match inner", wrapped, "CAUSE_ERROR", true},
		{"standard error", errors.New("test"), "ANY", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasCode(tt.err, tt.code); got != tt.want {
				t.Errorf("HasCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil error", nil, ""},
		{"typed error", New("TEST_ERROR", "test"), "TEST_ERROR"},
		{"standard error", errors.New("test"), ""},
		{"wrapped typed error", Wrap(New("INNER", "inner"), "OUTER", "outer"), "OUTER"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetCode(tt.err); got != tt.want {
				t.Errorf("GetCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetFields(t *testing.T) {
	inner := New("INNER", "inner").WithField("inner_key", "inner_value").WithField("shared", "inner_shared")
	outer := Wrap(inner, "OUTER", "outer").WithField("outer_key", "outer_value").WithField("shared", "outer_shared")

	fields := GetFields(outer)

	if fields["outer_key"] != "outer_value" {
		t.Errorf("outer_key = %v, want outer_value", fields["outer_key"])
	}
	if fields["inner_key"] != "inner_value" {
		t.Errorf("inner_key = %v, want inner_value", fields["inner_key"])
	}
	// Outer fields should take precedence
	if fields["shared"] != "outer_shared" {
		t.Errorf("shared = %v, want outer_shared (outer should override inner)", fields["shared"])
	}
}

func TestGetFields_EmptyForNil(t *testing.T) {
	fields := GetFields(nil)
	if len(fields) != 0 {
		t.Errorf("GetFields(nil) should return empty map, got %v", fields)
	}
}

func TestGetFields_StandardError(t *testing.T) {
	fields := GetFields(errors.New("standard error"))
	if len(fields) != 0 {
		t.Errorf("GetFields(standard error) should return empty map, got %v", fields)
	}
}

func TestErrorCodes(t *testing.T) {
	// Just verify the constants are defined
	codes := []string{
		CodeInternal,
		CodeInvalidInput,
		CodeNotFound,
		CodeTimeout,
		CodeUnavailable,
	}

	for _, code := range codes {
		if code == "" {
			t.Errorf("error code should not be empty")
		}
	}
}

