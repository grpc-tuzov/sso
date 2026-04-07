package main

import (
	"log"
	"log/slog"

	"github.com/grpc-tuzov/sso/internal/app"
	"github.com/grpc-tuzov/sso/internal/config"
	"github.com/grpc-tuzov/sso/internal/utils/logs"
	"github.com/grpc-tuzov/sso/pkg/logger/sl"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config", sl.Err(err))
	}

	logger := logs.SetupLogger(cfg.Env)

	logger.Info("starting sso", slog.Any("config", cfg))

	application, err := app.NewApp(logger, cfg)
	if err != nil {
		logger.Error("failed to initialize application", sl.Err(err))
	}

	if errApp := application.Run(); errApp != nil {
		logger.Error("failed to start gRPC server", sl.Err(errApp))
	}
}
