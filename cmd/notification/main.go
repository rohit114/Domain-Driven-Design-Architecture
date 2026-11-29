package main

import (
	"log"

	"github.com/yourorg/shop/app"
	"github.com/yourorg/shop/internal/notification"
)

func main() {
	a := app.NewBaseApp()

	if err := a.Init(app.ServiceNotification); err != nil {
		log.Fatalf("init: %v", err)
	}
	if err := a.RegisterModule(notification.NewModule()); err != nil {
		log.Fatalf("register module: %v", err)
	}
	if err := a.StartHTTPHandler(); err != nil {
		log.Fatalf("http: %v", err)
	}
}
