// Package shipment wires the shipment bounded context.
package shipment

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/shop/app"
)

type Module struct{}

var _ app.Module = (*Module)(nil)

func NewModule() *Module { return &Module{} }

func (*Module) Name() string { return "shipment" }

// RegisterDependencies: mirror internal/ordering/module.go as you add ports & adapters.
func (*Module) RegisterDependencies(*app.Container) error { return nil }

func (*Module) RegisterRoutes(gin.IRouter, *app.Container) error { return nil }
