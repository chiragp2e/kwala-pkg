// Package errs provides typed errors with wrapping and structured context.
//
// The Error type extends standard errors with error codes, structured fields,
// and cause chains. This enables better error classification and debugging.
//
// Example usage:
//
//	err := errs.New("DATABASE_ERROR", "failed to connect to database").
//	    WithField("host", "localhost").
//	    WithField("port", 5432).
//	    Wrap(cause)
//
//	if errs.HasCode(err, "DATABASE_ERROR") {
//	    // handle database errors
//	}
package errs

