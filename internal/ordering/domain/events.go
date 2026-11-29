package domain

import (
	"time"

	"github.com/yourorg/shop/internal/shared/kernel"
)

// OrderPlaced is consumed by Billing (create invoice) and Notification.
type OrderPlaced struct {
	OrderID    kernel.ID
	CustomerID kernel.ID
	Total      kernel.Money
	At         time.Time
}

func (OrderPlaced) EventName() string       { return "ordering.order_placed" }
func (e OrderPlaced) OccurredAt() time.Time { return e.At }
