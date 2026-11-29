package rest

import (
	"time"

	"github.com/yourorg/shop/internal/ordering/application/ports/inbound"
)

type itemDTO struct {
	SKU            string `json:"sku" binding:"required"`
	Quantity       int    `json:"quantity" binding:"required,gt=0"`
	UnitPriceMinor int64  `json:"unit_price_minor" binding:"gte=0"`
	Currency       string `json:"currency" binding:"required,len=3"`
}

type placeOrderRequest struct {
	CustomerID string    `json:"customer_id" binding:"required"`
	Items      []itemDTO `json:"items" binding:"required,min=1,dive"`
}

type orderResponse struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	Status     string    `json:"status"`
	Items      []itemDTO `json:"items"`
	TotalMinor int64     `json:"total_minor"`
	Currency   string    `json:"currency"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r placeOrderRequest) toCommand() inbound.PlaceOrderCommand {
	items := make([]inbound.PlaceOrderItem, 0, len(r.Items))
	for _, i := range r.Items {
		items = append(items, inbound.PlaceOrderItem{
			SKU: i.SKU, Quantity: i.Quantity, UnitPriceMinor: i.UnitPriceMinor, Currency: i.Currency,
		})
	}
	return inbound.PlaceOrderCommand{CustomerID: r.CustomerID, Items: items}
}

func toResponse(v inbound.OrderView) orderResponse {
	items := make([]itemDTO, 0, len(v.Items))
	for _, i := range v.Items {
		items = append(items, itemDTO{
			SKU: i.SKU, Quantity: i.Quantity, UnitPriceMinor: i.UnitPriceMinor, Currency: i.Currency,
		})
	}
	return orderResponse{
		ID: v.ID, CustomerID: v.CustomerID, Status: v.Status, Items: items,
		TotalMinor: v.TotalMinor, Currency: v.Currency, CreatedAt: v.CreatedAt,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}
