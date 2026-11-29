package app

import "github.com/gin-gonic/gin"

// Module is the unit of composition: one bounded context = one Module.
type Module interface {
	// Name is used for logging and error messages.
	Name() string

	// RegisterDependencies provides the module's adapters, services and
	// handlers to the DI container. Infra supplied by App.Init (config,
	// *slog.Logger, kernel.Clock, event bus, later DB/Redis) is already there.
	RegisterDependencies(c *Container) error

	// RegisterRoutes resolves handlers from the container and mounts them on the router.
	RegisterRoutes(router gin.IRouter, c *Container) error
}
