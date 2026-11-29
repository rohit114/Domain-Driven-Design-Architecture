// Package eventbus holds bus adapters. The in-memory one is used by cmd/_all
// and for local dev. For independent deployments swap it for NATS/Kafka/SNS
// by providing another implementation of kernel.EventPublisher/Subscriber.
package eventbus

import (
	"context"
	"log/slog"
	"sync"

	"github.com/yourorg/shop/internal/shared/kernel"
)

type InMemory struct {
	mu       sync.RWMutex
	handlers map[string][]kernel.EventHandler
	log      *slog.Logger
}

func NewInMemory(log *slog.Logger) *InMemory {
	return &InMemory{handlers: map[string][]kernel.EventHandler{}, log: log}
}

func (b *InMemory) Subscribe(name string, h kernel.EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], h)
}

func (b *InMemory) Publish(ctx context.Context, events ...kernel.DomainEvent) error {
	for _, e := range events {
		b.mu.RLock()
		hs := b.handlers[e.EventName()]
		b.mu.RUnlock()
		for _, h := range hs {
			if err := h(ctx, e); err != nil {
				b.log.Error("event handler failed", "event", e.EventName(), "err", err)
			}
		}
	}
	return nil
}
