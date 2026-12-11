# Order Service

Backend-сервис заказов на Go: создание заказов, возврат одного заказа и списка, смена статуса и история изменения статусов. 
Работа выполнена студенткой Вегера Д.А. в рамках контрольной работы № 1 курса по Go.

## Что уже было подготовлено

- Go-модуль и базовая структура проекта;
- предметные типы `Order`, `Item`, `StatusChange`;
- интерфейсы слоёв;
- заготовка in-memory-репозитория;
- заготовка сервиса;
- HTTP-сервер на `chi` и рабочий `GET /health`;
- заглушки обязательных маршрутов;
- точки расширения `TODO`;
- команды запуска и проверки.

## Возможности

- 6 REST-эндпоинтов, JSON на входе и выходе;
- валидация входных данных и расчёт итоговой стоимости;
- статусы `new → processing → completed` / `cancelled` с проверкой допустимых переходов;
- история статусов (запись при создании и при каждой смене статуса);
- единый формат ошибок и HTTP-коды;
- структурированные логи (`log/slog`), request ID, recovery после паники;
- Swagger;
- модульные тесты, покрытие пакета `service` — около 97 %.

## Требования

- Go 1.22 или выше;
- Git.

## Быстрый старт

```bash
go mod tidy          
go run ./cmd/api    
```

Сервис слушает `:8080`. Адрес меняется переменной окружения:

```bash
HTTP_ADDR=:9090 go run ./cmd/api
```

Проверка:

```bash
curl http://localhost:8080/health
```

Swagger UI: <http://localhost:8080/swagger/index.html>

## API

| Метод | Путь | Назначение | Успех |
|---|---|---|---:|
| GET | `/health` | Проверка доступности | 200 |
| POST | `/api/v1/orders` | Создание заказа | 201 |
| GET | `/api/v1/orders` | Список заказов (в порядке создания) | 200 |
| GET | `/api/v1/orders/{id}` | Получение заказа | 200 |
| PATCH | `/api/v1/orders/{id}/status` | Изменение статуса | 200 |
| GET | `/api/v1/orders/{id}/history` | История статусов | 200 |

### Примеры

Создание заказа (`price` — целое число в минимальных денежных единицах (в копейках)):

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -d '{"items":[{"name":"Keyboard","quantity":2,"price":500000}]}'
```

```json
{
  "id": 1,
  "items": [{ "name": "Keyboard", "quantity": 2, "price": 500000 }],
  "total_price": 1000000,
  "status": "new",
  "created_at": "2026-12-11T10:15:30Z"
}
```

Смена статуса:

```bash
curl -X PATCH http://localhost:8080/api/v1/orders/1/status -d '{"status":"processing"}'
```

История статусов:

```bash
curl http://localhost:8080/api/v1/orders/1/history
```

```json
[
  { "status": "new", "changed_at": "2026-12-11T10:15:30Z" },
  { "status": "processing", "changed_at": "2026-12-11T10:16:02Z" }
]
```

## Бизнес-логика

**Валидация при создании:** список позиций не пуст; название не пустое (строка из одних пробелов
тоже считается пустой); `quantity > 0`; `price > 0`.

**Итоговая стоимость:** `total_price = Σ price × quantity`.

**Статусы:**

```text
new ──► processing ──► completed
 │          │
 └──────────┴────────► cancelled
```

Допустимые переходы: `new → processing`, `new → cancelled`, `processing → completed`,
`processing → cancelled`. Статусы `completed` и `cancelled` конечные. Любой другой переход,
включая переход в тот же статус, возвращает ошибку `409 Conflict`.

**История статусов:** при создании заказа добавляется запись со статусом `new`, затем добавляются записи на каждую
успешную смену статуса. Записи идут в хронологическом порядке. Отклонённая смена статуса в историю
не попадает. В объект заказа история не включается — для неё есть отдельный эндпоинт.

## Ошибки

Все ошибки возвращаются в едином формате:

```json
{ "error": "status transition is not allowed", "code": "INVALID_STATUS_TRANSITION" }
```

| HTTP | `code` | Описание |
|---|---|---|
| 400 | `INVALID_REQUEST` | некорректный JSON, неизвестные поля, неверные типы |
| 400 | `VALIDATION_ERROR` | нарушены правила валидации заказа |
| 400 | `INVALID_STATUS` | неизвестное значение статуса |
| 400 | `INVALID_ID` | `{id}` не положительное целое число |
| 404 | `ORDER_NOT_FOUND` | заказ не найден |
| 409 | `INVALID_STATUS_TRANSITION` | недопустимый переход статуса |
| 500 | `INTERNAL_ERROR` | непредвиденная ошибка или паника |

## Архитектура

```text
HTTP request → handler → service → repository (interface) → in-memory storage
```

```text
cmd/api/                       
internal/order/                
internal/service/             
internal/repository/memory/    
internal/handler/              
docs/                          
```

## Логирование и middleware

Порядок: `request id → logging → recovery → handler`.

- **Логирование.** Одна JSON-запись на запрос с полями `method`, `path`, `status`, `duration`,
  `request_id` (идентификатор создаёт middleware chi).
- **Recovery.** Перехватывает панику, пишет её в лог и отвечает безопасным JSON 500.
  Сервер продолжает работу.

## Тесты

```bash
go test ./...                              
go test ./internal/service/... -cover      # покрытие бизнес-логики
go vet ./...
go build ./...
```

Подробный отчёт по покрытию: `make cover`.

## Swagger

Перегенерация после изменения аннотаций:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.4
swag init -g cmd/api/main.go -o docs
```

Swagger UI доступен после запуска сервиса: <http://localhost:8080/swagger/index.html>
