// Package ordering exposes the app.Module that wires the whole context.
package ordering

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/shop/app"
	"github.com/yourorg/shop/internal/ordering/adapters/inbound/rest"
	"github.com/yourorg/shop/internal/ordering/adapters/outbound/messaging"
	"github.com/yourorg/shop/internal/ordering/adapters/outbound/persistence/memory"
	"github.com/yourorg/shop/internal/ordering/application/ports/inbound"
	"github.com/yourorg/shop/internal/ordering/application/ports/outbound"
	"github.com/yourorg/shop/internal/ordering/application/service"
)

type Module struct{}

var _ app.Module = (*Module)(nil)

func NewModule() *Module { return &Module{} }

func (*Module) Name() string { return "ordering" }

func (*Module) RegisterDependencies(c *app.Container) error {
	// outbound adapters -> ports
	if err := c.ProvideAs(memory.NewOrderRepository, new(outbound.OrderRepository)); err != nil {
		return err
	}
	if err := c.ProvideAs(messaging.NewEventPublisher, new(outbound.EventPublisher)); err != nil {
		return err
	}
	// application service -> inbound ports
	if err := c.ProvideAs(service.NewOrderService,
		new(inbound.PlaceOrderUseCase), new(inbound.GetOrderUseCase)); err != nil {
		return err
	}
	// inbound adapter (its constructor params are injected by the container)
	return c.Provide(rest.NewHandler)
}

func (*Module) RegisterRoutes(router gin.IRouter, c *app.Container) error {
	return c.Invoke(func(h *rest.Handler) { h.Register(router) })
}
