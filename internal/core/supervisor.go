package core

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/vengeance/aegis/internal/logger"
)

// Supervisor starts a set of Runnables, each in its own goroutine, and
// coordinates their graceful shutdown. It is the single place that understands
// the application's concurrency lifecycle, so individual agents stay simple.
//
// Shutdown sequence:
//  1. The supervised context is cancelled (by the parent context or by an
//     explicit Shutdown call).
//  2. Each Runnable observes cancellation and returns from Start.
//  3. Wait unblocks once all Runnables have returned, or once the grace
//     deadline elapses after cancellation — whichever comes first.
type Supervisor struct {
	log          logger.Logger
	graceTimeout time.Duration

	mu        sync.Mutex
	runnables []Runnable
	started   bool

	wg      sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
	doneCh  chan struct{} // closed when all Runnables have returned
}

// NewSupervisor creates a Supervisor. graceTimeout bounds how long Wait blocks
// for Runnables to return after cancellation; zero waits indefinitely. A nil
// logger is replaced with a no-op logger.
func NewSupervisor(log logger.Logger, graceTimeout time.Duration) *Supervisor {
	if log == nil {
		log = logger.Nop()
	}
	return &Supervisor{
		log:          log.Named("supervisor"),
		graceTimeout: graceTimeout,
		doneCh:       make(chan struct{}),
	}
}

// ErrAlreadyStarted is returned by Register after the Supervisor has started.
var ErrAlreadyStarted = errors.New("core: supervisor already started")

// ErrShutdownTimeout indicates Runnables did not stop within the grace period.
var ErrShutdownTimeout = errors.New("core: graceful shutdown timed out")

// Register adds Runnables to be started. It must be called before Start;
// registering afterward returns ErrAlreadyStarted.
func (s *Supervisor) Register(r ...Runnable) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return ErrAlreadyStarted
	}
	s.runnables = append(s.runnables, r...)
	return nil
}

// Start launches every registered Runnable in its own goroutine, deriving a
// child context from parent. Cancelling parent — or calling Shutdown — triggers
// teardown. Start returns immediately; use Wait to block until shutdown
// completes.
func (s *Supervisor) Start(parent context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.ctx, s.cancel = context.WithCancel(parent)
	runnables := s.runnables
	s.mu.Unlock()

	for _, r := range runnables {
		s.wg.Add(1)
		go func(r Runnable) {
			defer s.wg.Done()
			s.log.Info("agent starting", logger.String("agent", r.Name()))
			err := r.Start(s.ctx)
			switch {
			case err == nil || errors.Is(err, context.Canceled):
				s.log.Info("agent stopped", logger.String("agent", r.Name()))
			default:
				s.log.Error("agent exited with error",
					logger.String("agent", r.Name()), logger.Err(err))
			}
		}(r)
	}

	go func() {
		s.wg.Wait()
		close(s.doneCh)
	}()
}

// Shutdown initiates graceful shutdown by cancelling the supervised context. It
// is safe to call multiple times and from any goroutine.
func (s *Supervisor) Shutdown() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Wait blocks until all Runnables have returned. If a grace timeout is set, the
// timer begins counting from the moment the supervised context is cancelled;
// if Runnables have not all returned by then, Wait returns ErrShutdownTimeout.
// Wait must be called after Start.
func (s *Supervisor) Wait() error {
	s.mu.Lock()
	ctx := s.ctx
	s.mu.Unlock()
	if ctx == nil {
		return nil // Start was never called
	}

	// Fast path: everything already stopped.
	select {
	case <-s.doneCh:
		return nil
	default:
	}

	// Wait for shutdown to be requested (context cancelled) or for the
	// Runnables to finish on their own.
	select {
	case <-s.doneCh:
		return nil
	case <-ctx.Done():
	}

	// Shutdown requested: now bound the wait by the grace timeout.
	if s.graceTimeout <= 0 {
		<-s.doneCh
		return nil
	}
	timer := time.NewTimer(s.graceTimeout)
	defer timer.Stop()
	select {
	case <-s.doneCh:
		return nil
	case <-timer.C:
		s.log.Warn("graceful shutdown timed out; agents still running",
			logger.String("grace", s.graceTimeout.String()))
		return ErrShutdownTimeout
	}
}

// Done returns a channel closed when all Runnables have stopped.
func (s *Supervisor) Done() <-chan struct{} { return s.doneCh }
