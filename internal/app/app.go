package app

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	grpcapp "github.com/grpc-tuzov/sso/internal/app/grpc"
	"github.com/grpc-tuzov/sso/internal/config"
	"github.com/grpc-tuzov/sso/internal/domain/services"
	"github.com/grpc-tuzov/sso/internal/infrastructure/db/postgres"
	"github.com/grpc-tuzov/sso/pkg/logger/sl"
)

type App struct {
	logger      *slog.Logger
	cfg         *config.Config
	dbRepo      *postgres.DbRepository
	authService *services.AuthService
	GRPCSrv     *grpcapp.App
}

func NewApp(logger *slog.Logger, cfg *config.Config) (*App, error) {
	app := &App{}

	app.logger = logger
	app.cfg = cfg

	// init db connect
	db, err := postgres.ConnectDB(
		cfg.Postgres.DbURI,
		cfg.Postgres.MaxOpenCons,
		cfg.Postgres.MaxIdleCons,
		cfg.Postgres.MaxIdleTime,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}

	// init storage
	app.dbRepo = postgres.NewDbRepository(db)

	// init auth service
	app.authService = services.NewAuthService(logger, app.dbRepo, app.dbRepo, app.dbRepo, cfg.GRPC.Timeout)

	app.GRPCSrv = grpcapp.NewApp(logger, cfg.GRPC.Port, app.authService)

	return app, nil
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
