# Практична робота № 4 — Рівень 1

**Тема:** Побудова REST API з використанням маршрутизатора Chi — базовий рівень
(структура проєкту, потокобезпечне сховище `sync.RWMutex`, читання/створення ресурсів).

**Виконав:** Половка Михайло Михайлович

---

## Мета роботи

У цій роботі я ставив собі за мету:

- розібратись з принципами проєктування REST API та зрозуміти семантику
  HTTP-методів і стандартизованих кодів стану;
- набути практичних навичок роботи з маршрутизатором `go-chi/chi/v5`: монтування
  суб-роутера `r.Route` та витягування параметрів шляху `chi.URLParam`;
- закріпити організацію коду за принципами шаруватої архітектури: доменні моделі
  (`domain`), потокобезпечне сховище даних (`repository`) на базі `sync.RWMutex`
  та HTTP-обробники (`handler`).

> У межах цього звіту я зробив **лише Рівень 1** завдання (базовий прототип:
> структура проєкту, `GET` списку, `POST` створення, `GET /{id}`). Middleware
> логування, `PUT`/`DELETE`, фільтрацію за query-параметрами, уніфікований формат
> помилок, Panic Recovery та CORS я свідомо не робив — це Рівень 2 і Рівень 3.

---

## Архітектура проєкту

```
pr-4/
├── go.mod
├── cmd/
│   └── server/
│       └── main.go            # точка входу: ініціалізація репозиторію, роутера, сервера
└── internal/
    ├── domain/
    │   └── device.go          # структура Device з JSON-тегами
    ├── repository/
    │   └── device_repository.go  # DeviceRepository + MemoryDeviceRepository (sync.RWMutex)
    └── handler/
        ├── device_handler.go  # chi-роутер /api/v1/devices: GET, POST, GET /{id}
        └── id_generator.go    # генерація унікального ID пристрою
```

Код я розбив на шари так:

- **domain** — лише дані, без залежностей від HTTP чи сховища.
- **repository** — інтерфейс `DeviceRepository` (контракт) та реалізація
  `MemoryDeviceRepository` на базі `map[string]domain.Device`, яку я захистив
  `sync.RWMutex` (`RLock`/`RUnlock` на читання, `Lock`/`Unlock` на запис).
- **handler** — HTTP-шар на `chi`: парсить/валідує запити, звертається до
  репозиторію через інтерфейс, формує JSON-відповіді та коди стану.

### Модель `Device`

```go
type Device struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    IPAddress string    `json:"ip_address"`
    Type      string    `json:"type"`
    Status    string    `json:"status"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Ендпоінти

| Метод | Шлях                      | Опис                                                              |
|-------|---------------------------|--------------------------------------------------------------------|
| GET   | `/api/v1/devices`         | повертає повний перелік пристроїв, `200 OK`                        |
| POST  | `/api/v1/devices`         | створює пристрій (валідує `name`, `ip_address`, `type`), `201 Created` / `400 Bad Request` |
| GET   | `/api/v1/devices/{id}`    | повертає пристрій за ID, `200 OK` або `404 Not Found`               |

---

## Запуск

```bash
cd pr-4

# встановлення залежності Chi
go get github.com/go-chi/chi/v5

# запуск сервера на :8080
go run ./cmd/server
```

Ось що показує консоль при запуску:

```text
2026/12/02 13:17:19 === Мережевий реєстр пристроїв (Device Registry API) ===
2026/12/02 13:17:19 [СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)
2026/12/02 13:17:19 [СЕРВЕР] Маршрути Chi змонтовано на префіксі /api/v1/devices
2026/12/02 13:17:19 [СЕРВЕР] HTTP-сервер запущено на порту :8080...
```

---

## Тестування за допомогою `curl`

Запускав сервер локально і перевіряв кожен ендпоінт окремими запитами.

### 1. Створення пристрою — `POST /api/v1/devices`

```bash
curl -i -X POST http://localhost:8080/api/v1/devices \
  -H "Content-Type: application/json" \
  -d '{"name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online"}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Wed, 02 Dec 2026 11:17:30 GMT
Content-Length: 164

{"id":"dev-1e1cd21b","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-12-02T13:17:30.316040064+02:00"}
```

Для демонстрації списку додав ще один пристрій:

```bash
curl -i -X POST http://localhost:8080/api/v1/devices \
  -H "Content-Type: application/json" \
  -d '{"name":"Core Gateway","ip_address":"192.168.1.1","type":"gateway","status":"offline"}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Wed, 02 Dec 2026 11:17:30 GMT
Content-Length: 158

{"id":"dev-c41f5e6c","name":"Core Gateway","ip_address":"192.168.1.1","type":"gateway","status":"offline","updated_at":"2026-12-02T13:17:30.324969726+02:00"}
```

### 2. Отримання списку — `GET /api/v1/devices`

```bash
curl -i http://localhost:8080/api/v1/devices
```

```text
HTTP/1.1 200 OK
Content-Type: application/json
Date: Wed, 02 Dec 2026 11:17:30 GMT
Content-Length: 324

[{"id":"dev-1e1cd21b","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-12-02T13:17:30.316040064+02:00"},{"id":"dev-c41f5e6c","name":"Core Gateway","ip_address":"192.168.1.1","type":"gateway","status":"offline","updated_at":"2026-12-02T13:17:30.324969726+02:00"}]
```

### 3. Запит невідомого ID — `GET /api/v1/devices/dev-unknown` → `404`

```bash
curl -i http://localhost:8080/api/v1/devices/dev-unknown
```

```text
HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Wed, 02 Dec 2026 11:17:30 GMT
Content-Length: 17

device not found
```

### 4. Запит існуючого ID — `GET /api/v1/devices/dev-1e1cd21b` → `200`

```bash
curl -i http://localhost:8080/api/v1/devices/dev-1e1cd21b
```

```text
HTTP/1.1 200 OK
Content-Type: application/json
Date: Wed, 02 Dec 2026 11:17:33 GMT
Content-Length: 164

{"id":"dev-1e1cd21b","name":"Main Thermal Sensor","ip_address":"192.168.1.50","type":"sensor","status":"online","updated_at":"2026-12-02T13:17:30.316040064+02:00"}
```

### 5. Валідація — `POST` без обов'язкових полів → `400`

```bash
curl -i -X POST http://localhost:8080/api/v1/devices \
  -H "Content-Type: application/json" \
  -d '{"name":"Incomplete"}'
```

```text
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Wed, 02 Dec 2026 11:17:30 GMT
Content-Length: 52

fields 'name', 'ip_address' and 'type' are required
```

Повний журнал усіх запитів я зберіг у файлі [`curl_output.txt`](./curl_output.txt).

---

## Відповіді на контрольні питання

**1. Чим відрізняється архітектурний стиль REST від RPC за принципами адресації
та набором операцій?**

REST адресує *ресурси* унікальними URI (`/api/v1/devices/{id}`), а дія над
ресурсом виражається стандартним HTTP-методом (GET/POST/PUT/DELETE) — набір
операцій фіксований і однаковий для будь-якого ресурсу. RPC натомість адресує
*дії* (наприклад, `/createDevice`, `/getDeviceStatus`) — кожна операція має
власну назву й ендпоінт, а набір методів необмежений і специфічний для
конкретного сервісу. REST орієнтований на стан ресурсу й уніфікований
інтерфейс, RPC — на виклик довільної процедури.

**2. У чому полягає відмінність між безпечними (`safe`) та ідемпотентними
(`idempotent`) HTTP-методами? До якої категорії належать GET, POST, PUT,
DELETE?**

*Безпечний* метод не змінює стан ресурсу на сервері (лише читання).
*Ідемпотентний* метод можна виконати повторно з тими самими параметрами й
отримати той самий результат на сервері (стан ресурсу після N однакових
запитів такий самий, як після одного).

- `GET` — безпечний і ідемпотентний (лише читання).
- `POST` — не безпечний і не ідемпотентний (кожен виклик у загальному випадку
  створює новий ресурс, повторний запит зі своєю валідною адресою й даними
  може створити дублікат).
- `PUT` — не безпечний (змінює стан), але ідемпотентний (повторне накладання
  тих самих даних дає той самий кінцевий стан ресурсу).
- `DELETE` — не безпечний, але ідемпотентний (повторне видалення вже
  видаленого ресурсу залишає систему в тому самому стані — ресурсу немає).

**3. Які переваги надає маршрутизатор Chi над стандартним `http.ServeMux` при
побудові комплексних API? Що таке дерево Radix Tree?**

Chi підтримує іменовані параметри шляху (`/{id}`) з витягуванням через
`chi.URLParam`, вкладені суб-роутери (`r.Route`) зі спільними префіксами й
власним набором Middleware, зручний конвеєр Middleware (`Use`), групування
маршрутів і версіонування API, лишаючись повністю сумісним з
`http.Handler`/`http.HandlerFunc`. Стандартний `http.ServeMux` (до Go 1.22) не
мав параметрів шляху та гнучкого вкладення груп маршрутів, що ускладнює
побудову комплексних REST API.

Radix Tree (стиснене префіксне дерево) — структура даних, у якій спільні
префікси шляхів маршрутів зберігаються один раз у вигляді загальних вузлів;
зіставлення конкретного URL з маршрутом відбувається за проходом цього дерева
за сегментами шляху, що дає пошук за час, практично незалежний від загальної
кількості зареєстрованих маршрутів, і ефективно підтримує параметризовані
сегменти.

**4. Чому для in-memory репозиторію у конкурентному вебсервері обов'язково
використовувати `sync.RWMutex`, а не звичайний `sync.Mutex` або незахищену
карту?**

HTTP-сервер Go обробляє кожен вхідний запит у власній горутині, тож кілька
запитів можуть одночасно читати й писати в одну мапу. Незахищена `map` при
одночасному читанні й записі з різних горутин спричиняє панику середовища
виконання (`fatal error: concurrent map read and map write`) — Go не гарантує
безпеку даних для мапи без зовнішньої синхронізації. Звичайний `sync.Mutex`
коректний, але серіалізує навіть одночасні операції читання (`GetAll`,
`GetByID`), хоча читання одне одному не заважають. `sync.RWMutex` дозволяє
довільній кількості читачів працювати одночасно (`RLock`) і надає
ексклюзивний доступ лише на час запису (`Lock`), що підвищує пропускну
здатність сервісу, де читання відбувається значно частіше, ніж запис —
типовий профіль навантаження REST API реєстру пристроїв.

