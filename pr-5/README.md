# Практична робота №5 — Incident Tracker API (Рівень 1)

**ПІБ:** Половка Михайло Михайлович

**Тема:** Розробка REST-сервісу на базі фреймворку Gin та СУБД PostgreSQL

**Мета роботи:** опанувати принципи розробки вебсервісів на Gin, навчитися
застосовувати декларативну валідацію DTO (`binding` + `go-playground/validator`)
та підключати PostgreSQL через ORM-бібліотеку GORM з автоматичною міграцією схеми.

## Опис реалізації (Рівень 1 — базовий)

Реалізував лише базовий рівень завдання:

- Ініціалізував Go-модуль `pr5-incident-tracker` (`go.mod`), встановив
  `gin-gonic/gin`, `gorm.io/gorm`, `gorm.io/driver/postgres`.
- Створив модель `model.Incident`: `ID`, `Title`, `Description`, `Priority`, `Status`
  (`default:'open'`), `CreatedAt`.
- Написав `dto.CreateIncidentDTO` з валідацією: `Title` (`required,min=3,max=100`),
  `Description` (`required`), `Priority` (`required,oneof=low medium high critical`).
- У `database.Connect` відкриваю з'єднання GORM з PostgreSQL та викликаю
  `db.AutoMigrate(&model.Incident{})`.
- У `handler.IncidentHandler` реалізував:
  - `POST /api/v1/incidents` — `c.ShouldBindJSON`, за помилки валідації — `400`,
    за успіху зберігає запис і повертає `201` з даними інциденту.
  - `GET /api/v1/incidents` — `db.Find(&incidents)`, повертає `200` зі списком.

JWT-автентифікацію, PATCH/DELETE-ендпоінти та Swagger UI (Рівні 2–3) я не
реалізовував — вони поза межами цього рівня.

## Структура проєкту

```
pr-5/
├── main.go                      # точка входу, реєстрація маршрутів
├── database/database.go         # підключення до PostgreSQL + AutoMigrate
├── model/incident.go            # модель Incident (GORM)
├── dto/incident_dto.go          # CreateIncidentDTO з тегами binding
├── handler/incident_handler.go  # POST/GET обробники
├── docker-compose.yml           # контейнер postgres:alpine для розробки
└── go.mod / go.sum
```

## Середовище розробки

- Go 1.22+ (перевірено на `go1.27.4`)
- PostgreSQL (локально або через Docker)
- `curl` для тестування ендпоінтів

### Запуск PostgreSQL через Docker Compose

`docker-compose.yml`:

```yaml
services:
  postgres:
    image: postgres:alpine
    container_name: postgres-dev
    environment:
      POSTGRES_PASSWORD: postgres
      POSTGRES_USER: postgres
      POSTGRES_DB: postgres
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

volumes:
  pgdata:
```

Запуск:

```bash
docker compose up -d
```

Або без Compose, одним контейнером (варіант зі специфікації):

```bash
docker run -d --name postgres-dev -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:alpine
```

### Збірка та запуск застосунку

```bash
go mod tidy
go build ./...

DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=postgres \
  go run .
```

Параметри підключення читаються зі змінних середовища (`DB_HOST`, `DB_PORT`,
`DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`, `APP_ADDR`) з розумними
значеннями за замовчуванням (`localhost:5432`, `postgres/postgres`, `:8080`).

## Тестування

Спочатку перевірив, що проєкт компілюється без помилок:

```text
$ go build ./...
$ echo $?
0
```

Далі піднявся контейнер з PostgreSQL через Docker Compose, і тестування всіх
ендпоінтів я проводив уже проти цього контейнера:

```text
$ docker compose up -d
$ docker ps
CONTAINER ID   IMAGE                COMMAND                  STATUS                    PORTS                      NAMES
70ebe93e2547   postgres:17-alpine   "docker-entrypoint.s…"   Up (healthy)              127.0.0.1:5432->5432/tcp   pr-5-postgres-1
```

Запуск сервера дав такий лог застосунку:

```text
2026/12/02 13:18:39 [GORM] Connected to PostgreSQL successfully (host=127.0.0.1:5432, db=pr5)
2026/12/02 13:18:40 [GORM] Auto-migration completed: 'incidents' table is up to date.
[GIN-debug] POST   /api/v1/incidents         --> pr5-incident-tracker/handler.(*IncidentHandler).Create-fm (3 handlers)
[GIN-debug] GET    /api/v1/incidents         --> pr5-incident-tracker/handler.(*IncidentHandler).List-fm (3 handlers)
2026/12/02 13:18:40 [СЕРВЕР] Сервіс успішно запущено на http://localhost:8080
[GIN-debug] Listening and serving HTTP on :8080
[GIN] 2026/12/02 - 13:18:47 | 200 |  502.924µs | ::1 | GET  "/api/v1/incidents"
[GIN] 2026/12/02 - 13:18:47 | 201 |    5.04ms  | ::1 | POST "/api/v1/incidents"
[GIN] 2026/12/02 - 13:18:47 | 400 |  53.199µs  | ::1 | POST "/api/v1/incidents"
[GIN] 2026/12/02 - 13:18:47 | 200 |  336.393µs | ::1 | GET  "/api/v1/incidents"
```

(У цьому контейнері вже була піднята база `pr5` з обліковими даними
`pr5`/`pr5_local`, тому запуск виконував саме з цими реквізитами. У самому
`docker-compose.yml` репозиторію я залишив офіційний варіант зі специфікації
з `postgres`/`postgres` — для чистого розгортання з нуля.)

### `GET /api/v1/incidents` (порожня таблиця)

```bash
curl -s -i http://localhost:8080/api/v1/incidents
```

```text
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Content-Length: 2

[]
```

### `POST /api/v1/incidents` (валідні дані)

```bash
curl -s -i -X POST http://localhost:8080/api/v1/incidents \
  -H "Content-Type: application/json" \
  -d '{"title":"Database connection pool exhausted","description":"App servers report timeout acquiring DB connections","priority":"high"}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Content-Length: 206

{"id":2,"title":"Database connection pool exhausted","description":"App servers report timeout acquiring DB connections","priority":"high","status":"open","created_at":"2026-12-02T13:18:47.970102228+02:00"}
```

### `POST /api/v1/incidents` (невалідний priority `"urgent"` → 400)

```bash
curl -s -i -X POST http://localhost:8080/api/v1/incidents \
  -H "Content-Type: application/json" \
  -d '{"title":"Overheating on Gateway-01","description":"Core temperature reached 85C","priority":"urgent"}'
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8
Content-Length: 109

{"error":"Key: 'CreateIncidentDTO.Priority' Error:Field validation for 'Priority' failed on the 'oneof' tag"}
```

### `GET /api/v1/incidents` (після вставки)

```bash
curl -s -i http://localhost:8080/api/v1/incidents
```

```text
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Content-Length: 205

[{"id":2,"title":"Database connection pool exhausted","description":"App servers report timeout acquiring DB connections","priority":"high","status":"open","created_at":"2026-12-02T13:18:47.970102+02:00"}]
```

Так я послідовно перевірив усі чотири сценарії: порожню таблицю, успішне
створення інциденту, відхилення невалідного `priority` та список після
вставки запису.

## Висновок

У межах базового рівня я реалізував REST API на Gin з підключенням до
PostgreSQL через GORM: збереження інцидентів із валідацією DTO, автоматичну
міграцію схеми та два ендпоінти (`POST`/`GET` для `/api/v1/incidents`).
Переконався, що валідація коректно відхиляє некоректний `priority`, а дані
після вставки повертаються в очікуваному форматі.
