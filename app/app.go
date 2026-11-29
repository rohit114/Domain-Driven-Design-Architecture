package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/shop/internal/platform/config"
	"github.com/yourorg/shop/internal/platform/eventbus"
	"github.com/yourorg/shop/internal/platform/logging"
	"github.com/yourorg/shop/internal/shared/kernel"
)

// App is what every cmd/*/main.go talks to.
type App interface {
	// GetRouter returns the gin engine (for tests or extra global middleware).
	GetRouter() *gin.Engine
	// RegisterModule wires a bounded context: dependencies first, then routes.
	// Call after Init.
	RegisterModule(module Module) error
	// StartHTTPHandler starts the HTTP server and blocks until SIGINT/SIGTERM
	// or a server error, then shuts down gracefully and closes resources.
	StartHTTPHandler() error
	// Init initializes config, logger, event bus, DB, Redis... for the given service.
	Init(service Name) error
}

type BaseApp struct {
	service     Name
	cfg         config.Config
	log         *slog.Logger
	router      *gin.Engine
	container   *Container
	modules     []Module
	closers     []func(context.Context) error // run in reverse order on shutdown
	initialized bool
}

var _ App = (*BaseApp)(nil)

func NewBaseApp() *BaseApp {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger())
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })

	return &BaseApp{router: router, container: NewContainer()}
}

func (a *BaseApp) GetRouter() *gin.Engine { return a.router }

func (a *BaseApp) Init(service Name) error {
	if a.initialized {
		return errors.New("app: already initialized")
	}
	a.service = service
	a.cfg = config.Load(string(service), service.DefaultAddr())
	a.log = logging.New(a.cfg)

	bus := eventbus.NewInMemory(a.log) // swap for NATS/Kafka when services are split
	supplies := []error{
		Supply(a.container, a.cfg),
		Supply(a.container, a.log),
		Supply[kernel.Clock](a.container, kernel.NewSystemClock()),
		Supply[kernel.EventPublisher](a.container, bus),
		Supply[kernel.EventSubscriber](a.container, bus),
	}
	if err := errors.Join(supplies...); err != nil {
		return fmt.Errorf("app: supply core deps: %w", err)
	}

	if err := a.initDatabase(); err != nil {
		return fmt.Errorf("app: init database: %w", err)
	}
	if err := a.initRedis(); err != nil {
		return fmt.Errorf("app: init redis: %w", err)
	}

	a.initialized = true
	a.log.Info("app initialized", "service", service)
	return nil
}

func (a *BaseApp) RegisterModule(module Module) error {
	if !a.initialized {
		return errors.New("app: call Init before RegisterModule")
	}
	if err := module.RegisterDependencies(a.container); err != nil {
		return fmt.Errorf("app: module %q dependencies: %w", module.Name(), err)
	}
	if err := module.RegisterRoutes(a.router, a.container); err != nil {
		return fmt.Errorf("app: module %q routes: %w", module.Name(), err)
	}
	a.modules = append(a.modules, module)
	a.log.Info("module registered", "module", module.Name())
	return nil
}

func (a *BaseApp) StartHTTPHandler() error {
	if !a.initialized {
		return errors.New("app: call Init before StartHTTPHandler")
	}
	srv := &http.Server{
		Addr:              a.cfg.HTTPAddr,
		Handler:           a.router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		a.log.Info("http listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var runErr error
	select {
	case runErr = <-errCh:
	case <-sigCtx.Done():
		a.log.Info("shutdown signal received")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return errors.Join(runErr, srv.Shutdown(ctx), a.close(ctx))
}

func (a *BaseApp) close(ctx context.Context) error {
	var errs []error
	for i := len(a.closers) - 1; i >= 0; i-- {
		errs = append(errs, a.closers[i](ctx))
	}
	return errors.Join(errs...)
}
