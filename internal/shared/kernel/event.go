package kernel

import (
	"context"
	"time"
)

// DomainEvent is implemented by every event any context publishes.
type DomainEvent interface {
	EventName() string // e.g. "ordering.order_placed"
	OccurredAt() time.Time
}

type EventHandler func(ctx context.Context, e DomainEvent) error

type EventPublisher interface {
	Publish(ctx context.Context, events ...DomainEvent) error
}

type EventSubscriber interface {
	Subscribe(eventName string, h EventHandler)
}
