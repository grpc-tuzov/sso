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
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatal("failed to load config", sl.Err(err))
	}

	logger := logs.SetupLogger(cfg.Env)

	logger.Info("starting sso", slog.Any("config", cfg))

	// TODO application инит
	application := app.NewApp(logger, cfg)

	errGrpc := application.GRPCSrv.Run()
	if errGrpc != nil {
		logger.Error("failed to start gRPC server", sl.Err(errGrpc))
	}

	// TODO запустить grpc-сервер приложения
}
