package event

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPublishEvent(t *testing.T) {
	bus := NewBus()
	defer bus.Close()

	done := make(chan struct{})

	bus.Subscribe(EventCPUUpdated, func(e Event) {
		close(done)
	})

	bus.Publish(Event{
		Type:      EventCPUUpdated,
		Source:    "cpu",
		Timestamp: time.Now(),
	})

	select {
	case <-done:
		// success
	case <-time.After(time.Second):
		t.Fatal("event was not handled")
	}
}

func TestMultipleSubscribers(t *testing.T) {
	bus := NewBus()
	defer bus.Close()

	done := make(chan struct{}, 2)

	bus.Subscribe(EventCPUUpdated, func(e Event) {
		done <- struct{}{}
	})

	bus.Subscribe(EventCPUUpdated, func(e Event) {
		done <- struct{}{}
	})

	bus.Publish(Event{
		Type:      EventCPUUpdated,
		Timestamp: time.Now(),
	})

	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for subscribers")
		}
	}
}

func TestPublishWithoutSubscribers(t *testing.T) {
	bus := NewBus()

	assert.NotPanics(t, func() {
		bus.Publish(Event{
			Type:      "unknown",
			Timestamp: time.Now(),
		})
	})
}

func TestCloseTwice(t *testing.T) {
	bus := NewBus()

	assert.NotPanics(t, func() {
		bus.Close()
		bus.Close()
	})
}
