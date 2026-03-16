# URL Shortener

Простой сервис на Go для сокращения ссылок с хранением данных в PostgreSQL.

## Что умеет

- принимать длинную ссылку
- генерировать короткий код
- сохранять пару `url -> code` в PostgreSQL
- перенаправлять по короткой ссылке на исходный URL

## Стек

Go, PostgreSQL, `net/http`, `database/sql`, `github.com/lib/pq`

## Запуск

### 1. Запустить PostgreSQL

Нужна база данных `mydb` и пользователь `postgres` с паролем `postgres`.

### 2. Запустить проект

```bash
go run .
```

## API

### POST /shorten
Принимает JSON:

```json
{"url":"https://google.com"}
```
Возвращает JSON:
```json
{"url":"https://google.com","key":"abc123XYZ"}
```

### GET /go/{key}
Делает редирект на исходную ссылку