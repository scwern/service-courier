# Service Courier

Сервис управления курьерами и распределения заказов на доставку.

Позволяет регистрировать курьеров, управлять их статусами, назначать и отменять доставки. События от сервиса заказов обрабатываются через Kafka.

## Стек

Go, PostgreSQL, Kafka, Docker Compose, Prometheus, Grafana.

Для HTTP используется chi, для PostgreSQL — pgx, для Kafka — Sarama. Миграции выполняются через Goose.

## Особенности реализации

- При назначении заказа выбирается свободный курьер с наименьшим количеством доставок.
- Конкурентное назначение курьеров контролируется на уровне БД через `FOR UPDATE SKIP LOCKED`.
- Повторный запрос на назначение возвращает существующую доставку. Для синхронизации используется advisory lock.
- Время доставки рассчитывается в зависимости от типа транспорта.
- Фоновый worker освобождает курьеров по истечении времени доставки.
- Некорректные события Kafka обрабатываются с использованием DLQ.
- Частота HTTP-запросов ограничивается через Token Bucket.
- При остановке приложения используется graceful shutdown.

## Локальный запуск

Понадобятся Go 1.25.7 или новее, Docker Compose и Goose.

В файле `.env` уже указаны настройки для локального запуска, включая тестовые логины и пароли. Для внешнего окружения необходимо использовать собственные настройки.

Поднять инфраструктуру:

```bash
docker compose up -d
```

Установить Goose, если он ещё не установлен:

```bash
go install github.com/pressly/goose/v3/cmd/goose@v3.27.1
```

Применить миграции:

```bash
goose -dir migrations postgres "postgres://postgres:postgres@localhost:5432/service_courier?sslmode=disable" up
```

Запустить сервис:

```bash
go run ./cmd
```

По умолчанию API доступен на порту 3000.

## API

| Метод | Путь | Описание |
|---|---|---|
| GET | `/courier/{id}` | Получение курьера по ID |
| GET | `/couriers` | Список курьеров |
| POST | `/courier` | Создание курьера |
| PUT | `/courier` | Обновление данных курьера |
| POST | `/delivery/assign` | Назначение доставки |
| POST | `/delivery/unassign` | Отмена назначения |

## Мониторинг

Метрики приложения собираются через Prometheus. Для Grafana подготовлен дашборд. API, метрики, healthcheck и pprof вынесены на отдельные порты.

| Сервис | Адрес |
|---|---|
| API | http://localhost:3000 |
| Grafana | http://localhost:3001 |
| Kafka UI | http://localhost:8081 |
| Prometheus | http://localhost:9090 |
| Метрики | http://localhost:9091/metrics |
| Healthcheck (HEAD) | http://localhost:9093/healthcheck |
| pprof | http://localhost:6060/debug/pprof/ |

## Тестирование

Unit-тесты:

```bash
go test ./...
```

Интеграционные тесты с PostgreSQL:

```bash
docker compose up -d postgres_test
go test -tags=integration ./...
```

Проверка на гонки данных:

```bash
go test -race ./...
```

Проверка кода линтером и запуск unit- и интеграционных тестов автоматизированы через GitHub Actions.
