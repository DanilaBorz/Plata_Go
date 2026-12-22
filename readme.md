# Plata Currency Quotes

Асинхронный HTTP-сервис на Go для обновления валютных котировок. Клиент создаёт задачу, сервис сразу отвечает её идентификатором, а фоновый worker получает курс и сохраняет результат в PostgreSQL.

Поддерживаемые валюты: `USD`, `EUR`, `MXN`. Источник цен — [ExchangeRate-API](https://www.exchangerate-api.com/) ([документация открытого API](https://www.exchangerate-api.com/docs/free)). Открытый endpoint не требует API-ключа, обновляется раз в сутки и ограничивает частоту запросов.

Цена `price` обрабатывается в Go с помощью `decimal.Decimal` и хранится в PostgreSQL как `DECIMAL(24, 12)` — до 12 цифр до запятой и до 12 после неё. Курс поставщика округляется до 12 знаков после запятой перед сохранением; нулевые, отрицательные и не помещающиеся в этот формат значения отклоняются. В JSON API `price` передаётся как число, поэтому для сохранения всех цифр клиенту нужен парсер с поддержкой точных десятичных чисел.

## Оглавление

- [Как это работает](#как-это-работает)
- [Быстрый старт](#быстрый-старт)
- [Попробовать API](#попробовать-api)
- [Контракт API](#контракт-api)
- [Детали реализации](#детали-реализации)
- [Конфигурация](#конфигурация)
- [Команды разработки](#команды-разработки)
- [Проверки и покрытие](#проверки-и-покрытие)
- [Структура проекта](#структура-проекта)

## Как это работает

```text
Клиент ──POST──► HTTP API ──► PostgreSQL queue ──► background worker ──► ExchangeRate-API
                    │              │                     │
                    └── 202 + id ◄─┴── статус/цена ──────┘
```

1. Клиент отправляет валютную пару и `Idempotency-Key`.
2. API сохраняет задачу со статусом `queued` и немедленно отвечает `202 Accepted`.
3. Один из workers атомарно забирает задачу, получает цену во внешнем API и сохраняет результат.
4. Клиент читает статус по `update_id` либо получает последнюю успешную цену для пары.

Статусы задачи: `queued` → `processing` → `succeeded` или `failed`.

## Быстрый старт

Требуются Go, Docker с работающим Docker Compose, GNU Make и Goose CLI. Проекту нужен Go 1.26.0 или новее. Если установлен более старый Go с поддержкой `GOTOOLCHAIN=auto`, он может автоматически скачать нужный toolchain из `go.mod`.

```bash
cp .env.example .env
go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
export PATH="$(go env GOPATH)/bin:$PATH"
make up
```

Команда `export` добавляет установленный `goose` в `PATH` текущего терминала. `make up` поднимает PostgreSQL, применяет миграции и запускает сервис. После старта проверьте его в другом терминале:

```bash
curl http://localhost:8080/ping
# {"message":"pong"}
```

Если порт PostgreSQL `5432` занят локальной БД, либо остановите её, либо поменяйте `POSTGRES_PORT` и `GOOSE_DBSTRING` в `.env` на свободный порт.

## Попробовать API

Во всех командах ниже предполагается запущенный сервис на `http://localhost:8080`.

### Проверить готовность

```bash
curl -i http://localhost:8080/ping
curl -I http://localhost:8080/healthcheck
```

Первый запрос вернёт JSON с `pong`, второй — `204 No Content`.

### Запросить обновление EUR/MXN

```bash
curl -i \
  -X POST http://localhost:8080/v1/quote-updates \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-eur-mxn-1' \
  -d '{"pair":"EUR/MXN"}'
```

Ожидаемый ответ — `202 Accepted`. Для каждого нового обновления используйте новый ключ: повтор уже использованного ключа вернёт существующую задачу и не запросит курс заново. Скопируйте поле `update_id` из тела ответа:

```json
{
  "update_id": "7e0f3931-9319-4c95-9ae8-029bf498264b",
  "pair": "EUR/MXN",
  "status": "queued",
  "created_at": "2026-12-18T12:00:00Z",
  "updated_at": "2026-12-18T12:00:00Z"
}
```

### Узнать результат задачи

Подставьте полученный идентификатор вместо примера в первой строке. Сразу после создания статус может быть `queued` или `processing`; после успешной обработки появится `price` и статус `succeeded`.

```bash
UPDATE_ID='7e0f3931-9319-4c95-9ae8-029bf498264b'
curl "http://localhost:8080/v1/quote-updates/$UPDATE_ID"
```

### Получить последнюю цену

```bash
curl 'http://localhost:8080/v1/quotes/latest?pair=EUR/MXN'
```

Пример успешного ответа:

```json
{
  "pair": "EUR/MXN",
  "price": 21.8472,
  "updated_at": "2026-12-18T12:00:04Z",
  "update_id": "7e0f3931-9319-4c95-9ae8-029bf498264b"
}
```

### Проверить идемпотентность

Повторите запрос создания с тем же ключом и той же парой. Сервис вернёт исходную задачу, а в заголовках появится `Idempotency-Replayed: true`.

```bash
curl -i \
  -X POST http://localhost:8080/v1/quote-updates \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-eur-mxn-1' \
  -d '{"pair":"EUR/MXN"}'
```

Если использовать этот же ключ для другой пары, API ответит `409 Conflict`:

```bash
curl -i \
  -X POST http://localhost:8080/v1/quote-updates \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-eur-mxn-1' \
  -d '{"pair":"USD/MXN"}'
```

## Контракт API

| Метод | Путь | Ответ | Назначение |
| --- | --- | --- | --- |
| `POST` | `/v1/quote-updates` | `202` | Поставить обновление котировки в очередь. |
| `GET` | `/v1/quote-updates/{update_id}` | `200` | Получить состояние и результат конкретной задачи. |
| `GET` | `/v1/quotes/latest?pair=EUR/MXN` | `200` | Получить последнюю успешную цену пары. |
| `GET` | `/ping` | `200` | Быстро проверить доступность HTTP-сервера. |
| `HEAD` | `/healthcheck` | `204` | Проверить, что процесс сервиса запущен. |

`POST /v1/quote-updates` требует заголовок `Idempotency-Key`: непустую ASCII-строку длиной до 128 символов. Некорректные данные возвращают `400`, слишком большое тело — `413`, задача или цена не найдены — `404`.

Полная спецификация OpenAPI 3.1 находится в [api/openapi.yaml](api/openapi.yaml).

### Ограничение запросов

Для `/v1` действует ограничение по IP-адресу подключившегося клиента: корзина вмещает до 10 запросов и пополняется на один запрос в секунду. Лимит общий для всех маршрутов `/v1`; `/ping` и `/healthcheck` в него не входят. При превышении возвращаются `429 Too Many Requests`, JSON-ошибка и заголовок `Retry-After` с ожиданием в секундах. Повторяйте запрос после этого интервала.

Проверить ограничение можно серией запросов без создания новых задач:

```bash
for i in $(seq 1 12); do
  curl -s -o /dev/null -w '%{http_code}\n' 'http://localhost:8080/v1/quotes/latest?pair=EUR/MXN'
done
```

При достаточно быстрых запросах после исчерпания корзины появится код `429`. До этого возможен `200` или `404` — в зависимости от того, есть ли сохранённая котировка.

Состояние корзин хранится в памяти каждого процесса, сбрасывается при перезапуске и не синхронизируется между экземплярами. Неактивные записи удаляются; размер таблицы ограничен 10 000 клиентов. Если свободного места нет, новый клиент получит `503 Service Unavailable` с `Retry-After`.

IP берётся из адреса непосредственного соединения (`RemoteAddr`), без доверия к `X-Forwarded-For`. За обратным прокси или NAT несколько клиентов могут делить одну корзину; для определения исходного IP нужна отдельная настройка доверенных прокси.

## Детали реализации

### Устойчивая очередь в PostgreSQL

Задачи хранятся в таблице `quote_updates`, а не в памяти процесса. Это означает, что перезапуск приложения не теряет уже принятые обновления.

- Worker выбирает только готовую задачу через `FOR UPDATE SKIP LOCKED`, поэтому несколько workers не возьмут одну запись одновременно.
- При захвате задаче выдаются `lease_token` и `lease_until`; запись переводится в `processing` и увеличивает `attempts`.
- Если процесс завершился во время запроса к провайдеру, lease истекает, и другой worker может безопасно забрать задачу повторно.
- Успех сохраняет `price` и статус `succeeded`. Ошибка планирует повтор с экспоненциальной задержкой до `WORKER_MAX_ATTEMPTS`; затем задача получает статус `failed`.
- Изменение состояния проверяет `lease_token`, поэтому устаревший worker не может перезаписать более новый результат.

### Идемпотентность

На `idempotency_key` есть уникальное ограничение БД. Повтор той же пары с тем же ключом возвращает первоначальный `update_id`; повтор ключа с другой парой возвращает `409 Conflict`. Это безопасно для клиентских ретраев при сетевых сбоях.

### Слои приложения

- HTTP handlers валидируют транспортные данные и формируют JSON-ответы.
- Service layer валидирует доменные сущности и запускает сценарии работы с котировками.
- Repository инкапсулирует PostgreSQL и очередь.
- Gateway запрашивает таблицу курсов базовой валюты в ExchangeRate-API и выбирает из неё курс валюты котировки.
- Workers запускаются вместе с приложением и корректно останавливаются при `SIGINT`/`SIGTERM`.

## Конфигурация

Скопируйте `.env.example` в `.env`; сам `.env` исключён из Git и Docker build context. Для контейнера приложения Compose переопределяет `POSTGRES_HOST=postgres`, а для Goose с хоста в `.env` используется `localhost`. Если `.env` сохранился от прежней версии проекта, замените старые `QUOTE_PROVIDER_BASE_URL` и `QUOTE_PROVIDER_TIMEOUT` на `EXCHANGE_API_BASE_URL` и `EXCHANGE_API_TIMEOUT` из примера.

| Переменная | Описание |
| --- | --- |
| `POSTGRES_HOST`, `POSTGRES_PORT` | Адрес PostgreSQL. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Учётные данные и имя базы. |
| `GOOSE_DBSTRING` | Строка подключения для миграций. |
| `HTTP_PORT` | Порт HTTP-сервиса. |
| `EXCHANGE_API_BASE_URL` | Базовый адрес внешнего API котировок. |
| `EXCHANGE_API_TIMEOUT` | Таймаут запроса к внешнему API. |
| `WORKER_COUNT` | Число параллельных workers. |
| `WORKER_LEASE_DURATION` | Как долго worker владеет задачей. |
| `WORKER_MAX_ATTEMPTS` | Максимальное число попыток обновления. |
| `WORKER_RETRY_BASE_DELAY`, `WORKER_RETRY_MAX_DELAY` | Границы экспоненциальной задержки retry. |
| `SHUTDOWN_TIMEOUT` | Лимит graceful shutdown. |

## Команды разработки

```bash
make help          # показать доступные команды
make up            # PostgreSQL, миграции и приложение
make down          # остановить Docker Compose
make down-vol      # остановить Compose и удалить volume БД
make fmt           # отформатировать Go-код
make lint          # запустить golangci-lint
make test-unit     # unit-тесты с race detector
make test-integ    # integration-тесты PostgreSQL repository
make test          # все тесты
make cover         # текстовый отчёт покрытия
make cover-html    # открыть HTML-отчёт покрытия
make cover-clean   # удалить coverage.out
make build         # собрать bin/quotes
make clean         # удалить bin/quotes и файл покрытия
```

Makefile использует Go toolchain, выбранный по `go.mod`. При настройке `GOTOOLCHAIN=auto` недостающая версия Go может быть скачана автоматически. При первом запуске `make lint` нужен `curl` и доступ к сети: совместимый `golangci-lint` скачивается в `.cache` и используется также в CI, не заменяя системный линтер.

`make clean` удаляет `bin/quotes` и файл покрытия (`coverage.out` по умолчанию или значение `COVER_PROFILE`). Контейнеры, тома PostgreSQL и кэш инструментов при этом сохраняются. Для остановки окружения используйте `make down`; **`make down-vol` также удаляет том базы данных**.

## Проверки и покрытие

```bash
make lint        # закреплённый golangci-lint v2.13.1
make test-unit   # unit-тесты с race detector
make test-integ  # интеграционные тесты с временным PostgreSQL
make cover       # все тесты и текстовый отчёт покрытия
make cover-html  # собрать покрытие и открыть HTML-отчёт
```

`make test`, `make test-unit` и `make test-integ` запускают тесты заново, не используя кэш результатов Go.

Для интеграционных тестов, `make cover` и `make cover-html` нужен доступный Docker: Testcontainers запускает временный PostgreSQL. Для race detector также необходим C-компилятор. При первом запуске Docker и Go могут скачать необходимые образы и зависимости. Для `make cover-html` нужен браузер в окружении, где выполняется команда.

Если браузер в терминальном окружении недоступен, можно сохранить отчёт в файл после `make cover`:

```bash
go tool cover -html=coverage.out -o coverage.html
```

`coverage.html`, созданный этой командой, удаляется вручную; `make clean` очищает только бинарник и файл профиля. В GitHub Actions запускаются `make lint`, unit- и интеграционные тесты, а также сборка приложения.

## Структура проекта

```text
cmd/quotes                    точка входа и сборка зависимостей
internal/config               загрузка и валидация конфигурации
internal/domain               валютные пары, статусы и доменные ошибки
internal/service/quote        use cases и обработка очереди
internal/handler              HTTP handlers, DTO и JSON-ответы
internal/repository/quote     PostgreSQL repository и durable queue
internal/gateway/exchangerate HTTP-клиент провайдера цен
internal/worker/quote         lifecycle фоновых workers
internal/router               chi routes и middleware
internal/server               настройка HTTP server
internal/app                  lifecycle и graceful shutdown
pkg/db                        подключение и retry PostgreSQL
pkg/observability             structured logging middleware
pkg/testdb                    PostgreSQL Testcontainers для integration-тестов
migrations                    Goose-миграции
api                           OpenAPI 3.1-контракт
```
