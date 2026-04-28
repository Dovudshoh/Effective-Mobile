# Subscription Service

REST API сервис для управления подписками пользователей.

## Стек

- **Go** + **Gin** — HTTP-фреймворк
- **PostgreSQL** — база данных
- **sqlx** — работа с БД
- **zap** — структурированное логирование
- **swaggo/swag** — Swagger-документация
- **Docker / Docker Compose** — контейнеризация

---

## Быстрый старт

### 1. Клонирование и настройка окружения

```bash
git clone <repo_url>
cd subscription-service
cp .env.example .env
```

### 2. Запуск через Docker Compose

```bash
docker compose up --build
```

Сервис поднимется на `http://localhost:8080`.

### 3. Применение миграций

Миграции применяются автоматически при старте (через `migrate`), либо вручную:

```bash
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up
```

---

## Swagger-документация

После запуска доступна по адресу:

```
http://localhost:8080/swagger/index.html
```

Регенерация документации:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/server/main.go
```

---

## API-эндпоинты

| Метод  | Путь                      | Описание                                        |
|--------|---------------------------|-------------------------------------------------|
| POST   | /subscriptions            | Создать подписку (возвращает ID)                |
| GET    | /subscriptions            | Список подписок (опциональный фильтр user_id)  |
| GET    | /subscriptions/:id        | Получить подписку по ID                         |
| PUT    | /subscriptions/:id        | Обновить подписку (частичное обновление)        |
| DELETE | /subscriptions/:id        | Удалить подписку                                |
| GET    | /subscriptions/total      | Суммарная стоимость за период                   |

### POST /subscriptions

Тело запроса:

```json
{
  "service_name": "Netflix",
  "price": 599,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "start_date": "01-2025",
  "end_date": "12-2025"
}
```

Ответ `201`:

```json
{ "id": "uuid-созданной-подписки" }
```

### GET /subscriptions/total

Query-параметры:

| Параметр     | Обязателен | Описание                         |
|--------------|-----------|----------------------------------|
| start_date   | ✅         | Начало периода (MM-YYYY)         |
| end_date     | ✅         | Конец периода (MM-YYYY)          |
| user_id      | ❌         | Фильтр по пользователю           |
| service_name | ❌         | Фильтр по названию (ILIKE)       |

Пример:

```
GET /subscriptions/total?start_date=01-2025&end_date=12-2025&user_id=550e8400-...
```

Ответ:

```json
{ "total_cost": 7188 }
```

> Стоимость считается как `price × количество_месяцев_пересечения` для каждой подписки.

---

## Запуск тестов

```bash
# unit-тесты (без БД)
go test ./internal/handler/...

# интеграционные тесты (требует запущенную БД)
go test ./internal/repository/...
```

---

## Структура проекта

```
.
├── cmd/server/main.go           # точка входа
├── internal/
│   ├── config/config.go         # конфигурация
│   ├── handler/handler.go       # HTTP-обработчики
│   ├── model/subscription.go    # модели данных
│   └── repository/
│       ├── postgres.go          # подключение к БД
│       └── subscration.go       # репозиторий
├── migrations/
│   └── 000001_init.up.sql       # DDL схемы
├── docs/                        # сгенерированный Swagger
├── docker-compose.yml
├── Dockerfile
└── config.yaml
```

---

## Конфигурация

Конфигурация через `config.yaml` и переменные окружения (`.env`):

```yaml
app:
  port: "8080"
db:
  host: "localhost"
  port: "5432"
  user: "postgres"
  password: "postgres"
  name: "subscriptions"
  ssl_mode: "disable"
```
