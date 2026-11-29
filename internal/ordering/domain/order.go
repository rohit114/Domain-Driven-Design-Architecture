// Package domain contains the Ordering aggregates, entities, value objects
// and domain events. It imports nothing but the shared kernel.
package domain

import (
	"errors"
	"time"

	"github.com/yourorg/shop/internal/shared/kernel"
)

var (
	ErrEmptyOrder      = errors.New("ordering: order must contain at least one item")
	ErrInvalidQuantity = errors.New("ordering: quantity must be positive")
	ErrMixedCurrency   = errors.New("ordering: all items must share one currency")
	ErrOrderNotFound   = errors.New("ordering: order not found")
)

type Status string

const (
	StatusPlaced    Status = "PLACED"
	StatusCancelled Status = "CANCELLED"
)

type Item struct {
	SKU       string
	Quantity  int
	UnitPrice kernel.Money
}

type Order struct {
	id         kernel.ID
	customerID kernel.ID
	items      []Item
	status     Status
	createdAt  time.Time
	events     []kernel.DomainEvent
}

func NewOrder(customerID kernel.ID, items []Item, now time.Time) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}
	cur := items[0].UnitPrice.Currency()
	for _, it := range items {
		if it.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}
		if it.UnitPrice.Currency() != cur {
			return nil, ErrMixedCurrency
		}
	}
	o := &Order{
		id:         kernel.NewID(),
		customerID: customerID,
		items:      append([]Item(nil), items...),
		status:     StatusPlaced,
		createdAt:  now,
	}
	total, _ := o.Total()
	o.events = append(o.events, OrderPlaced{
		OrderID: o.id, CustomerID: customerID, Total: total, At: now,
	})
	return o, nil
}

func (o *Order) ID() kernel.ID         { return o.id }
func (o *Order) CustomerID() kernel.ID { return o.customerID }
func (o *Order) Status() Status        { return o.status }
func (o *Order) CreatedAt() time.Time  { return o.createdAt }
func (o *Order) Items() []Item         { return append([]Item(nil), o.items...) }

func (o *Order) Total() (kernel.Money, error) {
	total, err := kernel.NewMoney(0, o.items[0].UnitPrice.Currency())
	if err != nil {
		return kernel.Money{}, err
	}
	for _, it := range o.items {
		if total, err = total.Add(it.UnitPrice.Multiply(it.Quantity)); err != nil {
			return kernel.Money{}, err
		}
	}
	return total, nil
}

// PullEvents returns and clears recorded domain events.
func (o *Order) PullEvents() []kernel.DomainEvent {
	ev := o.events
	o.events = nil
	return ev
}
