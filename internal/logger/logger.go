// Package logger defines the structured logging contract used across Aegis.
//
// The core of Aegis depends only on the Logger interface declared here, never
// on a concrete logging library. The default implementation is backed by Zap
// (see zap.go), but any adapter satisfying Logger can be injected at the
// composition root. This keeps the dependency arrows pointing inward: domain
// and application packages log through an abstraction they own.
package logger

// Field is a strongly-typed structured logging attribute. Callers build fields
// with the constructors below (String, Int, Err, ...) so that no internal
// package has to import a third-party logging type directly.
type Field struct {
	Key   string
	Value any
}

// String returns a string-valued structured field.
func String(key, value string) Field { return Field{Key: key, Value: value} }

// Int returns an int-valued structured field.
func Int(key string, value int) Field { return Field{Key: key, Value: value} }

// Int64 returns an int64-valued structured field.
func Int64(key string, value int64) Field { return Field{Key: key, Value: value} }

// Bool returns a bool-valued structured field.
func Bool(key string, value bool) Field { return Field{Key: key, Value: value} }

// Any returns a field carrying an arbitrary value; the adapter decides how to
// encode it. Prefer the typed constructors when a matching one exists.
func Any(key string, value any) Field { return Field{Key: key, Value: value} }

// Err returns a field carrying an error under the conventional "error" key.
// A nil error yields a field with a nil value, which adapters render as absent.
func Err(err error) Field { return Field{Key: "error", Value: err} }

// Logger is the structured, leveled logging contract. Implementations must be
// safe for concurrent use by multiple goroutines.
type Logger interface {
	// Debug logs developer-facing detail, typically disabled in production.
	Debug(msg string, fields ...Field)
	// Info logs normal operational events.
	Info(msg string, fields ...Field)
	// Warn logs recoverable anomalies worth attention.
	Warn(msg string, fields ...Field)
	// Error logs failures that did not stop the process.
	Error(msg string, fields ...Field)

	// With returns a child logger that includes the given fields on every
	// subsequent entry. The receiver is not modified.
	With(fields ...Field) Logger

	// Named returns a child logger tagged with a subsystem name (e.g. "agent",
	// "scheduler"), enabling per-component filtering. The receiver is unchanged.
	Named(name string) Logger

	// Sync flushes any buffered log entries. Call once before process exit.
	Sync() error
}

// Nop returns a Logger that discards everything. It is useful in tests and as a
// safe zero value before the real logger is constructed.
func Nop() Logger { return nopLogger{} }

type nopLogger struct{}

func (nopLogger) Debug(string, ...Field)   {}
func (nopLogger) Info(string, ...Field)    {}
func (nopLogger) Warn(string, ...Field)    {}
func (nopLogger) Error(string, ...Field)   {}
func (n nopLogger) With(...Field) Logger   { return n }
func (n nopLogger) Named(string) Logger    { return n }
func (nopLogger) Sync() error              { return nil }
