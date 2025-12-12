# Antiplagiarism Service

## Краткое описание
- Набор микросервисов для приёма студенческих работ, хранения файлов, анализа на плагиат и генерации wordcloud.
- Включает сервисы: `filestorage`, `analysis`, `api-gateway`, `wordcloud`.

## Архитектура системы
- Каждый сервис реализован по принципам чистой архитектуры:
  - `internal/domain` — доменные модели и интерфейсы
  - `internal/usecase` — бизнес-логика
  - `internal/infra` / `internal/repository` — конкретные реализации (S3, HTTP clients)
  - `internal/gateway` — транспортный слой (HTTP handlers)

## API
API описано в `api-gateway/postman_collection.json` в виде коллекции для Postman.

## Взаимодействие между сервисами (технические сценарии)
1. Загрузка сабмишна (через `api-gateway`):
   - Клиент отправляет `POST /submissions` (multipart) в `api-gateway`.
   - `api-gateway` пересылает файл в `filestorage` (`POST /upload`).
   - `filestorage` сохраняет файл в S3/MinIO, возвращает `download_url` и метаданные.

2. Анализ похожести:
   - `api-gateway` или внешняя система запрашивает `GET /analysis/:assignment_id`.
   - `analysis` получает метаданные/файлы (через `filestorage`), выполняет сравнение и возвращает отчёт JSON с `similarities`.

3. Генерация wordcloud:
   - Клиент запрашивает `POST /wordcloud` на `api-gateway` или напрямую на `wordcloud`.
   - `wordcloud` генерирует PNG (локально или через QuickChart) и возвращает бинарный ответ.

## Docker и локальная разработка
- В корне проекта есть `docker-compose.yml`, который поднимает все сервисы и MinIO (S3-совместимый).
- - Для работы в локальной среде используется MinIO: убедитесь, что бакет (`S3_BUCKET_NAME`) создан или добавьте инициализацию в `docker-compose`.
- Пример файла переменных: `example.env` (копируйте в `.env` и подставьте значения)

## Быстрый старт (локально)
1. Скопируйте `example.env` в `.env` и откорректируйте при необходимости.
2. Соберите и запустите стек:
```sh
docker compose up -d --build
```
3. Проверьте логи сервисов:
```sh
docker compose logs -f api-gateway
```

## E2E тесты
- В корне проекта есть папка `e2e` с e2e-тестом, который проверяет сценарии через `api-gateway` и сохраняет сгенерированное изображение `wordcloud` в `e2e/e2e-output/`. Там есть вывод тестового файла.

Результат прогона тестов:
![test result](assets/e2e_result.png)

Результат тестового прогона wordcount:
![test wordcloud output](e2e/e2e-output/wordcloud.png)
