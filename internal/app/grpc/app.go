package grpcapp

import (
	"fmt"
	"log/slog"
	"net"

	authgrpc "github.com/grpc-tuzov/sso/internal/delivery/grpc/auth"
	"google.golang.org/grpc"
)

type App struct {
	logger     *slog.Logger
	gRPCServer *grpc.Server
	port       int
}

func NewApp(logger *slog.Logger, port int, authService authgrpc.IAuthService) *App {
	// создание пустого GRPC сервера
	// На него регистриуется наш сервис с хэндлерами, он им перенаправляет данные,
	// поступающие с TCP соединения, которое ему передается через Serve()
	gRPCServer := grpc.NewServer()

	authgrpc.Register(gRPCServer, authService)

	return &App{
		logger:     logger,
		gRPCServer: gRPCServer,
		port:       port,
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	a.logger.With(
		slog.String("op", op),
		slog.Int("port", a.port),
	)

	// Создаем TCP соединение (гарантия доставки пакетов)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	a.logger.Info("gRPC server is running", slog.String("Addr", lis.Addr().String()))

	// GRPC сервер обрабатывает TCP соединение
	if err := a.gRPCServer.Serve(lis); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	a.logger.With(slog.String("op", op))

	a.logger.Info("stopping gRPC server", slog.Int("port", a.port))

	// Graceful shutdown, блокирующее код до завершения всех операций, поступивших на хэндлеры
	a.gRPCServer.GracefulStop()
}
