package logging

import (
	"log/slog"
	"os"

	"github.com/yourorg/shop/internal/platform/config"
)

func New(cfg config.Config) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", cfg.ServiceName)
}
