package app

import (
	"log/slog"

	grpcapp "github.com/grpc-tuzov/sso/internal/app/grpc"
	"github.com/grpc-tuzov/sso/internal/config"
)

type App struct {
	logger  *slog.Logger
	cfg     *config.Config
	GRPCSrv *grpcapp.App
}

func NewApp(logger *slog.Logger, cfg *config.Config) *App {
	app := &App{}

	app.logger = logger
	app.cfg = cfg

	// TODO: init storage

	// TODO: init auth service

	app.GRPCSrv = grpcapp.NewApp(logger, cfg.GRPC.Port)

	return app
}

func (app *App) Run() error {
	return nil
}
