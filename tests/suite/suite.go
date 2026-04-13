package suite

import (
	"context"
	"net"
	"os"
	"strconv"
	"testing"

	ssov1 "github.com/grpc-tuzov/protos/gen/sso"
	"github.com/grpc-tuzov/sso/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Suite struct {
	t          *testing.T
	Cfg        *config.Config
	AuthClient ssov1.AuthClient
}

const (
	grpcHost = "localhost"
)

func New(t *testing.T) (context.Context, *Suite) {
	t.Helper()
	t.Parallel()

	// Загрузка тестового конфига (для получения тестового gRPC порта)
	cfg, err := config.LoadForPath(configPath())
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	t.Cleanup(func() {
		t.Helper()
		cancel()
	})

	// Настраиваем подключение к gRPC серверу
	cc, err := grpc.NewClient(grpcAddress(cfg), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to create grpc client: %v", err)
	}

	return ctx, &Suite{
		t:          t,
		Cfg:        cfg,
		AuthClient: ssov1.NewAuthClient(cc),
	}
}

func configPath() string {
	const key = "CONFIG_PATH"

	if v := os.Getenv(key); v != "" {
		return v
	}

	return "../config/local_tests.yaml"
}

func grpcAddress(cfg *config.Config) string {
	// Создаем адрес, объединяя хост и тестовый порт
	return net.JoinHostPort(grpcHost, strconv.Itoa(cfg.GRPC.Port))
}
