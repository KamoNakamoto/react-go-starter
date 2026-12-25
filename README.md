# React + Go

React, Vite, Echo v5 и SQLite или PostgreSQL. Нужны Node.js 20+ с npm и Go 1.25+.

## Запуск

Из корня проекта выполни

```bash
npm ci
npm run dev:all
```

Открой [регистрацию](http://localhost:5173/register), создай аккаунт и [войди](http://localhost:5173/login). Для пароля нужно от 8 символов до 72 байт. После входа откроется [личный кабинет](http://localhost:5173/profile).

При первом запуске Go скачает зависимости. Дождись ответа [API](http://localhost:5173/api/health). В следующий раз достаточно `npm run dev:all`. Оба сервера останавливаются по Ctrl+C.

- `npm run dev` запускает только React.
- `npm run dev:api` запускает только Go с автоматическим перезапуском.
- Для запуска без Node.js выполни `cd backend`, затем `go run .`. API слушает `127.0.0.1:8080`.

## База данных

Без настроек проект хранит аккаунты в `backend/.local/accounts.db` (SQLite). Данные сохраняются при перезапуске.

Для PostgreSQL создай пустую базу, скопируй `backend/.env.example` в `backend/.env` и заполни строку подключения своими данными. Пример для локального сервера

```dotenv
DATABASE_URL=postgres://postgres:your_password@127.0.0.1:5432/myapp?sslmode=disable
```

Перезапусти серверы. При старте выполняется [001_accounts.sql](backend/sql/migrations/001_accounts.sql). Пользователю БД нужны права на создание таблиц. При ошибке подключения сервер остановится. У SQLite и PostgreSQL отдельные данные, автоматического переноса между ними нет.

## API

Маршруты лежат в [routes.go](backend/routes/routes.go), обработчики в [handlers](backend/handlers), запросы React в [auth.js](src/api/auth.js). Vite пересылает `/api` в Go.

| Запрос | Поля JSON | Ответ |
| --- | --- | --- |
| `POST /api/register` | `name`, `email`, `password` | 201, при повторной регистрации 409 |
| `POST /api/login` | `email`, `password` | 204 и HttpOnly cookie на 7 дней |
| `GET /api/me` | — | 200 и `id`, `name`, `email` или 401 |
| `POST /api/logout` | `{}` | 204, сессия удалена |
| `POST /api/forgot-password` | `email` | 204 |
| `POST /api/reset-password` | `token`, `password` | 204, предыдущие сессии закрыты |

## Сброс пароля

На [странице восстановления](http://localhost:5173/forgot-password) введи почту зарегистрированного аккаунта. Для локальной проверки открой последнее письмо в `backend/.local/outbox/` и перейди по ссылке. Ссылка одноразовая, действует 15 минут. Новый запрос отменяет предыдущую ссылку.

Для отправки писем заполни `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` и `SMTP_FROM` в `backend/.env`. Поддерживаются STARTTLS на порту 587 и TLS на 465. Укажи адрес фронтенда в `APP_URL` и перезапусти сервер. Без `SMTP_HOST` письма остаются только на диске. Не публикуй `.env` и `.local/`.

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

## Проверка

```bash
npm run build
cd backend
go test ./...
go vet ./...
```

## Установка Go на Linux x64 без sudo

Для первой установки в Bash понадобятся `curl` и `tar`. Если `go version` уже показывает Go 1.25 или новее, переходи к запуску. Если папка `~/.local/go` уже существует, не распаковывай архив поверх неё.

```bash
mkdir -p ~/.local
curl -fsSL "https://go.dev/dl/$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1).linux-amd64.tar.gz" | tar -xz -C ~/.local
echo 'export PATH="$HOME/.local/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
go version
```
