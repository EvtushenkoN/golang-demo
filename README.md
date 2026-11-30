# golang-demo — Telegram dice roller

[Русский](#русский) · [English](#english)

---

## Русский

Telegram-бот для бросков кубиков в настольных ролевых играх, написанный на Go. Учебный и демонстрационный проект: небольшой сервис с чёткими границами между транспортом, адаптером платформы и бизнес-логикой.

**Попробовать бота:** [@kronin_dicebot](https://t.me/kronin_dicebot)

### Команды

```
/roll 4d6        — 4 кубика по 6 граней
/roll 4d6dl1     — сбросить 1 наименьший
/roll 6d6x       — взрыв: максимум добавляет ещё один кубик
/roll 4д6dl1x    — русская «д» тоже работает
```

Пример ответа: `🎲 4d6dl1x: (1), 4, 5, 6!, 1 = 16`, где `6!` — взорвавшийся кубик, а `(1)` — сброшенный.

Порядок модификаторов фиксирован: `NdM[dlK][x]`. Ограничения: от 1 до 100 кубиков, от 2 до 1000 граней, не больше 100 взрывов за бросок.

### Локальный запуск в Docker

```bash
docker build -t dicebot .
docker run --rm -p 8080:8080 -e TG_SECRET=local_secret dicebot
```

Проверка, что сервис жив:

```bash
curl localhost:8080/healthz
# ok
```

Локально Telegram не может достучаться до вашего компьютера, поэтому вебхук можно вызвать вручную, отправив апдейт так же, как это делает Telegram:

```bash
curl -X POST localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Telegram-Bot-Api-Secret-Token: local_secret" \
  -d '{"update_id":1,"message":{"message_id":1,"from":{"id":1,"is_bot":false,"first_name":"Test"},"chat":{"id":1,"type":"private"},"date":0,"text":"/roll 4d6dl1x"}}'
```

В ответе придёт вызов метода, который Telegram выполнил бы от имени бота:

```json
{"method":"sendMessage","chat_id":1,"text":"🎲 4d6dl1x: (2), 3, 6!, 5, 4 = 18"}
```

Без заголовка с секретом или с неверным секретом сервис ответит `403`.

### Переменные окружения

| Переменная | Обязательна | По умолчанию | Назначение |
|---|---|---|---|
| `TG_SECRET` | да | — | `secret_token` вебхука: строка из `A-Z a-z 0-9 _ -`, до 256 символов |
| `PORT` | нет | `8080` | порт HTTP-сервера (Render задаёт его сам) |
| `SHUTDOWN_TIMEOUT` | нет | `10s` | время на graceful shutdown |
| `GIN_MODE` | нет | `debug` | `release` для продакшена |

### Свой бот

1. Создайте бота у [@BotFather](https://t.me/BotFather) и получите токен.
2. Разверните сервис по публичному HTTPS-адресу (например, на Render) с переменной `TG_SECRET`.
3. Зарегистрируйте вебхук:

```bash
curl -X POST "https://api.telegram.org/bot<TOKEN>/setWebhook" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://<your-host>/webhook","secret_token":"<TG_SECRET>","allowed_updates":["message"]}'
```

### Структура проекта

```
cmd/bot/            точка входа: конфиг, сборка зависимостей, сервер, graceful shutdown
internal/
  config/           чтение и валидация переменных окружения
  httpapi/          общий HTTP-сервер на gin: /healthz, логирование запросов, recovery
  telegram/         адаптер Telegram: типы Bot API, проверка секрета, вебхук,
                    перевод Update ↔ внутренний формат
  message/          внутренний формат сообщений, не зависящий от платформы
  commands/         разбор команд и диспетчер: /roll → обработчик → ответ
  dice/             домен: нотация NdM, взрыв, сброс, валидация
```

Зависимости направлены внутрь: `telegram → message ← commands → dice`. Ядро (`commands`, `dice`, `message`) ничего не знает ни о gin, ни о Telegram. `telegram` и `commands` не импортируют друг друга: адаптер объявляет у себя интерфейс `Handler`, а связывает их только `cmd/bot/main.go`. Чтобы добавить новую платформу, достаточно написать рядом ещё один адаптер, ядро при этом не меняется.

Ответ отправляется прямо в теле ответа на вебхук (`{"method":"sendMessage", ...}`), поэтому токен бота серверу пока не нужен.

---

## English

A Telegram bot for tabletop RPG dice rolls, written in Go. A learning and portfolio project: a small service with clear boundaries between transport, the platform adapter and business logic.

**Try the bot:** [@kronin_dicebot](https://t.me/kronin_dicebot)

### Commands

```
/roll 4d6        — four six-sided dice
/roll 4d6dl1     — drop the lowest die
/roll 6d6x       — exploding: a max roll adds another die
/roll 4д6dl1x    — the Cyrillic "д" works too
```

Example reply: `🎲 4d6dl1x: (1), 4, 5, 6!, 1 = 16`, where `6!` is an exploded die and `(1)` is a dropped one.

Modifier order is fixed: `NdM[dlK][x]`. Limits: 1–100 dice, 2–1000 sides, at most 100 explosions per roll.

### Running locally in Docker

```bash
docker build -t dicebot .
docker run --rm -p 8080:8080 -e TG_SECRET=local_secret dicebot
```

Check that the service is up:

```bash
curl localhost:8080/healthz
# ok
```

Telegram can't reach your machine locally, so call the webhook yourself with an update shaped like the ones Telegram sends:

```bash
curl -X POST localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Telegram-Bot-Api-Secret-Token: local_secret" \
  -d '{"update_id":1,"message":{"message_id":1,"from":{"id":1,"is_bot":false,"first_name":"Test"},"chat":{"id":1,"type":"private"},"date":0,"text":"/roll 4d6dl1x"}}'
```

The response is the method call Telegram would execute on the bot's behalf:

```json
{"method":"sendMessage","chat_id":1,"text":"🎲 4d6dl1x: (2), 3, 6!, 5, 4 = 18"}
```

A missing or wrong secret header gets `403`.

### Environment variables

| Variable | Required | Default | Purpose |
|---|---|---|---|
| `TG_SECRET` | yes | — | webhook `secret_token`: `A-Z a-z 0-9 _ -`, up to 256 chars |
| `PORT` | no | `8080` | HTTP port (Render sets it) |
| `SHUTDOWN_TIMEOUT` | no | `10s` | graceful shutdown timeout |
| `GIN_MODE` | no | `debug` | set to `release` in production |

### Your own bot

1. Create a bot with [@BotFather](https://t.me/BotFather) and get its token.
2. Deploy the service on a public HTTPS host (e.g. Render) with `TG_SECRET` set.
3. Register the webhook:

```bash
curl -X POST "https://api.telegram.org/bot<TOKEN>/setWebhook" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://<your-host>/webhook","secret_token":"<TG_SECRET>","allowed_updates":["message"]}'
```

### Project layout

```
cmd/bot/            entry point: config, wiring, server, graceful shutdown
internal/
  config/           reads and validates environment variables
  httpapi/          shared gin HTTP server: /healthz, request logging, recovery
  telegram/         Telegram adapter: Bot API types, secret check, webhook,
                    Update ↔ internal format translation
  message/          platform-independent message format
  commands/         command parsing and dispatcher: /roll → handler → reply
  dice/             domain: NdM notation, exploding, dropping, validation
```

Dependencies point inward: `telegram → message ← commands → dice`. The core (`commands`, `dice`, `message`) knows nothing about gin or Telegram. `telegram` and `commands` don't import each other: the adapter declares its own `Handler` interface, and only `cmd/bot/main.go` wires them together. A new platform is another adapter next to `telegram`; the core stays unchanged.

Replies go back in the webhook response body (`{"method":"sendMessage", ...}`), so the server doesn't need the bot token yet.
