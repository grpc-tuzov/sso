package postgres

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	dbPass      = "pass"
	dbUser      = "user"
	dbName      = "testdb"
	maxOpenCons = 30
	maxIdleCons = 30
	maxIdleTime = 15 * time.Minute
)

var cfg *testConfig

type testConfig struct {
	host string
	port string
}

func setupTestDB(ctx context.Context) (testcontainers.Container, string, string) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:18.3",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_PASSWORD": dbPass,
			"POSTGRES_USER":     dbUser,
			"POSTGRES_DB":       dbName,
		},
		WaitingFor: wait.ForListeningPort("5432/tcp"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("could not start container: %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		log.Fatalf("could not get host: %v", err)
	}

	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		log.Fatalf("could not get port for container: %v", err)
	}

	return container, host, port.Port()
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, host, port := setupTestDB(ctx)

	cfg = &testConfig{
		host: host,
		port: port,
	}

	exitCode := m.Run()

	// cleanup
	err := container.Terminate(ctx)
	if err != nil {
		log.Fatalf("could not terminate container: %v", err)
	}

	os.Exit(exitCode)
}

// Condition: Docker has started
//
// go test -v ./internal/infrastructure/db/postgres

func TestConnectDB(t *testing.T) {
	dbDSN := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.host,
		cfg.port,
		dbUser,
		dbPass,
		dbName,
	)

	db, err := ConnectDB(dbDSN, maxOpenCons, maxIdleCons, maxIdleTime)
	if err != nil {
		t.Fatalf("could not connect to database: %v", err)
	}
	defer db.Close()

	t.Log(" ✅ successful connected to database")
}
