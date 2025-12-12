# FileStorage - сервис хранения файлов

## Краткое описание
- Сервис хранения файлов — принимает загрузки, хранит в S3-совместимом бакете (в локальной разработке — MinIO), отдаёт файлы по ссылкам.
- Организация по чистой архитектуре: `internal/domain`, `internal/repository`, `internal/usecase`, `internal/gateway`.

## Архитектура
- `repository` — реализация доступа к S3 (aws-sdk-go-v2).
- `usecase` — логика работы с сабмишнами (листинг, получение, подготовка ссылок).
- `gateway/http` — HTTP-ручки (gin).

## Переменные окружения
- `MINIO_ENDPOINT` — (опционально) URL MinIO (например, http://localhost:9000).
- `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` — креды для доступа к MinIO/AWS.
- `AWS_REGION` — регион (по умолчанию `eu-north-1`, ни на что не влияет при использовалии MinIO).
- `S3_BUCKET_NAME` — имя бакета для хранения.
- `PORT` — порт сервиса (по умолчанию 8080).

## HTTP API
- `POST /upload` — загрузка файла (multipart), возвращает метаданные и `download_url`.
- `GET /files/*key` — скачивание файла (стриминг).
- `GET /submissions` — список сабмишнов.

## Запуск
1. Подготовьте env (см. example.env).
2. Локально:
```sh
cd filestorage
go run ./cmd/app
```

## Docker
- В `docker-compose.yml` сервис поднимается вместе с MinIO; в dev используются статические креды из `.env`.
