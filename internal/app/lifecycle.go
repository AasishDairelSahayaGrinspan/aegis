package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// defaultGraceTimeout bounds how long the supervisor waits for background
// agents to stop after a shutdown signal before forcing exit.
const defaultGraceTimeout = 10 * time.Second

// SignalContext returns a context that is cancelled when the process receives
// SIGINT or SIGTERM, together with a stop function that releases the signal
// handler. Commands derive their root context from this so that Ctrl-C triggers
// the same graceful path as a programmatic Shutdown.
func SignalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}
