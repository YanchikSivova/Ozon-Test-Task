# URL Shortener Service

Сервис сокращения ссылок, реализованный на Go.

Поддерживает 2 способа хранения:
- in-memory
- PostgreSQL

Тип хранилища выбирается при запуске приложения.

## Возможности:

- создание короткой ссылки;
- получение оригинального URL по короткой ссылке;

## Особенности реализации:

- идемпотентное создание короткой ссылки;
- два варианта хранения данных: in-memory и PostgreSQL;
- выбор типа хранилища при запуске;
- миграции применяются автоматически при запуске PostgreSQL-режима через golang-migrate;
- graceful shutdown;
- контейнеризация с использованием Docker и Docker Compose;
- unit-тесты для основных компонентов приложения.

## Структура проекта:
```text
cmd/app         - точка входа в приложение
internal/       
    config/     - загрузка конфигурации
    dto/        - структуры запросов и ответов API
    handler/    - HTTP-обработчик
    router/     - маршрутизация HTTP-запросов
    service/    - бизнес-логика
    storage/    - реализации хранилища (memory, postgres)
migrations/     - SQL-миграции базы данных
pkg/generator   - генерация коротких ссылок
```

## Требования

- Go 1.25
- Docker

## Запуск локально

```powershell
go mod download
copy .env.example .env
```

### In-memory
```cmd
go run ./cmd/app -storage=memory
```

### PostgreSQL
```cmd
docker compose --profile postgres up postgres
go run ./cmd/app -storage=postgres
```

## Запуск через Docker Compose
### In-memory

```cmd
docker compose --profile memory up --build
```

### PostgreSQL

```cmd
docker compose --profile postgres up --build
```

## API
### Получить короткую ссылку

`POST /short`

Request
```JSON
{
  "url": "https://example.com"
}
```

Response
```JSON
{
  "short_url": "AbCd123456"
}
```

### Получить оригинальную ссылку
`GET /{short}`

Response
```JSON
{
  "url": "https://example.com"
}
```

## Запуск тестов

```cmd
go test ./...
```