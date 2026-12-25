# React + Vite + Go

Фронтенд на React, API на Echo v5, PostgreSQL через pgxpool. Для работы без базы достаточно Node.js с npm и Go 1.25+.

## Установка Go на Linux x64 без sudo

Для первой установки в Bash понадобятся `curl` и `tar`. Если `go version` уже показывает Go 1.25 или новее, переходи к запуску. Если папка `~/.local/go` уже существует, не распаковывай архив поверх неё.

```bash
mkdir -p ~/.local
curl -fsSL "https://go.dev/dl/$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1).linux-amd64.tar.gz" | tar -xz -C ~/.local
echo 'export PATH="$HOME/.local/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
go version
```

## Запуск

В корне проекта установи зависимости и запусти оба сервера.

```bash
npm ci
npm run dev:all
```

В следующий раз достаточно `npm run dev:all`. При первом запуске Go скачает модули. После сохранения `.go` или `.sql` сервер пересобирается автоматически. Остановка — Ctrl+C.

- [React](http://localhost:5173/) пока показывает пустую страницу.
- [GET /api/hello](http://localhost:5173/api/hello) возвращает `{"message":"Hello from Go!"}` через прокси Vite.
- [GET /api/health](http://localhost:5173/api/health) проверяет API и подключение к базе. Без базы ожидай `{"status":"ok","database":"disabled"}`.

Для отдельного запуска Vite используй `npm run dev`.

## Запуск только бэкенда

Выполни из корня проекта в отдельном терминале. Для этого варианта нужен только Go.

```bash
cd backend
go mod download
go run .
```

Проверь ответ на http://127.0.0.1:8080/api/hello. Для запуска с автоперезапуском используй `npm run dev:api` из корня проекта после `npm ci`.

## Как добавить маршрут

1. Создай файл в `backend/handlers/`, например `ping.go`.

```go
package handlers

import (
    "net/http"

    "github.com/labstack/echo/v5"
)

func (h *Handler) Ping(c *echo.Context) error {
    return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
```

2. Внутри `Register` в `backend/routes/routes.go` добавь `api.GET("/ping", h.Ping)`. Группа уже добавляет префикс `/api`.
3. Открой http://localhost:5173/api/ping или вызови `fetch('/api/ping')` из React. В режиме разработки Vite пересылает запросы в Echo.

## PostgreSQL по желанию

Скопируй `backend/.env.example` в `backend/.env`. Раскомментируй `DATABASE_URL` и укажи данные существующей базы. После изменения `.env` перезапусти оба сервера. Порт Go и цель прокси Vite задаются одной переменной `API_PORT`. Файл `.env` исключён из Git.

Если строка подключения задана, при старте Go проверяет доступность PostgreSQL. При успешном подключении `/api/health` вернёт `"database":"ok"`. Если база отключится во время работы, этот маршрут вернёт HTTP 503.

- `backend/db/postgres.go` создаёт пул. В обработчиках он доступен через `h.DB`. Без настройки базы `h.DB == nil`.
- `backend/models/` содержит структуры для данных и JSON.
- `backend/sql/queries/` содержит SQL-запросы. Добавляй их в `queries.go` через `//go:embed` по примеру `health.sql`. Пример вызова есть в `handlers/handlers.go`. Передавай значения параметрами `$1`, `$2`.
- `backend/sql/migrations/` предназначена для изменений схемы. Применяй файлы вручную по порядку, например в pgAdmin. При старте сервер не меняет таблицы.

## Проверки

```bash
npm run build
cd backend
go test ./...
go vet ./...
```
