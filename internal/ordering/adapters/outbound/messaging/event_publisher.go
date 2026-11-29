// Package messaging adapts the platform event bus to Ordering's outbound port.
package messaging

import (
	"context"

	"github.com/yourorg/shop/internal/shared/kernel"
)

type EventPublisher struct{ bus kernel.EventPublisher }

func NewEventPublisher(bus kernel.EventPublisher) *EventPublisher {
	return &EventPublisher{bus: bus}
}

func (p *EventPublisher) Publish(ctx context.Context, events ...kernel.DomainEvent) error {
	return p.bus.Publish(ctx, events...)
}
