package events

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Event is the base interface for all events
type Event interface{}

// Handler is a function that handles an event
type Handler func(Event)

// Bus is an in-process event bus
type Bus struct {
	handlers map[reflect.Type][]Handler
	logger   *zap.Logger
	mu       sync.RWMutex
}

// NewBus creates a new event bus
func NewBus(logger *zap.Logger) *Bus {
	return &Bus{
		handlers: make(map[reflect.Type][]Handler),
		logger:   logger,
	}
}

// Subscribe registers a handler for an event type
func (b *Bus) Subscribe(eventType Event, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	t := reflect.TypeOf(eventType)
	b.handlers[t] = append(b.handlers[t], handler)

	b.logger.Info("event handler subscribed",
		zap.String("event_type", t.String()),
	)
}

// Publish publishes an event to all registered handlers
func (b *Bus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t := reflect.TypeOf(event)
	handlers, ok := b.handlers[t]
	if !ok {
		b.logger.Debug("no handlers registered for event",
			zap.String("event_type", t.String()),
		)
		return
	}

	b.logger.Debug("publishing event",
		zap.String("event_type", t.String()),
		zap.Int("handler_count", len(handlers)),
	)

	// Execute handlers asynchronously
	for _, handler := range handlers {
		go b.executeHandler(handler, event, t.String())
	}
}

// executeHandler executes a handler with panic recovery
func (b *Bus) executeHandler(handler Handler, event Event, eventType string) {
	defer func() {
		if r := recover(); r != nil {
			b.logger.Error("handler panicked",
				zap.String("event_type", eventType),
				zap.Any("panic", r),
			)
		}
	}()

	start := time.Now()
	handler(event)
	duration := time.Since(start)

	b.logger.Debug("handler executed",
		zap.String("event_type", eventType),
		zap.Duration("duration", duration),
	)
}

// Unsubscribe removes all handlers for an event type
func (b *Bus) Unsubscribe(eventType Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	t := reflect.TypeOf(eventType)
	delete(b.handlers, t)

	b.logger.Info("event handlers unsubscribed",
		zap.String("event_type", t.String()),
	)
}

// GetHandlerCount returns the number of handlers for an event type
func (b *Bus) GetHandlerCount(eventType Event) int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t := reflect.TypeOf(eventType)
	return len(b.handlers[t])
}

// Clear removes all event handlers
func (b *Bus) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers = make(map[reflect.Type][]Handler)
	b.logger.Info("all event handlers cleared")
}

// MockBus creates a bus for testing that doesn't execute handlers
func MockBus() *Bus {
	logger, _ := zap.NewDevelopment()
	return &Bus{
		handlers: make(map[reflect.Type][]Handler),
		logger:   logger,
	}
}

// Common event error type
type EventError struct {
	EventType string
	Message   string
	Err       error
}

func (e *EventError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("event error [%s]: %s: %v", e.EventType, e.Message, e.Err)
	}
	return fmt.Sprintf("event error [%s]: %s", e.EventType, e.Message)
}

func (e *EventError) Unwrap() error {
	return e.Err
}
