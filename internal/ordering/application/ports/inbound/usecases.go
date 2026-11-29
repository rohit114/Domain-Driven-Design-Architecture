// Package inbound defines what the outside world can ask of Ordering (driving ports).
package inbound

import (
	"context"
	"time"
)

type PlaceOrderItem struct {
	SKU            string
	Quantity       int
	UnitPriceMinor int64
	Currency       string
}

type PlaceOrderCommand struct {
	CustomerID string
	Items      []PlaceOrderItem
}

type OrderView struct {
	ID         string
	CustomerID string
	Status     string
	Items      []PlaceOrderItem
	TotalMinor int64
	Currency   string
	CreatedAt  time.Time
}

type PlaceOrderUseCase interface {
	PlaceOrder(ctx context.Context, cmd PlaceOrderCommand) (OrderView, error)
}

type GetOrderUseCase interface {
	GetOrder(ctx context.Context, id string) (OrderView, error)
}
