package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grpc-tuzov/sso/internal/infrastructure/db"
	"github.com/grpc-tuzov/sso/internal/infrastructure/models"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

type DbRepository struct {
	db *sqlx.DB
}

func NewDbRepository(db *sqlx.DB) *DbRepository {
	return &DbRepository{db: db}
}

func (d *DbRepository) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	const op = "db.postgres.SaveUser"

	// Добавляем RETURNING id
	query := `INSERT INTO users (email, pass_hash) VALUES ($1, $2) RETURNING id`

	var uid int64

	// Используем QueryRowxContext для получения ID в одну строку
	err := d.db.QueryRowxContext(ctx, query, email, passHash).Scan(&uid)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return 0, db.ErrUserIsExists
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return uid, nil
}

func (d *DbRepository) GetUser(ctx context.Context, email string) (models.User, error) {
	const op = "db.postgres.GetUser"

	query := `SELECT id, email, pass_hash FROM users WHERE email=$1`

	var user models.User

	err := d.db.QueryRowxContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.PassHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, db.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (d *DbRepository) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	const op = "db.postgres.IsAdmin"

	query := `SELECT is_admin FROM users WHERE id=$1`

	var isAdminStatus bool

	err := d.db.QueryRowxContext(ctx, query, userID).Scan(&isAdminStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, db.ErrUserNotFound
		}
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return isAdminStatus, nil
}

func (d *DbRepository) GetApp(ctx context.Context, appID int) (models.App, error) {
	const op = "db.postgres.GetApp"

	query := `SELECT * FROM apps WHERE id=$1`

	var app models.App

	err := d.db.QueryRowxContext(ctx, query, appID).StructScan(&app)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.App{}, db.ErrAppNotFound
		}
		return models.App{}, fmt.Errorf("%s: %w", op, err)
	}

	return app, nil
}
