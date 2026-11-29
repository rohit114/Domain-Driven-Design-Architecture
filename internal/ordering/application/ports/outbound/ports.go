// Package outbound defines what Ordering needs from the outside (driven ports).
package outbound

import (
	"context"

	"github.com/yourorg/shop/internal/ordering/domain"
	"github.com/yourorg/shop/internal/shared/kernel"
)

type OrderRepository interface {
	Save(ctx context.Context, o *domain.Order) error
	FindByID(ctx context.Context, id kernel.ID) (*domain.Order, error) // domain.ErrOrderNotFound if missing
}

type EventPublisher interface {
	Publish(ctx context.Context, events ...kernel.DomainEvent) error
}
