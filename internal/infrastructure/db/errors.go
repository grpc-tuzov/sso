package db

import "errors"

// Ошибки слоя данных (приходящих от БД и т.д.)
var (
	ErrUserIsExists = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
	ErrAppNotFound  = errors.New("app not found")
)
