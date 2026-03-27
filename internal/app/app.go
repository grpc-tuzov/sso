package app

import (
	"log/slog"

	"github.com/grpc-tuzov/sso/internal/config"
)

type App struct {
	logger *slog.Logger
	cfg    config.Config
}

func NewApp(logger *slog.Logger, cfg config.Config) *App {
	app := &App{}

	app.logger = logger
	app.cfg = cfg

	return app
}

func (app *App) Run() error {
	return nil
}
