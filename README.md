# ESP32 Robot Server

Сервер для управления роботом через браузер. Фронтенд проксируется через Tailscale Funnel и доступен по публичному HTTPS-адресу.

## Требования

- [Docker](https://docs.docker.com/get-docker/) с плагином Compose
- Аккаунт [Tailscale](https://tailscale.com)

---

## Запуск с нуля (после git clone)

### 1. Создай файл `.env`

```bash
cp .env.example .env
```

Открой `.env` и вставь свой Tailscale auth key:

```
TS_AUTHKEY=tskey-auth-xxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Ключ создаётся на странице [login.tailscale.com/admin/settings/keys](https://login.tailscale.com/admin/settings/keys).
**Важно:** выбери тип **Reusable** (многоразовый), иначе ключ инвалидируется после первого запуска и контейнер не сможет переавторизоваться после перезапуска.

### 2. Запусти контейнеры

```bash
docker compose up -d --build
```

Флаг `--build` нужен только при первом запуске или после изменений в коде. При обычном старте достаточно:

```bash
docker compose up -d
```

### 3. Выпусти TLS-сертификат

После первого запуска необходимо вручную выпустить сертификат для Tailscale Funnel:

```bash
docker compose exec tailscale tailscale cert server.diplodocus-cobra.ts.net
```

Без этого шага HTTPS-соединение будет обрываться (`ERR_CONNECTION_CLOSED`). Выполняется один раз — сертификат сохраняется в volume `tailscale-state` и автоматически обновляется.

### 4. Открой интерфейс

После запуска фронтенд доступен по адресу:

```
https://server.diplodocus-cobra.ts.net
```

---

## Режим разработки (без Tailscale)

Для локальной разработки без RPI и Tailscale используй `docker-compose.dev.yml`. Он поднимает сервер, go2rtc и мок-робот, который эмулирует ESP32.

```bash
docker compose -f docker-compose.dev.yml up --build
```

- Фронтенд: [http://localhost:8000](http://localhost:8000)
- go2rtc: [http://localhost:1984](http://localhost:1984)
- Мок-робот подключается автоматически и отвечает на все команды управления

---

## Логи для отладки

Все контейнеры сразу:

```bash
docker compose logs -f
```

Только сервер:

```bash
docker compose logs -f server
```

Только Tailscale:

```bash
docker compose logs -f tailscale
```

Статус Tailscale Serve/Funnel:

```bash
docker compose exec tailscale tailscale serve status
```

---

## go2rtc — просмотр потоков и подключений

go2rtc предоставляет веб-интерфейс на порту 1984. После запуска контейнеров открой [http://localhost:1984](http://localhost:1984) — там видны все зарегистрированные потоки, подключённые клиенты и статус камеры.

Логи go2rtc:

```bash
docker compose logs -f go2rtc
```

---

## Локальная разработка фронтенда

Dev-сервер Vite с hot reload запускается отдельно от Docker.

### 1. Убедись, что бэкенд запущен в Docker

```bash
docker compose up -d
```

### 2. Запусти dev-сервер фронтенда

```bash
cd frontend
npm install
npm run dev
```

Фронтенд откроется на [http://localhost:5173](http://localhost:5173).

WebSocket-подключения (`/ui`, `/robot`) автоматически проксируются на `localhost:8000` — конфигурация прокси в [frontend/vite.config.ts](frontend/vite.config.ts).
