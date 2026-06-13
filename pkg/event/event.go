// Package event provides a lightweight, concurrency-safe publish/subscribe bus.
//
// The bus is the nervous system that makes Aegis feel "alive": background
// agents (git watcher, scheduler, memory consolidator) publish events, and the
// UI and other agents subscribe and react — no polling required. It lives in
// pkg/ because it is a generic primitive with no Aegis-specific dependencies.
//
// Delivery semantics:
//   - Each subscriber has a buffered channel. Publishing is non-blocking.
//   - If a subscriber's buffer is full, the event is dropped for that
//     subscriber (and counted), so one slow consumer can never stall a
//     publisher or another consumer. UI liveliness is preferred over strict
//     delivery; durable workflows should use storage, not the bus.
package event

import (
	"sync"
	"sync/atomic"
)

// Type identifies a category of event. Subsystems define their own constants
// (e.g. "git.commit", "scheduler.fired", "ai.token") to avoid a central enum
// that every package would have to import.
type Type string

// Topic constants for cross-cutting events. Subsystem-specific types may be
// declared closer to their producers.
const (
	TopicAll Type = "*" // subscribe to TopicAll to receive every event
)

// Event is a single message on the bus. Payload is intentionally untyped; the
// publisher and subscriber agree on its concrete type per Topic.
type Event struct {
	Type    Type
	Payload any
}

// Bus is a fan-out publish/subscribe dispatcher safe for concurrent use.
type Bus struct {
	mu          sync.RWMutex
	subscribers map[Type]map[int]*subscription
	nextID      int
	bufferSize  int
	dropped     atomic.Uint64
	closed      bool
}

type subscription struct {
	id  int
	typ Type
	ch  chan Event
}

// Subscription is the handle returned by Subscribe. Read events from C and call
// Close (or use Bus.Unsubscribe) when finished to release resources.
type Subscription struct {
	C   <-chan Event
	bus *Bus
	id  int
	typ Type
}

// Close cancels the subscription and releases its channel. Safe to call once;
// subsequent calls are no-ops.
func (s *Subscription) Close() {
	if s.bus != nil {
		s.bus.unsubscribe(s.typ, s.id)
		s.bus = nil
	}
}

// New returns a ready-to-use Bus. bufferSize is the per-subscriber channel
// capacity; values below 1 are clamped to 1. A larger buffer tolerates burstier
// producers at the cost of memory and staleness.
func New(bufferSize int) *Bus {
	if bufferSize < 1 {
		bufferSize = 1
	}
	return &Bus{
		subscribers: make(map[Type]map[int]*subscription),
		bufferSize:  bufferSize,
	}
}

// Subscribe registers interest in a Type and returns a Subscription. Subscribe
// to TopicAll to receive every published event regardless of type.
func (b *Bus) Subscribe(typ Type) *Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	id := b.nextID
	sub := &subscription{id: id, typ: typ, ch: make(chan Event, b.bufferSize)}

	if b.subscribers[typ] == nil {
		b.subscribers[typ] = make(map[int]*subscription)
	}
	b.subscribers[typ][id] = sub

	return &Subscription{C: sub.ch, bus: b, id: id, typ: typ}
}

// Publish delivers an event to all matching subscribers (those registered for
// e.Type and those registered for TopicAll). Delivery is non-blocking: a
// subscriber whose buffer is full has the event dropped. Publish is a no-op on
// a closed bus.
func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	b.deliver(b.subscribers[e.Type], e)
	if e.Type != TopicAll {
		b.deliver(b.subscribers[TopicAll], e)
	}
}

// PublishType is a convenience for Publish(Event{Type: t, Payload: p}).
func (b *Bus) PublishType(t Type, payload any) {
	b.Publish(Event{Type: t, Payload: payload})
}

func (b *Bus) deliver(subs map[int]*subscription, e Event) {
	for _, sub := range subs {
		select {
		case sub.ch <- e:
		default:
			b.dropped.Add(1) // subscriber too slow; drop to protect the bus
		}
	}
}

func (b *Bus) unsubscribe(typ Type, id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if subs, ok := b.subscribers[typ]; ok {
		if sub, ok := subs[id]; ok {
			close(sub.ch)
			delete(subs, id)
			if len(subs) == 0 {
				delete(b.subscribers, typ)
			}
		}
	}
}

// Dropped returns the cumulative number of events dropped because a
// subscriber's buffer was full. Useful for diagnostics and metrics.
func (b *Bus) Dropped() uint64 { return b.dropped.Load() }

// Close shuts down the bus, closing every subscriber channel. After Close,
// Publish is a no-op and subscribers observe their channels closing. Safe to
// call multiple times.
func (b *Bus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for typ, subs := range b.subscribers {
		for id, sub := range subs {
			close(sub.ch)
			delete(subs, id)
		}
		delete(b.subscribers, typ)
	}
}
