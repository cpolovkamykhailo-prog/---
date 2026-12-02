# Практична робота № 8 — Рівень 1

**ПІБ:** Половка Михайло Михайлович

**Тема:** Асинхронна обробка черг та роздача потокового медіа HLS (зробив лише Рівень 1)

## Мета роботи

У цій роботі я розбирався з побудовою асинхронних клієнт-серверних
архітектур на базі брокера повідомлень RabbitMQ (AMQP 0-9-1): підняв брокер у
Docker, написав сервіс-виробник (Producer), який публікує завдання на обробку
відео в стійку (durable) черги, та базовий фоновий обробник (Worker), що
читає завдання з ручним підтвердженням доставки (`msg.Ack(false)`).

## Що я реалізував (Рівень 1)

- `go.mod` — модуль `media-pipeline`.
- `docker-compose.yml` — сервіс `rabbitmq:3-management` (контейнер
  `rabbitmq-service`), порти `5672` (AMQP) та `15672` (вебпанель), користувач
  `guest`/`guest`.
- `model/video_task.go` — структура `VideoTask{ID uuid.UUID, Filename string,
  Resolution string, CreatedAt time.Time}`.
- `cmd/producer/main.go` — підключається через `amqp.Dial()`, оголошує durable
  черги `video_tasks` через `ch.QueueDeclare()`, серіалізує `VideoTask` у JSON
  і публікує повідомлення через `ch.Publish()` з `DeliveryMode: amqp.Persistent`.
- `cmd/worker/main.go` — підключається до тієї ж черги, відкриває
  `ch.Consume()` з `autoAck = false`, у циклі десеріалізує JSON, логує початок
  і завершення обробки та підтверджує `msg.Ack(false)`.

Пули горутин, `Qos`, Dead Letter Exchange, HLS-сервер і статична сторінка —
це вже Рівень 2/3, я їх свідомо не робив в рамках цієї роботи.

## Хід роботи

1. Підняв брокер:
   ```bash
   $ docker compose up -d
   ...
   rabbitmq-service  | 2026-12-02 11:27:41.225428+00:00 [info] Ready to start client connection listeners
   rabbitmq-service  | 2026-12-02 11:27:41.226659+00:00 [info] started TCP listener on [::]:5672
   rabbitmq-service  | 2026-12-02 11:27:41.309731+00:00 [info] Server startup complete; 5 plugins started.
   rabbitmq-service  | 2026-12-02 11:27:41.309731+00:00 [info]  * rabbitmq_management
   rabbitmq-service  | 2026-12-02 11:27:41.392637+00:00 [info] Time to start RabbitMQ: 9245 ms

   $ docker compose ps
   NAME               IMAGE                   STATUS         PORTS
   rabbitmq-service   rabbitmq:3-management   Up             0.0.0.0:5672->5672/tcp, 0.0.0.0:15672->15672/tcp
   ```

2. Запустив Worker (чекає на повідомлення):
   ```bash
   $ go run ./cmd/worker
   2026/12/02 13:27:48 [WORKER] Connecting to RabbitMQ at amqp://guest:***@localhost:5672/...
   2026/12/02 13:27:48 [WORKER] Waiting for messages. To exit press CTRL+C
   ```

3. Запустив Producer двічі, щоб опублікувати два завдання:
   ```bash
   $ go run ./cmd/producer
   2026/12/02 13:27:57 [PRODUCER] Connecting to RabbitMQ at amqp://guest:***@localhost:5672/...
   2026/12/02 13:27:57 [PRODUCER] Published task ID=aad84457-caa4-4b97-977a-82bae46538ca Filename="keynote.mp4" Resolution="1080p"

   $ go run ./cmd/producer
   2026/12/02 13:27:58 [PRODUCER] Connecting to RabbitMQ at amqp://guest:***@localhost:5672/...
   2026/12/02 13:27:58 [PRODUCER] Published task ID=dccca59b-60fd-461a-820d-7d906d468589 Filename="keynote.mp4" Resolution="1080p"
   ```

4. У терміналі з worker-ом (той самий процес, що й у кроці 2) з'явилися
   логи обробки обох завдань:
   ```
   2026/12/02 13:27:57 [WORKER] Received task ID=aad84457-caa4-4b97-977a-82bae46538ca Filename="keynote.mp4" Resolution="1080p"
   2026/12/02 13:27:57 [WORKER] [DONE] Task ID=aad84457-caa4-4b97-977a-82bae46538ca processed successfully -> Sending ACK
   2026/12/02 13:27:58 [WORKER] Received task ID=dccca59b-60fd-461a-820d-7d906d468589 Filename="keynote.mp4" Resolution="1080p"
   2026/12/02 13:27:58 [WORKER] [DONE] Task ID=dccca59b-60fd-461a-820d-7d906d468589 processed successfully -> Sending ACK
   ```

5. Щоб перевірити стан черги, звернувся до RabbitMQ Management API
   (http://localhost:15672, guest/guest) — лічильники черги `video_tasks`
   після обробки:
   ```bash
   $ curl -s -u guest:guest http://localhost:15672/api/queues/%2F/video_tasks
   messages: 0  messages_ready: 0  ack total: 2  publish total: 2
   ```
   Два опубліковані повідомлення, два підтверджені (`ack`), черга порожня —
   тобто доставка та ручне підтвердження (`msg.Ack(false)`) спрацювали так,
   як і очікувалось.

## Як відтворити запуск

1. ```bash
   docker compose up -d
   ```
   Можна перевірити вебпанель керування: http://localhost:15672 (guest/guest).
2. Запустити worker в одному терміналі (буде чекати повідомлень):
   ```bash
   go run ./cmd/worker
   ```
3. У другому терміналі опублікувати завдання (можна кілька разів):
   ```bash
   go run ./cmd/producer
   ```
4. У вебпанелі RabbitMQ (Queues -> `video_tasks`) подивитись лічильники
   `Ready`/`Unacked`/`Total` або через API: `curl -u guest:guest http://localhost:15672/api/queues/%2F/video_tasks`.
5. Зупинити брокер: `docker compose down`.

## Структура проєкту

```
pr-8/
├── docker-compose.yml
├── go.mod
├── go.sum
├── model/
│   └── video_task.go
└── cmd/
    ├── producer/
    │   └── main.go
    └── worker/
        └── main.go
```
