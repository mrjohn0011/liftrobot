# LiftRobot

LiftRobot is a physical loading robot prototype that can pick up an object autonomously. [Watch the autonomous pickup demo](https://drive.google.com/file/d/1CwuvvfPwWTWN0r2HLZNgS1tsvDh78fHb/view?usp=drivesdk).

## What I'm building next

I'm developing an MCP server to connect LiftRobot to Grok. The first experiment is a simple pickup-and-place task: can Grok choose the next high-level action, verify the result, and ask for help if it can't proceed? The robot's controller will handle motion and enforce safety limits.

I plan to record completed cycles, why runs stop, and when human help is needed, then share concrete examples from hardware tests.

## ESP32 Robot Server

Сервер для управления роботом через браузер. Фронтенд проксируется через Tailscale Funnel и доступен по публичному HTTPS-адресу.

## Требования

- [Docker](https://docs.docker.com/get-docker/) с плагином Compose
- Аккаунт [Tailscale](https://tailscale.com) (только для prod)

---

## Режим разработки

Dev-окружение поднимает сервер и мок-робот (эмулирует ESP32). Tailscale не нужен.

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
- Мок-робот подключается автоматически и отвечает на все команды управления

**Кнопки скриптов (`find_marker`/`grab`/`deliver`) не работают в этом окружении** — они требуют подключённую камеру (`script: camera is offline` в логах сервера), а мок-робот камеру не эмулирует. Для реальной камеры нужна физическая ESP32-CAM (env `esp32cam`), подключающаяся к серверу по `/cam/ws`.

### Мок-робот: интерактивное подтверждение движения

По умолчанию мок-робот завершает команды движения/каретки автоматически, по таймауту. Флаг `-interactive` меняет это: команды `forward`/`backward`/`left`/`right`/`carriage_up`/`carriage_down` не завершаются сами — мок-робот печатает команду в консоль и ждёт нажатия **Enter**, прежде чем отправить `idle`. Это полезно для отладки скриптов на реальном стенде: пока робот "занят", можно руками привести систему в нужное состояние, а потом подтвердить.

Флаг требует настоящего интерактивного терминала (stdin с tty) — поэтому запускай mock_robot **локально**, а не как сервис в `docker-compose.dev.yml` (там нет удобного доступа к stdin в foreground-режиме `up`):

```bash
# Терминал 1 — server (и, при необходимости, mock-robot) в Docker;
# если тестируешь интерактивный мок-робот, не поднимай сервис mock-robot из compose
docker compose -f docker-compose.dev.yml up -d --build server

# Терминал 2 — мок-робот локально, в foreground
cd backend
go run ./cmd/mock_robot -interactive

# Терминал 3 — фронтенд
cd frontend && npm run dev
```

Открой [http://localhost:5173](http://localhost:5173), нажми, например, "вперёд" — в терминале 2 появится `>>> ROBOT: forward ... — press Enter when done...`, а UI будет показывать не-idle статус. Нажми Enter в терминале 2, чтобы подтвердить и вернуть robot в `idle`.

Команда `servo` подтверждения не требует и обрабатывается сразу.

#### Реальный серво через Arduino Uno

Мок-робот умеет пробрасывать команды `servo` на настоящий сервопривод камеры, подключённый к Arduino Uno по USB (скетч [src/servo_uno.cpp](src/servo_uno.cpp), env `[env:uno]` в [platformio.ini](platformio.ini)). Прошей Uno один раз: `pio run -e uno -t upload`. Затем запусти mock_robot с флагом `-servo-port`:

```bash
go run ./cmd/mock_robot -interactive -servo-port /dev/tty.usbmodemXXXX
```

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

### Debug-логи (детекция маркера, скрипты grab/deliver/find_marker)

Обычные логи сервера (`docker compose logs`) показывают только старт/остановку скриптов и ошибки. Для диагностики того, почему маркер не определяется или скрипт захвата не попадает в цель, есть отдельный подробный лог, включаемый переменной окружения `ROBOT_DEBUG`. Он показывает каждый этап: результат ArUco-детекции по каждому кадру (сколько candidates нашёл детектор, отфильтрованные/дублирующиеся ID, провалы `SolvePnP`), покадровое решение approach-цикла (dx/dy/distance/angle маркера, какая команда отправлена роботу), и попытки сканирования/акквизиции в `find_marker`.

Включить, добавив переменную окружения сервису `server` в используемый compose-файл (`docker-compose.yml` для prod, `docker-compose.dev.yml`/`docker-compose.local.yml` для dev):

```yaml
services:
  server:
    environment:
      - ROBOT_DEBUG=1
```

и пересоздать контейнер (`docker compose up -d --build server`).

Лог пишется в `/dev/shm/robot-debug.log` внутри контейнера — это RAM-диск (tmpfs), не microSD-карта, поэтому подробное логирование не изнашивает флешку на Raspberry Pi. Все compose-файлы уже монтируют `/dev/shm` с лимитом 32MB. Лог не переживает перезапуск контейнера.

Формат строки: `2026-09-23 14:02:11.123 [tag] message`, где `tag` — имя функции/подсистемы (например `vision.DetectMarkers`, `script.alignToMarker`, `camera-detect`).

Забрать лог из контейнера:

```bash
docker compose exec server cat /dev/shm/robot-debug.log > robot-debug.log
```

Чтобы писать в постоянный файл вместо tmpfs (например, для сохранения между запусками), переопредели путь через `ROBOT_DEBUG_LOG_FILE` — но учти, что тогда запись пойдёт на карту:

```yaml
    environment:
      - ROBOT_DEBUG=1
      - ROBOT_DEBUG_LOG_FILE=/app/robot-debug.log
```
