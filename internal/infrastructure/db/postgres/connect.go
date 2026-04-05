package postgres

import (
	"context"
	"time"

	// stdlib при импорте регистрирует новый драйвер "pgx" для sqlx
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func ConnectDB(uri string, maxOpenCons, maxIdleCons int, maxIdleTime time.Duration) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", uri)
	if err != nil {
		return nil, err
	}

	db.SetMaxIdleConns(maxIdleCons)
	db.SetMaxOpenConns(maxOpenCons)
	db.SetConnMaxLifetime(maxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// DB Healthcheck before starting
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return db, nil
}
