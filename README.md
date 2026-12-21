# Trip Service

Сервис ведёт поездки, маршруты и координаты. В лабораторной работе 4 добавлены второй транспорт (gRPC) и асинхронное взаимодействие через Kafka: публикация события о завершении поездки и потребление команд на создание поездки с идемпотентностью и DLQ.

## Транспорты

Сервис отдаёт одну и ту же функциональность двумя транспортами над общими usecase:

- **HTTP** — `HTTP_ADDR` (по умолчанию `:8080`), контракт в `contracts/openapi/trip-service.openapi.yaml`.
    
- **gRPC** — `GRPC_ADDR` (по умолчанию `:9091`), контракт в `contracts/proto/trip/v1/trip_service.proto`. Включены `grpc_health_v1` health check и reflection.
    

Бизнес-логика, валидация и доступ к репозиториям между транспортами не дублируются: HTTP- и gRPC-хендлеры вызывают одни и те же usecase, конвертация proto ↔ домен лежит в gRPC-слое.

## gRPC-методы

Сервис `tripgo.trip.v1.TripService`:

|Метод|Запрос|Ответ|Usecase|
|---|---|---|---|
|`CreateTrip`|`CreateTripRequest`|`Trip`|`create.UseCase.Create`|
|`GetTrip`|`GetTripRequest`|`Trip`|`get.UseCase.Get`|
|`FinishTrip`|`FinishTripRequest`|`Trip`|`finish.UseCase.Finish`|
|`AddPosition`|`AddPositionRequest`|`Position`|`position.UseCase.Save`|
|`ListPositions`|`ListPositionsRequest`|`ListPositionsResponse`|`position.GetUseCase.GetPositions`|

Проверка через `grpcurl`:
```
grpcurl -plaintext localhost:9091 list
grpcurl -plaintext -d '{"trip_id":"<uuid>"}' localhost:9091 tripgo.trip.v1.TripService/GetTrip
grpcurl -plaintext localhost:9091 grpc.health.v1.Health/Check
```
## Маппинг ошибок

Доменные ошибки в gRPC-коды маппятся в одном месте — `internal/grpc/domainerror/domainerror.go` (аналог `problemFrom` в HTTP-слое).

|Доменная ошибка|gRPC|HTTP|
|---|---|---|
|валидация (`ErrInvalidLatitude`, `ErrInvalidLongitude`, `ErrRecordedInFuture`)|`INVALID_ARGUMENT`|`400`|
|`ErrTripNotFound`|`NOT_FOUND`|`404`|
|`ErrTripCompleted`|`FAILED_PRECONDITION`|`409`|
|`ErrDriverBusy`|`ALREADY_EXISTS`|`409`|
|прочее|`INTERNAL`|`500`|

Невалидные UUID в запросе (например, `trip_id`) возвращают `INVALID_ARGUMENT` напрямую в хендлере.

## Push-гейтвей на gRPC

Отправка пушей переведена с HTTP на gRPC (`internal/gateway/push/client.go`). Интерфейс `RequestPosition(ctx, driverID, tripID) error` не изменился, usecase и пул воркеров не правились — диффа в `internal/usecase` нет.

- клиент создаётся один раз при старте, соединение переиспользуется (`grpc.NewClient`);
    
- таймаут на вызов — `PUSH_REQUEST_TIMEOUT` через `context.WithTimeout`;
    
- коды `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED` различаются в логах (и метриках, если метрика push подключена);
    
- HTTP-реализация удалена, выбор реализации не требуется — используется только gRPC.
    

Конфигурация: `PUSH_GRPC_ADDR`, `PUSH_REQUEST_TIMEOUT`.

## Kafka: топики, ключи, заголовки

Брокер задаётся `BROKER_BROKERS` (список через запятую).

### `trip.events.v1` — события (пишет сервис)

|Параметр|Значение|
|---|---|
|Ключ|`trip_id`|
|Заголовки|`event_type=trip.completed`, `event_id=<uuid>`, `content-type=application/json`|
|Сообщение|`TripCompletedEvent` (JSON)|
|Публикуется|при успешном завершении поездки|

Тело события:
```
{
  "event_id": "9f1d2c8e-4b3a-4c1f-8e2d-77c0b5a1e934",
  "event_type": "trip.completed",
  "trip_id": "1f0a9c62-4a1c-4f2e-9d33-2a4bb0f0b111",
  "user_id": "5cb72c04-7650-45c9-a79b-bcdba0631e0c",
  "driver_id": "8860b315-ec86-42eb-a17c-7c163d721ff5",
  "price": 1450,
  "started_at": "2026-08-24T12:00:00Z",
  "finished_at": "2026-08-24T12:18:00Z",
  "occurred_at": "2026-08-24T12:18:00Z"
}
```
`event_id` генерируется один раз на событие и совпадает в заголовке и теле.

### `trip.commands.v1` — команды (читает сервис)

|Параметр|Значение|
|---|---|
|Ключ|`driver_id`|
|Заголовки|`content-type=application/json`|
|Consumer-группа|`trip-service`|
|DLQ|`trip.commands.v1.dlq`|
|Сообщение|`CreateTripCommand` (JSON)|

Ключ `driver_id` выбран намеренно: команды по одному водителю попадают в одну партицию и обрабатываются по порядку, поэтому конкурентное создание двух активных поездок одному водителю из команд невозможно.

### `trip.commands.v1.dlq` — DLQ (пишет сервис)

Топик создан окружением. Сообщение уезжает **как есть** (исходные key и value) с заголовками:

- `dlq.reason` — причина (например, `invalid_message`, `processing_error`);
    
- `dlq.error` — текст ошибки;
    
- `dlq.original_topic`, `dlq.original_partition`, `dlq.original_offset` — откуда сообщение;
    
- `dlq.occurred_at` — время отправки в DLQ (RFC 3339 UTC);
    
- `content-type: application/json`.
    

Отправка в DLQ логируется уровнем `Error`.

## Обработка команд consumer'ом

Consumer (`internal/consumer/tripcommands/`) читает `trip.commands.v1` с ручным коммитом offset: `CommitMessages` вызывается только после обработки сообщения, автокоммит отключён (`CommitInterval: 0`). Offset коммитится и после успешной обработки, и после отправки в DLQ — партиция не блокируется битым сообщением.

Идемпотентность по `command_id`:

- создание поездки и вставка `command_id` в `processed_commands` идут в одной транзакции через `TxManager`;
    
- повторная доставка того же `command_id` не создаёт вторую поездку и учитывается как `result=duplicate`;
    
- новый `command_id`, но у водителя уже есть активная поездка (`ErrDriverBusy`) — это конфликт, сообщение уезжает в DLQ.
    

Схема обработки одного сообщения:

1. Разобрать JSON и провалидировать поля (`command_id`, `user_id`, `driver_id` — UUID, `price >= 0`). Ошибка разбора/валидации → DLQ (`invalid_message`), offset коммитится.
    
2. Вызвать usecase идемпотентного создания:
    
    - `processed_commands` уже содержит `command_id` → duplicate, offset коммитится, DLQ не шлём;
        
    - поездка сохранена и `command_id` вставлен в той же транзакции → успех;
        
    - любая другая ошибка (включая `ErrDriverBusy`) → DLQ (`processing_error`), offset коммитится.
        
3. Закоммитить offset.
    

Ретраев в этой работе нет: в DLQ уезжает любая необработанная команда, в том числе не прошедшая из-за временной недоступности БД. В лабораторной работе 5 появится backoff, и сюда можно будет вернуться.

Consumer останавливается по общему shutdown, дорабатывая текущее сообщение.

## Где может потеряться событие

Публикация `TripCompletedEvent` происходит **после** успешного завершения поездки и коммита транзакции, но **до** ответа клиенту. Если публикация не удалась (брокер недоступен, таймаут, ошибка сериализации):

- ошибка логируется уровнем `Error`;
    
- инкрементируется метрика `tripgo.events.published{result="error"}`;
    
- завершение поездки **не откатывается**, HTTP/gRPC-клиент получает успешный ответ.
    

Следовательно, событие может потеряться в окне между коммитом завершения поездки и успешной записью в Kafka: при падении процесса в этот момент или при недоступности брокера событие не будет опубликовано, хотя поездка уже завершена.
## Конфигурация

| Переменная                                            | Назначение                                                      |
| ----------------------------------------------------- | --------------------------------------------------------------- |
| `HTTP_ADDR`                                           | адрес HTTP-сервера                                              |
| `GRPC_ADDR`                                           | адрес gRPC-сервера                                              |
| `DATABASE_URL`                                        | PostgreSQL                                                      |
| `LOG_LEVEL`                                           | `debug` / `info` / `warn` / `error`                             |
| `SHUTDOWN_TIMEOUT`                                    | таймаут graceful shutdown                                       |
| `DATABASE_*`, `HTTP_*`, `READY_TIMEOUT`, `POSITION_*` | параметры БД, HTTP, readiness и воркеров позиций (из работ 2–3) |
| `PUSH_GRPC_ADDR`                                      | адрес push-сервиса по gRPC                                      |
| `PUSH_REQUEST_TIMEOUT`                                | таймаут вызова push                                             |
| `BROKER_BROKERS`                                      | список брокеров Kafka через запятую                             |
| `TRIP_EVENTS_TOPIC`                                   | `trip.events.v1`                                                |
| `TRIP_COMMANDS_TOPIC`                                 | `trip.commands.v1`                                              |
| `TRIP_COMMANDS_DLQ_TOPIC`                             | `trip.commands.v1.dlq`                                          |
| `CONSUMER_GROUP`                                      | `trip-service`                                                  |
## Запуск и проверка

```
make generate
make migrate
make run

Проверка gRPC:
grpcurl -plaintext localhost:9091 list
grpcurl -plaintext localhost:9091 grpc.health.v1.Health/Check

Событие о завершении:
curl -sS -X POST localhost:8080/api/v1/trips/$TRIP_ID/finish
docker exec -it tripgo-redpanda rpk topic consume trip.events.v1 --num 1 --brokers localhost:9092
```

Команды в `trip.commands.v1` кладутся через Redpanda Console или `rpk topic produce`. Сценарии:

1. валидная команда — создаётся поездка;
    
2. та же команда с тем же `command_id` — второй поездки нет (`duplicate`);
    
3. битое сообщение — уезжает в `trip.commands.v1.dlq`, следующее сообщение обрабатывается.
    

Проверка DLQ:
```
docker exec -it tripgo-redpanda rpk topic consume trip.commands.v1.dlq --num 1 --brokers localhost:9092
```

## Тесты
```
make test
```

Обязательные сценарии работы 4:

1. каждый gRPC-метод: успех и коды ошибок из таблицы маппинга;
    
2. конвертация proto ↔ домен в обе стороны, включая `nil` и нулевые времена;
    
3. тесты usecase не изменились при переводе push-гейтвея на gRPC;
    
4. producer формирует событие с правильными ключом, заголовками и телом;
    
5. consumer создаёт поездку по валидной команде;
    
6. повторная доставка того же `command_id` не создаёт вторую поездку;
    
7. битое сообщение уезжает в DLQ с заполненными заголовками и не блокирует следующие;
    
8. интеграционный: команда в реальный топик приводит к появлению поездки в БД.
