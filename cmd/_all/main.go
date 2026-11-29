// Command _all runs every bounded context in one process (modular monolith).
// Build explicitly: go build ./cmd/_all  (the go tool skips "_" dirs for ./...)
package main

import (
	"log"

	"github.com/yourorg/shop/app"
	"github.com/yourorg/shop/internal/billing"
	"github.com/yourorg/shop/internal/notification"
	"github.com/yourorg/shop/internal/ordering"
	"github.com/yourorg/shop/internal/shipment"
	"github.com/yourorg/shop/internal/webhooks"
)

func main() {
	a := app.NewBaseApp()

	if err := a.Init(app.ServiceAll); err != nil {
		log.Fatalf("init: %v", err)
	}

	modules := []app.Module{
		ordering.NewModule(),
		billing.NewModule(),
		notification.NewModule(),
		shipment.NewModule(),
		webhooks.NewModule(),
	}
	for _, m := range modules {
		if err := a.RegisterModule(m); err != nil {
			log.Fatalf("register module: %v", err)
		}
	}

	if err := a.StartHTTPHandler(); err != nil {
		log.Fatalf("http: %v", err)
	}
}
