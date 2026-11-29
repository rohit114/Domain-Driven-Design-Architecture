# Domain-Driven Design in Go: a demonstration project

This repository demonstrates **Domain-Driven Design (DDD)** with **hexagonal architecture (ports and adapters)** in Go, organized in layers that follow the dependency rule. It is an architectural reference, not a product. The bounded contexts exist to show how to structure and compose a codebase so that each context can be deployed on its own or together with the others.

## Architecture style

The project combines three ideas that work together:

- **Domain-Driven Design** decides *how the system is divided*: into bounded contexts, each with its own model, language and data.
- **Hexagonal architecture (ports and adapters)** decides *how each context is built*: a core (domain and application) that defines ports, and adapters that plug into those ports.
- **Layering with the dependency rule** decides *which direction code may depend*: always inwards, toward the domain.

```
adapters  ->  application  ->  domain  ->  shared kernel
```

This is not classic N-tier layering (`presentation -> business -> data access`), where the business layer ends up depending on the database layer. Here the dependency is inverted: a persistence adapter depends on the `OrderRepository` port owned by the application layer, and the application layer depends on nothing infrastructural. That is what makes the core testable without a database or HTTP server, and what allows adapters to be swapped.

Terminology: *hexagonal* describes the ports-and-adapters structure; *onion* and *clean* describe the concentric layering of domain, application and adapters. This project follows the rule they all share.

### Ports and adapters in this project

| Role | Direction | Example |
|---|---|---|
| Inbound (driving) port | outside calls the core | `PlaceOrderUseCase`, `GetOrderUseCase` |
| Inbound adapter | implements the call into the port | Gin REST handler |
| Outbound (driven) port | core calls the outside | `OrderRepository`, `EventPublisher` |
| Outbound adapter | implements the port | in-memory repository, event bus publisher |

## What it demonstrates

| Concept | Where to look |
|---|---|
| **Bounded contexts**: each context owns its model, rules and persistence | `internal/<context>/` |
| **Hexagonal architecture with layers** inside every context: domain, application, adapters | `internal/ordering/` (fully worked example) |
| **Ports and adapters**: inbound and outbound interfaces, with adapters kept out of the core | `application/ports/`, `adapters/` |
| **Shared kernel**: a deliberately small set of types shared by all contexts | `internal/shared/kernel/` |
| **Domain events** for communication between contexts | `domain/events.go`, `internal/platform/eventbus/` |
| **Dependency injection** through a container, resolved at the handler | `app/` |
| **Independent deployability**: one binary per context, plus one binary for all of them | `cmd/` |

`ordering` is implemented end to end (aggregate, domain event, use cases, ports, REST adapter, in-memory persistence). The other contexts (`billing`, `notification`, `shipment`, `webhooks`) are empty skeletons with the same layout, ready to be filled in the same way.

## Project structure

```
cmd/
  ordering/main.go        # one entry point per context
  billing/main.go
  notification/main.go
  shipment/main.go
  webhooks/main.go
  _all/main.go            # every context in a single process

app/                      # application bootstrap (composition root)
  app.go                  # App interface + BaseApp
  module.go               # Module interface
  container.go            # DI container (wraps uber-go/dig)
  name.go                 # service names and default ports
  infra.go                # place to initialize DB, Redis, ...

internal/
  shared/kernel/          # shared kernel: ID, Money, DomainEvent, Clock, event ports
  platform/               # technical infrastructure: config, logging, event bus

  <context>/              # repeated for every bounded context
    domain/               # aggregates, entities, value objects, domain events, domain errors
    application/
      ports/inbound/      # use-case interfaces (driving ports)
      ports/outbound/     # repositories, publishers, gateways (driven ports)
      service/            # use-case implementations
    adapters/
      inbound/rest/       # HTTP handlers (Gin), DTOs
      outbound/persistence/
      outbound/messaging/
    module.go             # implements app.Module for this context
```

## Architectural rules

The dependency rule from the section above translates into these concrete rules:

- **`domain`** imports only the shared kernel and the standard library. No frameworks, no I/O.
- **`application`** depends on the domain and on its own port interfaces. It knows nothing about HTTP, SQL or message brokers.
- **`adapters`** implement the ports and may use frameworks (Gin, database drivers, brokers).
- **Contexts never import each other.** They communicate through domain/integration events published on the event bus, so a context can be moved into its own service without code changes in the others.
- **The shared kernel stays tiny.** Only concepts that are truly identical everywhere belong there. Technical concerns live in `platform`, not in the kernel.
- **Each context should own its data.** Do not share tables or schemas between contexts.

## How composition works

The `app` package is the composition root.

```go
type App interface {
    GetRouter() *gin.Engine
    RegisterModule(module Module) error
    StartHTTPHandler() error
    Init(service Name) error
}

type Module interface {
    Name() string
    RegisterDependencies(c *Container) error
    RegisterRoutes(router gin.IRouter, c *Container) error
}
```

1. `Init(service)` loads configuration, creates the logger, and puts shared infrastructure (config, logger, clock, event bus, and later DB/Redis) into the DI container.
2. `RegisterModule(module)` lets a context register its constructors in the container, then mount its routes. Handlers are resolved from the container, so their dependencies are injected.
3. `StartHTTPHandler()` serves HTTP, waits for SIGINT/SIGTERM, then shuts down gracefully and releases resources.

A context module looks like this:

```go
func (*Module) RegisterDependencies(c *app.Container) error {
    if err := c.ProvideAs(memory.NewOrderRepository, new(outbound.OrderRepository)); err != nil {
        return err
    }
    // ... more adapters and services
    return c.Provide(rest.NewHandler)
}

func (*Module) RegisterRoutes(router gin.IRouter, c *app.Container) error {
    return c.Invoke(func(h *rest.Handler) { h.Register(router) })
}
```

An entry point wires everything together:

```go
a := app.NewBaseApp()
_ = a.Init(app.ServiceOrdering)
_ = a.RegisterModule(ordering.NewModule())
_ = a.StartHTTPHandler()
```

## Deployment options

The same code supports both shapes:

- **Independent services**: build and deploy `cmd/ordering`, `cmd/billing`, and so on separately.
- **Modular monolith**: build and deploy `cmd/_all`, which registers every module in one process.

For independent services, replace the in-memory event bus (`internal/platform/eventbus`) with a real broker adapter that implements `kernel.EventPublisher` and `kernel.EventSubscriber`.

## Getting started

Requirements: Go 1.22 or newer.

```bash
go mod tidy

make build              # builds every binary into ./bin
make run-ordering       # runs a single context on :8081
make run-_all           # runs all contexts in one process on :8080
```

Default ports: ordering `8081`, billing `8082`, notification `8083`, shipment `8084`, webhooks `8085`, `_all` `8080`. Override with the `HTTP_ADDR` environment variable.

Every service exposes `GET /healthz`.

Note: the Go tool ignores directories starting with `_` when using `./...`, so `cmd/_all` must be built explicitly (`go build ./cmd/_all`). The Makefile already does this.

### Try the reference context

```bash
make run-ordering

curl -X POST localhost:8081/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"customer_id":"c-1","items":[{"sku":"sku-1","quantity":2,"unit_price_minor":1500,"currency":"USD"}]}'

curl localhost:8081/api/v1/orders/<id-from-previous-response>
```

### Docker

```bash
make docker-ordering    # builds image "shop-ordering" using the SERVICE build arg
```

## Adding a new context

1. Create `internal/<name>/` with the `domain`, `application`, and `adapters` layout shown above.
2. Define the aggregate and events in `domain`, then the ports in `application/ports`.
3. Implement the use cases in `application/service` and the adapters in `adapters`.
4. Add `module.go` implementing `app.Module` (see `internal/ordering/module.go`).
5. Add `cmd/<name>/main.go` and register the module in `cmd/_all/main.go`.
6. Add a name constant and default port in `app/name.go`.

## Suggested next steps

- Replace the in-memory repository with a real database adapter, supplied from `app/infra.go`.
- Add a broker-backed event bus for independent deployments.
- Enforce the dependency rules automatically with `depguard` or `go-arch-lint`.
- Add unit tests for domain and application layers (no mocks of frameworks needed) and contract tests for adapters.