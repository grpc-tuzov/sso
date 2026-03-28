package app

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	grpcapp "github.com/grpc-tuzov/sso/internal/app/grpc"
	"github.com/grpc-tuzov/sso/internal/config"
	"github.com/grpc-tuzov/sso/pkg/logger/sl"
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
	//const op = "app.Run"
	//app.logger.With(slog.String("op", op))

	errChan := make(chan error, 10)

	shutdown := make(chan error, 1) // канал для ошибок во время остановки
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		sig := <-quit

		app.logger.Info("received signal", slog.String("signal", sig.String()))

		app.GRPCSrv.Stop()

		close(shutdown)
	}()

	// starting gRPC Server
	go func() {
		if errGrpc := app.GRPCSrv.Run(); errGrpc != nil {
			app.logger.Error("failed to start gRPC server")
			errChan <- errGrpc
		}
	}()

	select {
	case err := <-errChan:
		app.logger.Error("application terminated by error", sl.Err(err))
		return err
	case <-shutdown:
		app.logger.Info("application terminated gracefully")
	}

	return nil
}
