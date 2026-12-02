# Практична робота № 7 — Рівень 1

**ПІБ:** Половка Михайло Михайлович

**Тема:** Реалізація міжсервісної взаємодії за протоколом gRPC

**Рівень виконання:** Рівень 1 (Базовий). Рівні 2 (Server Streaming `TrackProgress`) та
3 (Unary Interceptor з автентифікацією) я свідомо не робив — лишив їх поза межами
цієї роботи.

## Мета роботи

- Опанувати концепцію RPC та архітектурні відмінності gRPC від REST API.
- Засвоїти мову опису інтерфейсів Protocol Buffers (proto3) для побудови строгого
  бінарного контракту міжсервісної взаємодії.
- Опанувати інструментарій кодогенерації `protoc` із плагінами `protoc-gen-go` та
  `protoc-gen-go-grpc`.
- Реалізувати gRPC-сервер, що обробляє два Unary RPC-методи (`SubmitJob`,
  `GetJobStatus`), та перевірити його роботу власним gRPC-клієнтом.

## Опис проєкту

Я реалізував внутрішній мікросервіс обробки медіафайлів **Media Processing
Service**. Клієнт реєструє завдання на конвертацію файлу (`SubmitJob`), сервер
генерує UUID завдання, зберігає його в потокобезпечному in-memory сховищі
(`sync.RWMutex`) зі статусом `QUEUED` і повертає відповідь. Клієнт може опитати
поточний статус завдання за його `job_id` (`GetJobStatus`); якщо такого завдання
немає — сервер повертає стандартну gRPC-помилку `codes.NotFound`.

### Структура проєкту

```
pr-7/
├── go.mod
├── proto/
│   ├── media.proto        # контракт gRPC (proto3)
│   ├── media.pb.go         # згенеровано protoc --go_out
│   └── media_grpc.pb.go    # згенеровано protoc --go-grpc_out
├── cmd/
│   ├── server/main.go      # gRPC-сервер на :50051
│   └── client/main.go      # консольний gRPC-клієнт
└── README.md
```

### Контракт `proto/media.proto`

- `enum MediaFormat` — `MEDIA_FORMAT_UNSPECIFIED(0)`, `MEDIA_FORMAT_PNG(1)`,
  `MEDIA_FORMAT_JPEG(2)`, `MEDIA_FORMAT_WEBP(3)`, `MEDIA_FORMAT_MP4(4)`.
- `message ProcessMediaRequest` — `client_id`, `filename`, `target_format`,
  `quality_level`.
- `message JobResponse` — `job_id`, `status`, `created_at`.
- `message GetJobStatusRequest` — `job_id`.
- `message JobStatusResponse` — `job_id`, `status`, `progress_percent`,
  `completed_at`.
- `service MediaService` — `SubmitJob(ProcessMediaRequest) returns (JobResponse)`,
  `GetJobStatus(GetJobStatusRequest) returns (JobStatusResponse)`.

## Інструкція запуску

### 1. Передумови

- Go 1.22+ (у середовищі збірки використано Go 1.27.4).
- `protoc` (Protocol Buffer Compiler), версія 36.1.
- Плагіни `protoc-gen-go` та `protoc-gen-go-grpc`, встановлені через:

  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  export PATH="$PATH:$(go env GOPATH)/bin"
  ```

### 2. Ініціалізація модуля (вже зроблено в репозиторії)

```bash
go mod init media-service
```

### 3. Генерація Go-коду з контракту

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/media.proto
```

### 4. Збірка та залежності

```bash
go mod tidy
go build ./...
```

### 5. Запуск сервера

```bash
go run ./cmd/server
# або: go build -o pr7_server ./cmd/server && ./pr7_server
```

Сервер слухає TCP-порт `:50051`.

### 6. Запуск клієнта (в іншому терміналі)

```bash
go run ./cmd/client
# або: go build -o pr7_client ./cmd/client && ./pr7_client
```

Клієнт послідовно викликає `SubmitJob`, потім `GetJobStatus` для щойно створеного
завдання, а також `GetJobStatus` для неіснуючого `job_id`, щоб продемонструвати
обробку помилки `codes.NotFound`.

## Вивід виконання

Запустив спочатку сервер, а потім клієнта в іншому терміналі. Нижче вивід, який
я отримав.

### Лог сервера (`cmd/server/main.go`)

```text
2026/12/02 13:17:47 [SERVER] Starting Media Processing gRPC service on :50051...
2026/12/02 13:17:54 [STORAGE] Job registered: ID=3b20e402-3f0c-488d-b779-74b84cc57cee Filename=input_video.mov TargetFormat=MEDIA_FORMAT_MP4 Status=QUEUED
```

### Вивід клієнта (`cmd/client/main.go`)

```text
=== Media Processing Service CLI Client (Рівень 1) ===

[Step 1] Submitting a new media processing job...
[SUCCESS] Job created:
  - Job ID:   3b20e402-3f0c-488d-b779-74b84cc57cee
  - Status:   QUEUED
  - CreatedAt: 2026-12-02 13:17:54

[Step 2] Checking job status via GetJobStatus...
[SUCCESS] Current job state:
  - Job ID:   3b20e402-3f0c-488d-b779-74b84cc57cee
  - Status:   QUEUED
  - Progress: 0%

[Step 3] Checking status of a non-existent job (expects NotFound)...
[EXPECTED ERROR] rpc error: code = NotFound desc = job "does-not-exist" not found

=== Client run finished ===
```

`grpcurl` у мене на машині не було встановлено (`which grpcurl` нічого не знаходить),
тому обидва Unary-методи я перевіряв власним Go-клієнтом `cmd/client/main.go`, який
підключався до запущеного сервера на `localhost:50051`.

## Відповіді на контрольні питання

**2. Яку роль відіграють номери полів (Field Numbers / Tags) у файлах визначення
Protocol Buffers? Чому їх не можна змінювати після випуску сервісу в експлуатацію?**

Номер поля — це не просто порядковий номер у тексті `.proto`, а ідентифікатор поля
*у двійковому wire-форматі* повідомлення. Під час серіалізації Protobuf записує в
потік пару «тег (field number + wire type) → значення», а не ім'я поля. Саме за цим
тегом парсер при десеріалізації впізнає, яке значення до якого поля належить,
незалежно від того, в якому порядку поля йдуть у `.proto`-файлі чи в самому
бінарному потоці. Якщо після релізу сервісу змінити номер поля (або перевикористати
номер видаленого поля для нового поля іншого типу), старі клієнти й нові сервери
(або навпаки) почнуть інтерпретувати одні й ті самі байти як дані зовсім іншого
поля — це призводить до мовчазного пошкодження даних, а не до явної помилки.
Тому номери полів незмінні назавжди: нові поля отримують нові, ще не використані
номери, а видалені поля номери яких більше ніколи не повторно використовуються
(їх прийнято резервувати через `reserved`).

**3. Чим відрізняються скалярні типи даних Protobuf від перелічуваних типів `enum`?
Чому перше значення будь-якого `enum` у proto3 обов'язково повинно мати індекс `0`?**

Скалярні типи (`string`, `int32`, `int64`, `bool`, `bytes` тощо) кодують довільне
значення відповідного примітивного типу і не накладають обмежень на множину
допустимих значень — рядок може містити будь-який текст, число — будь-яке значення
в межах розрядності. `enum`, навпаки, визначає *закриту, іменовану* множину
допустимих цілочисельних констант: це спосіб зробити контракт строгішим і
самодокументованим (замість рядка `"png"` — явно перелічена константа
`MEDIA_FORMAT_PNG`), при цьому на рівні wire-формату `enum` все одно кодується як
звичайне ціле число (varint), як `int32`.

Перше значення `enum` у proto3 зобов'язане мати індекс `0`, тому що в proto3 немає
концепції «поле не встановлене» для скалярних і enum-полів — усі поля мають
значення за замовчуванням, яке відповідає нульовому стану типу (порожній рядок,
`0`, `false`). Для `enum` значенням за замовчуванням є саме той варіант, якому
присвоєно номер `0`. Якщо не визначити явно варіант з індексом `0` (за конвенцією —
`*_UNSPECIFIED`), будь-яке повідомлення, у якому відправник забув встановити
`enum`-поле, буде невідрізнимим від повідомлення з конкретним змістовним значенням,
що приховує логічні помилки «поле забули заповнити».

**5. Яким чином gRPC-сервер організовує повернення помилок клієнту? Чому не
рекомендується повертати помилки у вигляді звичайних рядків у тілі відповіді?**

gRPC має вбудований, протокольний механізм обробки помилок, окремий від звичайних
повідомлень-відповідей. Кожен RPC-виклик завершується gRPC-статусом — парою
`(code, message)` (а також опційними деталями), де `code` — одне зі стандартизованих
значень `codes.*` (`OK`, `NotFound`, `InvalidArgument`, `Unauthenticated`,
`PermissionDenied`, `Internal` тощо). На сервері статус формується функцією
`status.Errorf(codes.NotFound, "...")` (як у `GetJobStatus` цього проєкту) і
передається клієнту окремим службовим полем gRPC-відповіді (HTTP/2 trailer
`grpc-status`/`grpc-message`), а не як частина Protobuf-повідомлення в тілі. Клієнт
дістає цей статус через `status.FromError(err)` / `status.Code(err)`.

Повертати помилку просто рядком у тілі звичайного успішного повідомлення
(наприклад, полем `error string` у `JobStatusResponse`) погано тому, що: (1) клієнт
втрачає стандартний, машинно-читаний спосіб розрізнити типи помилок (`NotFound` vs
`PermissionDenied` vs `Internal`) і змушений парсити довільний текст; (2) така
помилка не інтегрується з інфраструктурою gRPC — retry-політиками, deadline-
логікою, middleware/interceptor'ами, трасуванням, які орієнтуються саме на
grpc-status; (3) RPC формально завершується як "успішний" (`OK`), що ламає
семантику й ускладнює моніторинг і логування на рівні транспорту.

## Відомі обмеження (поза межами Рівня 1)

- `TrackProgress` (Server Streaming RPC) — не реалізовано (Рівень 2).
- Unary Interceptor з автентифікацією через `x-api-key` та хронометраж — не
  реалізовано (Рівень 3).

