package sse

import "sync"

// Event is the payload sent to SSE subscribers.
type Event struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// Broker is a thread-safe fan-out broker keyed by project name.
// Each subscriber gets a buffered channel (cap 4); slow clients are silently
// dropped via non-blocking send — mutations must never block on SSE delivery.
type Broker struct {
	mu   sync.RWMutex
	subs map[string][]chan Event
}

// NewBroker returns a ready-to-use Broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]chan Event)}
}

// Subscribe registers a new subscriber for projectName and returns the channel
// plus an unsubscribe function. Calling unsubscribe closes the channel and
// removes it from the broker map. Safe to call from multiple goroutines.
func (b *Broker) Subscribe(projectName string) (<-chan Event, func()) {
	ch := make(chan Event, 4)

	b.mu.Lock()
	b.subs[projectName] = append(b.subs[projectName], ch)
	b.mu.Unlock()

	unsub := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		chans := b.subs[projectName]
		for i, c := range chans {
			if c == ch {
				// Remove by swapping with last element.
				b.subs[projectName] = append(chans[:i], chans[i+1:]...)
				break
			}
		}
		close(ch)
	}

	return ch, unsub
}

// Publish fans out evt to all subscribers of projectName.
// Non-blocking: slow clients that can't receive are silently skipped.
func (b *Broker) Publish(projectName string, evt Event) {
	b.mu.RLock()
	chans := b.subs[projectName]
	b.mu.RUnlock()

	for _, ch := range chans {
		select {
		case ch <- evt:
		default:
		}
	}
}
