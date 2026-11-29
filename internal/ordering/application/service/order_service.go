// Package service holds application services (use-case implementations).
package service

import (
	"context"

	"github.com/yourorg/shop/internal/ordering/application/ports/inbound"
	"github.com/yourorg/shop/internal/ordering/application/ports/outbound"
	"github.com/yourorg/shop/internal/ordering/domain"
	"github.com/yourorg/shop/internal/shared/kernel"
)

type OrderService struct {
	repo   outbound.OrderRepository
	events outbound.EventPublisher
	clock  kernel.Clock
}

func NewOrderService(repo outbound.OrderRepository, events outbound.EventPublisher, clock kernel.Clock) *OrderService {
	return &OrderService{repo: repo, events: events, clock: clock}
}

func (s *OrderService) PlaceOrder(ctx context.Context, cmd inbound.PlaceOrderCommand) (inbound.OrderView, error) {
	customerID, err := kernel.ParseID(cmd.CustomerID)
	if err != nil {
		return inbound.OrderView{}, err
	}
	items := make([]domain.Item, 0, len(cmd.Items))
	for _, it := range cmd.Items {
		price, err := kernel.NewMoney(it.UnitPriceMinor, it.Currency)
		if err != nil {
			return inbound.OrderView{}, err
		}
		items = append(items, domain.Item{SKU: it.SKU, Quantity: it.Quantity, UnitPrice: price})
	}

	order, err := domain.NewOrder(customerID, items, s.clock.Now())
	if err != nil {
		return inbound.OrderView{}, err
	}
	if err := s.repo.Save(ctx, order); err != nil {
		return inbound.OrderView{}, err
	}
	if err := s.events.Publish(ctx, order.PullEvents()...); err != nil {
		return inbound.OrderView{}, err
	}
	return toView(order), nil
}

func (s *OrderService) GetOrder(ctx context.Context, id string) (inbound.OrderView, error) {
	oid, err := kernel.ParseID(id)
	if err != nil {
		return inbound.OrderView{}, err
	}
	order, err := s.repo.FindByID(ctx, oid)
	if err != nil {
		return inbound.OrderView{}, err
	}
	return toView(order), nil
}

func toView(o *domain.Order) inbound.OrderView {
	total, _ := o.Total()
	items := make([]inbound.PlaceOrderItem, 0, len(o.Items()))
	for _, it := range o.Items() {
		items = append(items, inbound.PlaceOrderItem{
			SKU: it.SKU, Quantity: it.Quantity,
			UnitPriceMinor: it.UnitPrice.Amount(), Currency: it.UnitPrice.Currency(),
		})
	}
	return inbound.OrderView{
		ID: o.ID().String(), CustomerID: o.CustomerID().String(), Status: string(o.Status()),
		Items: items, TotalMinor: total.Amount(), Currency: total.Currency(), CreatedAt: o.CreatedAt(),
	}
}
