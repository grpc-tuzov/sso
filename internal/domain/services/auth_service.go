package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/grpc-tuzov/sso/internal/infrastructure/db"
	"github.com/grpc-tuzov/sso/internal/infrastructure/models"
	"github.com/grpc-tuzov/sso/internal/utils/jwt"
	"github.com/grpc-tuzov/sso/pkg/logger/sl"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	logger       *slog.Logger
	userSaver    UserSaver
	userProvider UserProvider
	appProvider  AppProvider
	tokenTTL     time.Duration
}

type UserSaver interface {
	SaveUser(ctx context.Context, email string, passHash []byte) (uid int64, err error)
}

type UserProvider interface {
	GetUser(ctx context.Context, email string) (models.User, error)
	IsAdmin(ctx context.Context, userID int64) (bool, error)
}

type AppProvider interface {
	GetApp(ctx context.Context, appID int) (models.App, error)
}

// Ошибки сервисного слоя
var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrAppNotFound        = errors.New("app not found")
)

func NewAuthService(
	logger *slog.Logger,
	userSaver UserSaver,
	userProvider UserProvider,
	appProvider AppProvider,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{
		logger:       logger,
		userSaver:    userSaver,
		userProvider: userProvider,
		appProvider:  appProvider,
		tokenTTL:     tokenTTL,
	}
}

func (a *AuthService) RegisterNewUser(ctx context.Context, email string, password string) (userID int64, err error) {
	const op = "auth.RegisterNewUser"
	a.logger.With(
		slog.String("op", op),
	)

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.logger.Error("failed to generate hash of the password", sl.Err(err))

		return 0, fmt.Errorf("%s: %w", op, err)
	}

	uid, err := a.userSaver.SaveUser(ctx, email, hash)
	if err != nil {
		if errors.Is(err, db.ErrUserIsExists) {
			a.logger.Error("User already exists", sl.Err(err))

			return 0, fmt.Errorf("%s: %w", op, ErrEmailAlreadyExists)
		}

		a.logger.Error("failed to save user", sl.Err(err))

		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return uid, nil
}

func (a *AuthService) Login(ctx context.Context, email string, password string, appID int) (token string, err error) {
	const op = "auth.Login"
	a.logger.With(
		slog.String("op", op),
	)

	user, err := a.userProvider.GetUser(ctx, email)
	if err != nil {
		if errors.Is(err, db.ErrUserNotFound) {
			a.logger.Error("user not found", sl.Err(err))

			return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
		}

		a.logger.Error("failed to get user", sl.Err(err))

		return "", fmt.Errorf("%s: %w", op, err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		a.logger.Error("failed to compare password", sl.Err(err))

		return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
	}

	app, err := a.appProvider.GetApp(ctx, appID)
	if err != nil {
		if errors.Is(err, db.ErrAppNotFound) {
			a.logger.Error("app not found", sl.Err(err))

			return "", fmt.Errorf("%s: %w", op, ErrAppNotFound)
		}

		a.logger.Error("failed to get app", sl.Err(err))

		return "", fmt.Errorf("%s: %w", op, err)
	}

	accessToken, err := jwt.NewToken(user, app, a.tokenTTL)
	if err != nil {
		a.logger.Error("failed to generate access token", sl.Err(err))

		return "", fmt.Errorf("%s: %w", op, err)
	}

	return accessToken, nil
}

func (a *AuthService) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	const op = "auth.IsAdmin"
	a.logger.With(
		slog.String("op", op),
		slog.Int64("user_id", userID),
	)

	isAdminStatus, err := a.userProvider.IsAdmin(ctx, userID)
	if err != nil {
		if errors.Is(err, db.ErrUserNotFound) {
			a.logger.Error("user not found", sl.Err(err))

			return false, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}

		a.logger.Error("failed to check admin status for user", sl.Err(err))

		return false, err
	}

	return isAdminStatus, nil
}
