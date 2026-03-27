package main

import (
	"log"
	"log/slog"

	"github.com/grpc-tuzov/sso/internal/config"
	"github.com/grpc-tuzov/sso/internal/utils/logs"
	"github.com/grpc-tuzov/sso/pkg/logger/sl"
)

func main() {
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatal("failed to load config", sl.Err(err))
	}

	logger := logs.SetupLogger(cfg.Env)

	logger.Info("starting sso", slog.Any("config", cfg))

	logger.Debug("Debug message!")

	logger.Error("Error message!")

	// TODO application инит

	// TODO запустить grpc-сервер приложения
}
