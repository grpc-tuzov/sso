Общая внешняя сеть:
```shell
docker network create auth-grpc-net
```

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