package commands

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/vengeance/aegis/internal/app"
	"github.com/vengeance/aegis/internal/core"
	"github.com/vengeance/aegis/internal/logger"
	"github.com/vengeance/aegis/pkg/event"
)

// topicHeartbeat is emitted by the demo agent to prove the event bus and
// supervisor are live. Real agents (scheduler, watchers) replace this in later
// phases and publish their own topics.
const topicHeartbeat event.Type = "core.heartbeat"

// newRunCmd starts Aegis's background agents and blocks until interrupted. In
// Phase 1 it supervises a single heartbeat agent so the lifecycle, event bus,
// and graceful shutdown are demonstrable before the dashboard exists.
func newRunCmd(appOf func() *app.Application) *cobra.Command {
	var interval time.Duration

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run Aegis's background agents (foreground; Ctrl-C to stop)",
		Long: "Starts the supervised background runtime. The current phase ships " +
			"a heartbeat agent that publishes on the event bus; subsequent phases " +
			"register the scheduler, watchers, memory consolidator, and dashboard.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a := appOf()

			if err := a.Supervisor.Register(newHeartbeat(a.Log, a.Bus, interval)); err != nil {
				return err
			}

			// Observe heartbeats and surface them, demonstrating cross-component
			// reactivity through the bus.
			sub := a.Bus.Subscribe(topicHeartbeat)
			go func() {
				for e := range sub.C {
					if n, ok := e.Payload.(int); ok {
						a.Log.Debug("heartbeat observed", logger.Int("beat", n))
					}
				}
			}()

			ctx := cmd.Context()
			a.Start(ctx)
			a.Log.Info("aegis running; press Ctrl-C to stop")

			<-ctx.Done() // wait for SIGINT/SIGTERM via the root context
			a.Log.Info("shutdown signal received")
			sub.Close()
			// PersistentPostRun calls Shutdown; nothing more to do here.
			return nil
		},
	}

	cmd.Flags().DurationVar(&interval, "heartbeat", 5*time.Second, "heartbeat interval")
	return cmd
}

// heartbeat is a minimal core.Runnable used to validate the lifecycle. It ticks
// on an interval and publishes a counter on the bus until its context ends.
type heartbeat struct {
	log      logger.Logger
	bus      *event.Bus
	interval time.Duration
}

func newHeartbeat(log logger.Logger, bus *event.Bus, interval time.Duration) *heartbeat {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &heartbeat{log: log.Named("heartbeat"), bus: bus, interval: interval}
}

func (h *heartbeat) Name() string { return "heartbeat" }

func (h *heartbeat) Start(ctx context.Context) error {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	var n int
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			n++
			h.bus.PublishType(topicHeartbeat, n)
		}
	}
}

// compile-time assertion that heartbeat satisfies the Runnable contract.
var _ core.Runnable = (*heartbeat)(nil)
