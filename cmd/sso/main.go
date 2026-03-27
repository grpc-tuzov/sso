package main

import (
	"log"
	"log/slog"

	"github.com/grpc-tuzov/sso/internal/config"
	"github.com/grpc-tuzov/sso/internal/utils/logs"
)

func main() {
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatal("failed to load config", slog.Any("error", err))
	}

	logger := logs.SetupLogger(cfg.Env)

	logger.Info("starting sso")

	// TODO application инит

	// TODO запустить grpc-сервер приложения
}
