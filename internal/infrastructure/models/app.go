package models

// App - приложение-сервис, в котором мы авторизуемся
type App struct {
	ID     int64
	Name   string
	Secret string // приватный ключ для подписи токена для доступа к этому приложению
}
