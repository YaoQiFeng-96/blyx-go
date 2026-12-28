// Package eventbus is a lightweight synchronous in-process event bus that
// mirrors org.gaming.ruler.eventbus.EventBus: @Subscribe handlers are invoked
// synchronously in registration order, and a panicking handler is logged
// without stopping the remaining handlers (Java EventDispatcher.executeIn
// catches and prints exceptions).
package eventbus

import (
	"context"
	"log/slog"
	"reflect"
	"sync"
)

type handlerFunc func(ctx context.Context, event any)

// Bus dispatches typed events to registered handlers.
type Bus struct {
	mu       sync.RWMutex
	handlers map[reflect.Type][]handlerFunc
}

// New returns an empty event bus.
func New() *Bus {
	return &Bus{handlers: map[reflect.Type][]handlerFunc{}}
}

// Subscribe registers handler for events of type T. Handlers run in
// registration order.
func Subscribe[T any](b *Bus, handler func(ctx context.Context, event T)) {
	if b == nil || handler == nil {
		return
	}
	typ := reflect.TypeOf((*T)(nil)).Elem()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[typ] = append(b.handlers[typ], func(ctx context.Context, event any) {
		handler(ctx, event.(T))
	})
}

// Post synchronously dispatches event to every handler subscribed for T.
func Post[T any](ctx context.Context, b *Bus, event T) {
	if b == nil {
		return
	}
	typ := reflect.TypeOf((*T)(nil)).Elem()
	b.mu.RLock()
	handlers := append([]handlerFunc(nil), b.handlers[typ]...)
	b.mu.RUnlock()
	for _, h := range handlers {
		invoke(ctx, typ, h, event)
	}
}

func invoke(ctx context.Context, typ reflect.Type, h handlerFunc, event any) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("event handler panic", "event", typ.String(), "panic", r)
		}
	}()
	h(ctx, event)
}
