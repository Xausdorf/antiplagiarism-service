# Wordcloud - сервис генерации облака слов

## Краткое описание
- Сервис для генерации облаков слов. Может проксировать запросы к QuickChart или генерировать картинку локально.
- Структура — чистая архитектура (`internal/domain`, `internal/usecase`, `internal/infra`, `internal/gateway`).

## API
- `POST /api/v1/wordcloud` — принимает JSON с текстом/словами и возвращает PNG изображения.

## Конфигурация
- `QUICKCHART_URL` — (опционально) URL quickchart.
- `PORT` — порт сервиса (по умолчанию 8082).

## Запуск
1. Установите env (см. example.env).
2. Локально:
```sh
cd wordcloud
go run ./cmd/app
```

## Docker
- Сервис контейнеризируется и запускается через `docker compose`.
