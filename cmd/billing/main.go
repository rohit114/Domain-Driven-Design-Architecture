package main

import (
	"log"

	"github.com/yourorg/shop/app"
	"github.com/yourorg/shop/internal/billing"
)

func main() {
	a := app.NewBaseApp()

	if err := a.Init(app.ServiceBilling); err != nil {
		log.Fatalf("init: %v", err)
	}
	if err := a.RegisterModule(billing.NewModule()); err != nil {
		log.Fatalf("register module: %v", err)
	}
	if err := a.StartHTTPHandler(); err != nil {
		log.Fatalf("http: %v", err)
	}
}
