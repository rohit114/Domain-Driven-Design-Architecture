// Package memory is a throwaway in-memory adapter. Replace with postgres/ etc.
// Each context should own its own schema/database.
package memory

import (
	"context"
	"sync"

	"github.com/yourorg/shop/internal/ordering/domain"
	"github.com/yourorg/shop/internal/shared/kernel"
)

type OrderRepository struct {
	mu     sync.RWMutex
	orders map[kernel.ID]*domain.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{orders: map[kernel.ID]*domain.Order{}}
}

func (r *OrderRepository) Save(_ context.Context, o *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID()] = o
	return nil
}

func (r *OrderRepository) FindByID(_ context.Context, id kernel.ID) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return nil, domain.ErrOrderNotFound
	}
	return o, nil
}
