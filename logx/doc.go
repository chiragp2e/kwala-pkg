// Package logx provides a structured logging interface and default implementation.
//
// The Logger interface supports leveled logging (Debug, Info, Warn, Error) with
// structured fields. The default implementation writes JSON-formatted logs to
// the configured output.
//
// Example usage:
//
//	logger := logx.New(os.Stdout, logx.LevelInfo)
//	logger.Info("server started", logx.String("port", "8080"))
//	logger.Error("failed to connect", logx.Err(err))
package logx

