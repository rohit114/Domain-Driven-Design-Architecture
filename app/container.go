package app

import "go.uber.org/dig"

// Container is the DI container shared by the app and its modules.
// It wraps uber-go/dig so the rest of the codebase never imports dig directly.
type Container struct {
	c *dig.Container
}

func NewContainer() *Container { return &Container{c: dig.New()} }

// Provide registers constructors. Their parameters are resolved from the container.
func (c *Container) Provide(constructors ...any) error {
	for _, ctor := range constructors {
		if err := c.c.Provide(ctor); err != nil {
			return err
		}
	}
	return nil
}

// ProvideAs registers a constructor under one or more interfaces (ports):
//
//	c.ProvideAs(memory.NewOrderRepository, new(outbound.OrderRepository))
func (c *Container) ProvideAs(constructor any, interfaces ...any) error {
	return c.c.Provide(constructor, dig.As(interfaces...))
}

// Invoke runs fn with its parameters resolved from the container.
// This is how routes obtain their handlers.
func (c *Container) Invoke(fn any) error { return c.c.Invoke(fn) }

// Supply registers an already-built value, e.g. app.Supply[*sql.DB](c, db).
func Supply[T any](c *Container, v T) error {
	return c.c.Provide(func() T { return v })
}
