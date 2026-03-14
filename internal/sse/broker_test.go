package sse_test

import (
	"sync"
	"testing"
	"time"

	"workspace-manager/internal/sse"
)

// TestBroker_SubscribePublish verifies that a subscribed channel receives the published event.
func TestBroker_SubscribePublish(t *testing.T) {
	b := sse.NewBroker()
	ch, unsub := b.Subscribe("myproject")
	defer unsub()

	evt := sse.Event{Type: "task_created", Payload: map[string]any{"id": 1}}
	b.Publish("myproject", evt)

	select {
	case got := <-ch:
		if got.Type != "task_created" {
			t.Errorf("type: got %q, want task_created", got.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout: no event received")
	}
}

// TestBroker_Unsubscribe verifies the channel is closed after unsub and
// subsequent Publish calls don't block or panic.
func TestBroker_Unsubscribe(t *testing.T) {
	b := sse.NewBroker()
	ch, unsub := b.Subscribe("myproject")

	unsub()

	// Channel must be closed.
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected channel to be closed")
		}
	default:
		// Channel is closed but nothing was sent — drain with a brief wait.
		timer := time.NewTimer(10 * time.Millisecond)
		defer timer.Stop()
		select {
		case _, ok := <-ch:
			if ok {
				t.Error("expected channel to be closed")
			}
		case <-timer.C:
			t.Error("channel not closed after unsub")
		}
	}

	// Publish after unsubscribe must not panic or block.
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.Publish("myproject", sse.Event{Type: "task_created"})
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish after unsub blocked")
	}
}

// TestBroker_PublishNoSubscribers verifies Publish to a project with no
// subscribers doesn't panic or block.
func TestBroker_PublishNoSubscribers(t *testing.T) {
	b := sse.NewBroker()

	done := make(chan struct{})
	go func() {
		defer close(done)
		b.Publish("ghost", sse.Event{Type: "task_created"})
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish to no-subscriber project blocked")
	}
}

// TestBroker_ConcurrentPublish launches multiple goroutines publishing to the
// same project simultaneously. Run with -race to detect mutex issues.
func TestBroker_ConcurrentPublish(t *testing.T) {
	b := sse.NewBroker()

	// Subscribe with a drained channel to avoid filling the buffer.
	ch, unsub := b.Subscribe("proj")
	defer unsub()

	// Drain in background so the channel never fills.
	var wgDrain sync.WaitGroup
	wgDrain.Add(1)
	stop := make(chan struct{})
	go func() {
		defer wgDrain.Done()
		for {
			select {
			case <-ch:
			case <-stop:
				return
			}
		}
	}()

	const goroutines = 20
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := range goroutines {
		go func(n int) {
			defer wg.Done()
			b.Publish("proj", sse.Event{Type: "tick", Payload: n})
		}(i)
	}
	wg.Wait()

	close(stop)
	wgDrain.Wait()
}
