// Package core holds Aegis's application-lifecycle primitives: the Runnable
// contract that every long-lived background agent implements, and the
// Supervisor that starts and gracefully stops them.
//
// core sits near the center of the dependency graph. It depends only on the
// logger abstraction and the standard library, so any agent package may import
// it without risking an import cycle.
package core

import "context"

// Runnable is a long-lived component supervised by the application lifecycle —
// e.g. the scheduler, memory consolidator, git watcher, or plugin manager.
//
// Contract:
//   - Name returns a stable identifier used in logs and diagnostics.
//   - Start blocks until ctx is cancelled, then performs orderly teardown and
//     returns. It must respond promptly to cancellation. A Runnable that
//     returns nil before ctx is cancelled is treated as a clean voluntary exit.
//     Returning a non-nil error signals abnormal termination.
//
// Implementations should launch their own goroutines from within Start if they
// need concurrency, and join them before returning so that a returned Start
// guarantees the component is fully stopped.
type Runnable interface {
	Name() string
	Start(ctx context.Context) error
}

// RunnableFunc adapts a function into a Runnable, useful for small agents and
// tests without declaring a new type.
type RunnableFunc struct {
	NameValue string
	Run       func(ctx context.Context) error
}

// Name returns the adapter's configured name.
func (f RunnableFunc) Name() string { return f.NameValue }

// Start invokes the wrapped function.
func (f RunnableFunc) Start(ctx context.Context) error { return f.Run(ctx) }
