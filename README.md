# React + Vite + Go

Минимальный React-фронтенд и Go-бэкенд без сторонних библиотек.

## Фронтенд

Из корня проекта:

```bash
npm install
npm run dev
```

http://localhost:5173

## Бэкенд

В отдельном терминале, из корня проекта (Go 1.22+):

```bash
cd backend
go run .
```

http://localhost:8080/api/hello

## Запрос из React

Vite проксирует запросы /api на Go-сервер во время разработки.

```js
fetch('/api/hello')
  .then(res => res.json())
  .then(data => console.log(data))
```
