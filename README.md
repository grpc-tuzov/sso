Общая внешняя сеть:
```shell
docker network create auth-grpc-net
```

### Database

Запуск БД
```shell
docker-compose -f docker-compose.base.yaml up -d
```

Создание новой миграции
```shell
task migrate-create NAME={migration_name}
```

Запуск миграции
```shell
docker-compose -f docker-compose.migration.yaml run --rm migrate-up
```

Откат миграции (с шагом отката 1)
```shell
STEPS=1 docker-compose -f docker-compose.migration.yaml run --rm migrate-down
```

### Auth App

Запуск Auth Service (с gRPC сервером)
```shell
docker-compose -f docker-compose.dev.yaml up --build -d
```
Удаление контейнера Auth Service
```shell
docker-compose -f docker-compose.dev.yaml down
```


### Tests

Запуск тестового Auth Service
```shell
docker-compose -f docker-compose.tests.yaml up --build -d
```
Удаление контейнера Auth Service
```shell
docker-compose -f docker-compose.tests.yaml down
```

Запуск функ. тестов для auth:
```shell
go test -v ./tests/
```
