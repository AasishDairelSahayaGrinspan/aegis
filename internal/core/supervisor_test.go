package core

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vengeance/aegis/internal/logger"
)

func TestSupervisorStartsAndStopsRunnables(t *testing.T) {
	var started, stopped atomic.Int32

	mk := func(name string) Runnable {
		return RunnableFunc{
			NameValue: name,
			Run: func(ctx context.Context) error {
				started.Add(1)
				<-ctx.Done()
				stopped.Add(1)
				return ctx.Err()
			},
		}
	}

	s := NewSupervisor(logger.Nop(), time.Second)
	if err := s.Register(mk("a"), mk("b")); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)

	// Give the goroutines a moment to start.
	time.Sleep(20 * time.Millisecond)
	if started.Load() != 2 {
		t.Fatalf("expected 2 started, got %d", started.Load())
	}

	cancel()
	if err := s.Wait(); err != nil {
		t.Fatalf("Wait returned error: %v", err)
	}
	if stopped.Load() != 2 {
		t.Fatalf("expected 2 stopped, got %d", stopped.Load())
	}
}

func TestSupervisorShutdownMethod(t *testing.T) {
	done := make(chan struct{})
	r := RunnableFunc{
		NameValue: "blocker",
		Run: func(ctx context.Context) error {
			<-ctx.Done()
			close(done)
			return nil
		},
	}
	s := NewSupervisor(logger.Nop(), time.Second)
	_ = s.Register(r)
	s.Start(context.Background())
	s.Shutdown()
	if err := s.Wait(); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	select {
	case <-done:
	default:
		t.Fatal("runnable did not observe shutdown")
	}
}

func TestSupervisorGraceTimeout(t *testing.T) {
	// A runnable that ignores cancellation should trip the grace timeout.
	r := RunnableFunc{
		NameValue: "stubborn",
		Run: func(ctx context.Context) error {
			time.Sleep(500 * time.Millisecond)
			return nil
		},
	}
	s := NewSupervisor(logger.Nop(), 50*time.Millisecond)
	_ = s.Register(r)
	s.Start(context.Background())
	s.Shutdown()
	if err := s.Wait(); !errors.Is(err, ErrShutdownTimeout) {
		t.Fatalf("expected ErrShutdownTimeout, got %v", err)
	}
}

func TestRegisterAfterStartFails(t *testing.T) {
	s := NewSupervisor(logger.Nop(), time.Second)
	s.Start(context.Background())
	defer s.Shutdown()
	if err := s.Register(RunnableFunc{NameValue: "late"}); !errors.Is(err, ErrAlreadyStarted) {
		t.Fatalf("expected ErrAlreadyStarted, got %v", err)
	}
}
