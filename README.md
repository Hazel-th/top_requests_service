# Top Req Service

Сервис считает топ популярных поисковых запросов за последние 5 минут.
События поиска приходят из RabbitMQ, а виджет читает готовый топ через HTTP API.

Основная идея: запись событий может быть частой, но чтений топа намного больше, поэтому HTTP ручка не пересчитывает топ на каждый запрос. Сервис раз в секунду собирает snapshot, ранжирует top-1000 и кладет его в быстрый in-memory cache.

## Стек

- Go 1.22+
- RabbitMQ
- HTTP/JSON на стандартном `net/http`
- `github.com/rabbitmq/amqp091-go`
- `go.uber.org/fx` для DI и lifecycle
- `github.com/spf13/viper` для конфигурации
- in-memory storage без базы данных
- Docker Compose для локального запуска

## Локальный запуск

Самый простой способ поднять сервис и RabbitMQ:

```bash
cp .env.example .env
docker compose up --build
```

После запуска будут доступны:

- сервис: `http://localhost:8080`
- RabbitMQ AMQP: `localhost:5672`
- RabbitMQ UI: `http://localhost:15672`

Логин и пароль для RabbitMQ UI лежат в `.env`.
По умолчанию:

```text
login: top_req_service
password: change-this-local-password
```

Проверить, что сервис жив:

```bash
curl "http://localhost:8080/healthz"
```

Остановить проект:

```bash
docker compose down
```

Остановить и удалить локальные данные RabbitMQ:

```bash
docker compose down -v
```

## Быстрая проверка через CLI

В одном терминале:

```bash
docker compose up --build
```

В другом терминале:

```bash
go run ./cmd/top-req-check
```

CLI проверяет полный сценарий:

1. проверяет `/healthz`;
2. публикует событие поиска в RabbitMQ;
3. ждет появления запроса в топе;
4. добавляет запрос в stop-list;
5. проверяет, что запрос пропал из топа;
6. удаляет запрос из stop-list;
7. проверяет, что запрос снова появился.

Отправить много событий в RabbitMQ:

```bash
go run ./cmd/top-req-check -send-only -events 10000 -concurrency 20
```

## HTTP API

Получить топ запросов:

```bash
curl "http://localhost:8080/v1/top-searches?limit=10"
```

Пример ответа:

```json
{
  "items": [
    {
      "query": "iphone 15",
      "count": 42
    }
  ],
  "window_seconds": 300,
  "generated_at": "2026-05-25T13:20:16Z"
}
```

`limit` необязательный. По умолчанию `10`, максимум `1000`.

### Stop-list API

Stop-list работает без перезапуска сервиса. Он хранится в памяти, поэтому после рестарта очищается.

Посмотреть stop-list:

```bash
curl "http://localhost:8080/v1/stop-list"
```

Добавить запрос:

```bash
curl -H "content-type: application/json" \
  -X POST http://localhost:8080/v1/stop-list \
  -d '{"query":"casino"}'
```

Удалить запрос:

```bash
curl -X DELETE "http://localhost:8080/v1/stop-list?query=casino"
```

Запросы в stop-list нормализуются так же, как поисковые запросы: trim, lowercase, схлопывание повторных пробелов.

## Публикация события вручную

Сервис сам объявляет exchange, queue и binding при старте:

- exchange: `search.events`
- queue: `top-req-service.search-events`
- routing key: `search.query.created`

Опубликовать событие через RabbitMQ Management API:

```bash
set -a
. ./.env
set +a

NOW="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
EVENT_ID="manual-$(date +%s)"

curl -u "$RABBITMQ_DEFAULT_USER:$RABBITMQ_DEFAULT_PASS" \
  -H "content-type: application/json" \
  -X POST http://localhost:15672/api/exchanges/%2f/search.events/publish \
  -d "{
    \"properties\": {},
    \"routing_key\": \"search.query.created\",
    \"payload\": \"{\\\"schema_version\\\":1,\\\"event_id\\\":\\\"$EVENT_ID\\\",\\\"query\\\":\\\"iphone 15\\\",\\\"occurred_at\\\":\\\"$NOW\\\",\\\"actor\\\":{\\\"user_id_hash\\\":\\\"user-1\\\"},\\\"source\\\":\\\"manual\\\",\\\"is_bot\\\":false}\",
    \"payload_encoding\": \"string\"
  }"
```

Через 1 секунду можно проверить топ:

```bash
curl "http://localhost:8080/v1/top-searches?limit=10"
```

## Контракт данных из брокера

Пример payload:

```json
{
  "schema_version": 1,
  "event_id": "01JZ7Q7X4M8Y9K6D2Z4R5V6A7B",
  "query": "iphone 15",
  "occurred_at": "2026-05-25T13:20:15.123Z",
  "actor": {
    "user_id_hash": "u_7b4f9d",
    "session_id_hash": "s_23ff91",
    "ip_hash": "ip_812a33"
  },
  "source": "web",
  "is_bot": false
}
```

Почему нужны именно эти поля:

- `schema_version` нужен для безопасного развития контракта. Сейчас поддерживается версия `1`.
- `event_id` нужен для дедупликации. Если брокер или producer повторно доставит то же событие, сервис не должен считать его два раза.
- `query` нужен как сам поисковый запрос. Перед подсчетом он нормализуется.
- `occurred_at` нужен для честного окна в 5 минут. Я считаю окно от времени события, а не от времени доставки в RabbitMQ.
- `actor.user_id_hash`, `actor.session_id_hash`, `actor.ip_hash` нужны для простой защиты от накрутки. Сервису не нужны сырые персональные данные, поэтому ожидаются уже захешированные значения.
- `source` помогает понимать, откуда пришло событие: web, ios, android или другой producer.
- `is_bot` позволяет producer явно пометить события, которые не должны попадать в топ.

Приоритет actor key:

```text
user_id_hash -> session_id_hash -> ip_hash -> unknown
```

## Архитектура и структуры данных

Сервис разделен на несколько слоев:

- `internal/top` — бизнес-логика: окно, ранжирование, cache, stop-list;
- `internal/consumer/rabbitmq` — чтение сообщений из RabbitMQ;
- `internal/broker/rabbitmq` — создание подключения к брокеру;
- `internal/httpapi` — HTTP handlers;
- `internal/app` — сборка зависимостей через Fx;
- `cmd/top-req-service` — запуск сервиса;
- `cmd/top-req-check` — CLI для проверки.

### Sliding window

Окно хранится в памяти в виде шардированных bucket’ов по секундам:

```go
shards      []windowShard
buckets     map[int64]*windowBucket
actorTotals map[actorQueryKey]int64
```

`bucket` ключуется Unix-секундой из `occurred_at`.
Шард выбирается по hash от нормализованного query. Это уменьшает contention: разные запросы чаще попадают в разные mutex’ы.

Я не храню все события как список, потому что для топа не нужны сами события. Нужны агрегаты за окно: сколько раз actor повлиял на query.

### Ранжирование

Snapshot строится раз в секунду:

```text
WindowStore.Snapshot
  -> StopList.FilterSnapshot
  -> Ranker.Top(snapshot, 1000)
  -> TopCache.Set
```

HTTP ручка потом просто берет prefix из top-1000:

```text
TopCache.Get(limit)
```

Это сделано специально, потому что виджет на главной странице будет читаться часто. Сортировка на каждый GET была бы дорогой и плохо масштабировалась бы при пиках.

### Stop-list

Stop-list хранится как:

```go
map[string]struct{}
```

Доступ защищен через `sync.RWMutex`.
Для списка значений API возвращает отсортированный snapshot, чтобы ответы были детерминированными.

Фильтрация stop-list делается не на ingest, а во время snapshot refresh. Это важный компромисс: если запрос добавили в stop-list, он быстро пропадет из выдачи; если удалили — он может вернуться, пока события еще находятся в 5-минутном окне.

## Бизнес-логика

Перед подсчетом query нормализуется:

```text
"  iPhone   15  " -> "iphone 15"
```

Событие игнорируется, если:

- query пустой после нормализации;
- событие старше 5 минут;
- `occurred_at` слишком далеко в будущем;
- `event_id` уже встречался в текущем окне;
- `is_bot=true`.

Для защиты от простой накрутки используется `effective_count`, а не сырой count:

```text
query_count = sum(min(events_from_actor_for_query, actor_cap))
```

По умолчанию:

- known actor может дать одному query максимум `3` голоса за окно;
- unknown actor может дать одному query максимум `1` голос за окно.

Эти значения настраиваются:

```text
TOP_PER_ACTOR_QUERY_LIMIT=3
TOP_ANONYMOUS_ACTOR_QUERY_LIMIT=1
```

## Проблемы в постановке и как они решены

В постановке специально не задан формат payload’а. Я зафиксировал контракт сам: добавил `event_id`, `occurred_at`, actor-поля и `is_bot`, потому что без них нельзя нормально решить дедупликацию, окно по времени события и базовую защиту от накруток.

Не было сказано, считать окно от доставки сообщения или от времени поиска. Я считаю от `occurred_at`, потому что продукту нужен топ того, что пользователи искали за последние 5 минут, а не того, что брокер доставил за последние 5 минут.

Маркетинг просил stop-list “на лету”. Я сделал runtime HTTP API и фильтрацию на snapshot refresh. Это проще, чем хранить отдельную пересчитанную структуру на каждое изменение, и при этом задержка обычно не больше 1 секунды.

Аналитики жаловались на накрутки. Я не стал делать тяжелый fraud detection или ML, потому что для тестового это было бы лишним. Вместо этого реализована понятная rule-based защита: дедупликация, bot flag и cap по actor’у.

## Trade-offs

Данные хранятся в памяти. Это быстро и просто, но после рестарта сервис начинает с пустого состояния. Для задачи это допустимо: окно всего 5 минут, а исторические данные явно не требуются.

HTTP API может отставать от новых событий примерно на `TOP_REFRESH_INTERVAL`, по умолчанию на 1 секунду. Это осознанный обмен свежести на скорость чтения.

Stop-list тоже in-memory. Для одного инстанса этого достаточно. В production с несколькими инстансами я бы вынес stop-list в общее хранилище или сделал синхронизацию.

Anti-fraud логика простая. Она хорошо режет повторные события от одного actor’а, но не ловит сложную координированную атаку с большим количеством разных actor’ов.

## Тесты и бенчмарки

Запустить тесты:

```bash
go test ./...
```

Запустить race-проверку основных конкурентных пакетов:

```bash
go test -race ./internal/top ./internal/app ./internal/httpapi ./internal/consumer/rabbitmq ./internal/broker/rabbitmq ./internal/checker
```

Запустить бенчмарки:

```bash
go test -bench=. -benchmem ./internal/top ./internal/httpapi
```

Результаты локального прогона лежат в `docs/benchmarks.md`.
