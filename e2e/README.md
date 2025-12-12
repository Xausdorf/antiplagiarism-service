# E2E тесты

## Требования:
- Установлены `docker` и `docker-compose`
- Установлен `Go` (для запуска тестов)

## Запуск (из корня репозитория):

PowerShell (Windows):
```powershell
.\e2e\run-e2e.ps1
```

Bash (Linux / macOS):
```sh
./e2e/run-e2e.sh
```

## Что делают тесты:
- Ожидают доступности `api-gateway` по `/health` на `http://localhost:8085/health`
- Отправляют POST на `/api/v1/wordcloud` и сохраняют изображение в `e2e-output/wordcloud.png`
- Загружают примеры файлов в `/api/v1/submissions`, затем запрашивают `/api/v1/analysis/test-assignment`

## Выходные артефакты:
- `e2e-output/wordcloud.png` будет создан в корне репозитория, если генерация wordcloud прошла успешно.
