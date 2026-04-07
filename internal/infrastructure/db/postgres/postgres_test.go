package postgres

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	dbpack "github.com/grpc-tuzov/sso/internal/infrastructure/db"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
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
	schema      = `
	CREATE TABLE IF NOT EXISTS users
	(
		id SERIAL PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		pass_hash BYTEA NOT NULL
	);`
)

var cfg *testConfig

type testConfig struct {
	host string
	port string
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, host, port := setupTestContainer(ctx)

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

func TestSaveUser(t *testing.T) {
	ctx := context.Background()

	// Connect to db and load schema
	db, err := setupTestDB()
	if err != nil {
		t.Fatalf("could not connect to database: %v", err)
	}
	defer db.Close()

	dbRepo := NewDbRepository(db)

	t.Run("save user (NEW)", func(t *testing.T) {
		id, err := dbRepo.SaveUser(ctx, "newmail@mail.com", []byte("some_hash_1"))
		if err != nil {
			t.Fatalf("could not save user: %v", err)
		}

		t.Logf("saved user with id %d", id)
	})

	t.Run("save user (ALREADY EXISTS", func(t *testing.T) {
		id, err := dbRepo.SaveUser(ctx, "example@mail.com", []byte("some_hash"))
		if err != nil {
			t.Logf("could not save user: %v", err)
			require.Equal(t, dbpack.ErrUserIsExists, err)
			return
		}

		t.Fatalf("user with id %d already exists (ERROR)", id)
	})
}

func TestGetUser(t *testing.T) {
	ctx := context.Background()

	// Connect to db and load schema
	db, err := setupTestDB()
	if err != nil {
		t.Fatalf("could not connect to database: %v", err)
	}
	defer db.Close()

	dbRepo := NewDbRepository(db)

	t.Run("get user from db (EXIST)", func(t *testing.T) {
		user, err := dbRepo.GetUser(ctx, "example@mail.com")
		if err != nil {
			t.Fatalf("could not get user: %v", err)
		}
		t.Logf("got user with id %v", user)
	})

	t.Run("get user from db (NOT EXIST", func(t *testing.T) {
		user, err := dbRepo.GetUser(ctx, "notexists@mail.com")
		if err != nil {
			t.Logf("could not get user: %v", err)
			require.Equal(t, dbpack.ErrUserNotFound, err)
			return
		}
		t.Fatalf("user with id %v does not exist (ERROR)", user)
	})
}

func setupTestContainer(ctx context.Context) (testcontainers.Container, string, string) {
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

func setupTestDB() (*sqlx.DB, error) {
	// Connected to DB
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

		return nil, fmt.Errorf("could not connect to database: %v", err)
	}

	db.MustExec(schema)

	// Очищаем таблицу перед каждым тестом
	// RESTART IDENTITY сбросит счетчик SERIAL в 1
	db.MustExec(`TRUNCATE TABLE users RESTART IDENTITY CASCADE`)

	tx := db.MustBegin()
	tx.MustExec(`INSERT INTO users (email, pass_hash) VALUES ($1, $2)`, "example@mail.com", []byte("some_hash"))
	tx.Commit()

	return db, nil
}
