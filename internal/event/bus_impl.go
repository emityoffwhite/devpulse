package event

import (
	"sync"
)

const (
	defaultQueueSize = 128
	defaultWorkers   = 4
)

type bus struct {
	mu sync.RWMutex

	handlers map[Type][]Handler

	queue chan Event

	wg sync.WaitGroup

	closeOnce sync.Once
}

func NewBus() Bus {
	b := &bus{
		handlers: make(map[Type][]Handler),
		queue:    make(chan Event, defaultQueueSize),
	}

	for i := 0; i < defaultWorkers; i++ {
		b.wg.Add(1)
		go b.worker()
	}

	return b
}

func (b *bus) worker() {
	defer b.wg.Done()

	for e := range b.queue {
		b.dispatch(e)
	}
}

func (b *bus) dispatch(e Event) {
	b.mu.RLock()

	handlers := append([]Handler(nil), b.handlers[e.Type]...)

	b.mu.RUnlock()

	for _, h := range handlers {
		h(e)
	}
}

func (b *bus) Publish(e Event) {
	b.queue <- e
}

func (b *bus) Subscribe(t Type, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[t] = append(b.handlers[t], h)
}

func (b *bus) Close() {
	b.closeOnce.Do(func() {
		close(b.queue)
		b.wg.Wait()
	})
}
