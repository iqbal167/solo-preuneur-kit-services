package events

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Domain Event Types
const (
	UserCreated = "user.created"
	UserUpdated = "user.updated"
	UserDeleted = "user.deleted"
)

type Event interface {
	Type() string
	Payload() any
	Timestamp() time.Time
}

type Handler func(ctx context.Context, event Event) error

type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(eventType string, handler Handler)
	Unsubscribe(eventType string, handler Handler)
}

type inMemoryEventBus struct {
	handlers map[string][]Handler
	logger   *slog.Logger
	mu       sync.RWMutex
}

func NewEventBus(logger *slog.Logger) EventBus {
	return &inMemoryEventBus{
		handlers: make(map[string][]Handler),
		logger:   logger,
	}
}

func (bus *inMemoryEventBus) Publish(ctx context.Context, event Event) error {
	bus.mu.RLock()
	handlers := bus.handlers[event.Type()]
	bus.mu.RUnlock()

	if len(handlers) == 0 {
		return nil
	}

	// Use WaitGroup to ensure proper cleanup
	var wg sync.WaitGroup
	for _, handler := range handlers {
		wg.Add(1)
		go func(h Handler) {
			defer wg.Done()
			if err := h(ctx, event); err != nil {
				bus.logger.ErrorContext(ctx, "Event handler failed",
					slog.String("event_type", event.Type()),
					slog.String("error", err.Error()),
				)
			}
		}(handler)
	}

	// Optional: Add timeout to prevent hanging
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (bus *inMemoryEventBus) Subscribe(eventType string, handler Handler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

func (bus *inMemoryEventBus) Unsubscribe(eventType string, handler Handler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	handlers := bus.handlers[eventType]
	for i, h := range handlers {
		if &h == &handler {
			bus.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}
}

// Base event implementation
type BaseEvent struct {
	EventType string    `json:"type"`
	Data      any       `json:"data"`
	CreatedAt time.Time `json:"created_at"`
}

func (e *BaseEvent) Type() string {
	return e.EventType
}

func (e *BaseEvent) Payload() any {
	return e.Data
}

func (e *BaseEvent) Timestamp() time.Time {
	return e.CreatedAt
}

func NewEvent(eventType string, data any) Event {
	return &BaseEvent{
		EventType: eventType,
		Data:      data,
		CreatedAt: time.Now(),
	}
}
