# ESP32 Robot Server

Сервер для управления роботом через браузер. Фронтенд проксируется через Tailscale Funnel и доступен по публичному HTTPS-адресу.

## Требования

- [Docker](https://docs.docker.com/get-docker/) с плагином Compose
- Аккаунт [Tailscale](https://tailscale.com) (только для prod)

---

## Режим разработки

Dev-окружение поднимает сервер, go2rtc и мок-робот (эмулирует ESP32). Tailscale не нужен.

### Через VS Code Tasks

Открой палитру команд `⇧⌘P` → **Tasks: Run Task**:

| Task | Действие |
|---|---|
| **Dev: Up** | Собрать и запустить все контейнеры |
| **Dev: Rebuild frontend** | Пересобрать фронтенд и перезапустить сервер |
| **Dev: Down** | Остановить все контейнеры |

### Через терминал

```bash
# Запуск (с пересборкой)
docker compose -f docker-compose.dev.yml up --build

# Пересборка только фронтенда (без остановки остальных контейнеров)
docker compose -f docker-compose.dev.yml build --no-cache server
docker compose -f docker-compose.dev.yml up -d --no-deps server

# Остановка
docker compose -f docker-compose.dev.yml down
```

После запуска:

- Фронтенд: [http://localhost:8000](http://localhost:8000)
- go2rtc: [http://localhost:1984](http://localhost:1984)
- Мок-робот подключается автоматически и отвечает на все команды управления

### Локальный dev-сервер фронтенда (hot reload)

Запусти бэкенд в Docker, затем:

```bash
cd frontend
npm install
npm run dev
```

Фронтенд откроется на [http://localhost:5173](http://localhost:5173). WebSocket-подключения (`/ui`, `/robot`) автоматически проксируются на `localhost:8000` — конфигурация в [frontend/vite.config.ts](frontend/vite.config.ts).

---

## Продакшн (с Tailscale)

### 1. Создай файл `.env`

```bash
cp .env.example .env
```

Открой `.env` и вставь свой Tailscale auth key:

```
TS_AUTHKEY=tskey-auth-xxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Ключ создаётся на странице [login.tailscale.com/admin/settings/keys](https://login.tailscale.com/admin/settings/keys).
**Важно:** выбери тип **Reusable** (многоразовый), иначе ключ инвалидируется после первого запуска.

### 2. Запусти контейнеры

Через VS Code Tasks (`⇧⌘P` → **Tasks: Run Task**):

| Task | Действие |
|---|---|
| **Prod: Up** | Собрать и запустить prod-контейнеры |
| **Prod: Down** | Остановить prod-контейнеры |

Или через терминал:

```bash
# Первый запуск (с пересборкой)
docker compose up -d --build

# Обычный старт
docker compose up -d

# Остановка
docker compose down
```

### 3. Выпусти TLS-сертификат (один раз)

```bash
docker compose exec tailscale tailscale cert server.diplodocus-cobra.ts.net
```

Без этого шага HTTPS-соединение будет обрываться (`ERR_CONNECTION_CLOSED`). Сертификат сохраняется в volume `tailscale-state` и автоматически обновляется.

### 4. Открой интерфейс

```
https://server.diplodocus-cobra.ts.net
```

---

## Логи

```bash
# Все контейнеры
docker compose -f docker-compose.dev.yml logs -f

# Только сервер
docker compose -f docker-compose.dev.yml logs -f server

# Статус Tailscale (prod)
docker compose exec tailscale tailscale serve status
```

---

## go2rtc

Веб-интерфейс на порту 1984 — видны все потоки, подключённые клиенты и статус камеры: [http://localhost:1984](http://localhost:1984).

```bash
docker compose -f docker-compose.dev.yml logs -f go2rtc
```
