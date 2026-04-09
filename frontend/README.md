# Frontend — Robot Control UI

React + TypeScript + Vite. Фронтенд управления роботом.

## Разработка

```bash
npm install
npm run dev   # http://localhost:5173
```

WebSocket-проксирование `/ui` и `/robot` настроено в [vite.config.ts](vite.config.ts) на `localhost:8000`. Бэкенд должен быть запущен (см. корневой README).

## Сборка

```bash
npm run build   # dist/
```

Сборка встраивается в Docker-образ автоматически через многоступенчатый Dockerfile в корне проекта.
