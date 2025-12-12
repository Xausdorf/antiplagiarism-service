# API Gateway

## Краткое описание
- Лёгкий шлюз, предоставляющий HTTP API для работы с подсистемами: `filestorage`, `analysis`, `wordcloud`.
- Реализован по принципам чистой архитектуры: `internal/domain`, `internal/usecase`, `internal/infra`, `internal/gateway`.

## Назначение
- Принимает пользовательские запросы (загрузка файлов, запрос отчётов, генерация wordcloud) и проксирует/координирует их между микросервисами.

## Конфигурация / env
- `FILE_STORAGE_URL` — URL filestorage (http://filestorage:8080 или локально).
- `ANALYSIS_URL` — URL analysis.
- `WORDCLOUD_URL` — URL wordcloud.
- `PORT` — порт сервиса (по умолчанию 8080).

## HTTP API
- `POST /submissions` — загрузка сабмишна (multipart) → пересылается в filestorage; далее можно инициировать анализ.
- `GET /analysis/:assignment_id` — проксирование запроса в `analysis`.
- `POST /wordcloud` — проксирование запроса в `wordcloud` и возврат PNG.

## Запуск
1. Установите env (см. example.env).
2. Локально:
```sh
cd api-gateway
go run ./cmd/app
```

## Docker
- Обычно запускается через `docker compose` в корне (сборка образа и сетевые алиасы для остальных сервисов).

## Тесты и интеграция
- Есть e2e тесты в корне `e2e` которые используют API Gateway для проверки взаимодействий (см. общий README).
