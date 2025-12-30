package logx

import (
	"encoding/json"
	"io"
	"sync"
	"time"
)

// Level represents the logging level.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// String returns the string representation of the log level.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Field represents a structured logging field.
type Field struct {
	Key   string
	Value any
}

// String creates a string field.
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int creates an integer field.
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Int64 creates an int64 field.
func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

// Uint64 creates a uint64 field.
func Uint64(key string, value uint64) Field {
	return Field{Key: key, Value: value}
}

// Bool creates a boolean field.
func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

// Err creates an error field.
func Err(err error) Field {
	if err == nil {
		return Field{Key: "error", Value: nil}
	}
	return Field{Key: "error", Value: err.Error()}
}

// Any creates a field with any value type.
func Any(key string, value any) Field {
	return Field{Key: key, Value: value}
}

// Logger defines the interface for structured logging.
type Logger interface {
	// Debug logs a debug-level message.
	Debug(msg string, fields ...Field)
	// Info logs an info-level message.
	Info(msg string, fields ...Field)
	// Warn logs a warning-level message.
	Warn(msg string, fields ...Field)
	// Error logs an error-level message.
	Error(msg string, fields ...Field)
	// With returns a logger with additional fields attached.
	With(fields ...Field) Logger
}

// defaultLogger is the default implementation of Logger.
type defaultLogger struct {
	mu       sync.Mutex
	out      io.Writer
	minLevel Level
	fields   []Field
}

// New creates a new Logger that writes to the given writer.
// Only messages at or above minLevel will be logged.
func New(out io.Writer, minLevel Level) Logger {
	return &defaultLogger{
		out:      out,
		minLevel: minLevel,
		fields:   nil,
	}
}

// Debug logs a debug-level message.
func (l *defaultLogger) Debug(msg string, fields ...Field) {
	l.log(LevelDebug, msg, fields)
}

// Info logs an info-level message.
func (l *defaultLogger) Info(msg string, fields ...Field) {
	l.log(LevelInfo, msg, fields)
}

// Warn logs a warning-level message.
func (l *defaultLogger) Warn(msg string, fields ...Field) {
	l.log(LevelWarn, msg, fields)
}

// Error logs an error-level message.
func (l *defaultLogger) Error(msg string, fields ...Field) {
	l.log(LevelError, msg, fields)
}

// With returns a new logger with the provided fields attached.
func (l *defaultLogger) With(fields ...Field) Logger {
	combined := make([]Field, 0, len(l.fields)+len(fields))
	combined = append(combined, l.fields...)
	combined = append(combined, fields...)
	return &defaultLogger{
		out:      l.out,
		minLevel: l.minLevel,
		fields:   combined,
	}
}

func (l *defaultLogger) log(level Level, msg string, fields []Field) {
	if level < l.minLevel {
		return
	}

	entry := make(map[string]any)
	entry["timestamp"] = time.Now().UTC().Format(time.RFC3339)
	entry["level"] = level.String()
	entry["message"] = msg

	// Add persistent fields
	for _, f := range l.fields {
		entry[f.Key] = f.Value
	}

	// Add message-specific fields
	for _, f := range fields {
		entry[f.Key] = f.Value
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	l.out.Write(data)
	l.out.Write([]byte("\n"))
}

// Noop returns a logger that discards all logs.
func Noop() Logger {
	return &noopLogger{}
}

type noopLogger struct{}

func (n *noopLogger) Debug(msg string, fields ...Field) {}
func (n *noopLogger) Info(msg string, fields ...Field)  {}
func (n *noopLogger) Warn(msg string, fields ...Field)  {}
func (n *noopLogger) Error(msg string, fields ...Field) {}
func (n *noopLogger) With(fields ...Field) Logger       { return n }
