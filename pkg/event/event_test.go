package event

import (
	"testing"
	"time"
)

func TestPublishSubscribe(t *testing.T) {
	b := New(4)
	defer b.Close()

	sub := b.Subscribe("git.commit")
	defer sub.Close()

	b.PublishType("git.commit", "abc123")

	select {
	case e := <-sub.C:
		if e.Type != "git.commit" || e.Payload != "abc123" {
			t.Fatalf("unexpected event: %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestTopicAllReceivesEverything(t *testing.T) {
	b := New(4)
	defer b.Close()

	all := b.Subscribe(TopicAll)
	defer all.Close()

	b.PublishType("a", 1)
	b.PublishType("b", 2)

	got := 0
	timeout := time.After(time.Second)
	for got < 2 {
		select {
		case <-all.C:
			got++
		case <-timeout:
			t.Fatalf("only received %d of 2 events", got)
		}
	}
}

func TestSlowSubscriberDropsInsteadOfBlocking(t *testing.T) {
	b := New(1)
	defer b.Close()

	sub := b.Subscribe("x")
	defer sub.Close()

	// Fill the buffer (1) and then overflow it; Publish must not block.
	for i := 0; i < 100; i++ {
		b.PublishType("x", i)
	}
	if b.Dropped() == 0 {
		t.Fatal("expected some dropped events for an unread slow subscriber")
	}
}

func TestUnsubscribeStopsDelivery(t *testing.T) {
	b := New(4)
	defer b.Close()

	sub := b.Subscribe("y")
	sub.Close()

	b.PublishType("y", 1)

	// Channel is closed; a receive should not yield a live value.
	select {
	case _, ok := <-sub.C:
		if ok {
			t.Fatal("received event after unsubscribe")
		}
	case <-time.After(100 * time.Millisecond):
		// Acceptable: nothing delivered.
	}
}
