# Email Worker

Сервис отправки писем на Go. Получает задачи из RabbitMQ, проверяет их и отправляет текстовые письма через Yandex Cloud Postbox.

Для работы с Postbox используется SES-совместимый API и AWS SDK for Go v2. HTTP API и база данных сервису не требуются.

```text
FastAPI → RabbitMQ → Email Worker → Yandex Cloud Postbox
```

Интеграция с FastAPI используется для подтверждения email: бэкенд формирует ссылку, Worker отправляет письмо, а проверку токена выполняет бэкенд.

## Требования

- Go 1.27.4
- RabbitMQ с доступом по AMQP 0-9-1
- Подтверждённый домен в Yandex Cloud Postbox и ключ сервисного аккаунта с правом отправки писем

## Запуск

Команды выполняются из корня репозитория.

### Конфигурация

Создайте `app/.env` с настройками подключения:

```dotenv
POSTBOX_ENDPOINT=https://postbox.cloud.yandex.net
POSTBOX_REGION=ru-central1
EMAIL_FROM=no-reply@example.com

RABBITMQ_URL=amqp://user:password@localhost:5672/dev_host
RABBITMQ_QUEUE=email.send

AWS_ACCESS_KEY_ID=your-access-key-id
AWS_SECRET_ACCESS_KEY=your-secret-access-key
```

Замените адрес отправителя, учётные данные RabbitMQ и ключи доступа своими значениями. Адрес отправителя должен принадлежать подтверждённому домену Postbox.

| Переменная | Описание |
| --- | --- |
| `POSTBOX_ENDPOINT` | Адрес API Postbox |
| `POSTBOX_REGION` | Регион для подписи запросов |
| `EMAIL_FROM` | Адрес отправителя |
| `RABBITMQ_URL` | AMQP URL, включая учётные данные и vhost |
| `RABBITMQ_QUEUE` | Очередь входящих задач |
| `AWS_ACCESS_KEY_ID` | Идентификатор статического ключа |
| `AWS_SECRET_ACCESS_KEY` | Секретная часть ключа |

Первые пять переменных обязательны. Ключи загружает AWS SDK; вместо переменных окружения можно использовать настроенный AWS-профиль.

Хост RabbitMQ зависит от способа запуска:

| Запуск Worker | Хост RabbitMQ |
| --- | --- |
| `go run` на Mac, брокер с опубликованным портом `5672` | `localhost` |
| Docker Desktop на Mac, брокер с опубликованным портом `5672` | `host.docker.internal` |
| Сервер | Адрес брокера, доступный серверу |

Worker и FastAPI должны подключаться к одному брокеру и vhost. Рабочие env-файлы исключены из Git и контекста сборки Docker.

### RabbitMQ

При запуске сервис создаёт durable-очереди и direct exchange:

| Ресурс | Имя при `RABBITMQ_QUEUE=email.send` |
| --- | --- |
| Основная очередь | `email.send` |
| Dead-letter exchange | `email.send.dlx` |
| Dead-letter queue | `email.send.dlq` |
| Routing key для DLQ | `email.send.dlq` |

Перенаправление отклонённых сообщений настраивается отдельно через RabbitMQ policy. Для локального брокера в контейнере `rabbit-dev` и vhost `dev_host`:

```bash
docker exec rabbit-dev rabbitmqctl set_policy \
  --vhost dev_host \
  --apply-to queues \
  --priority 1 \
  email-send-dlx \
  '^email\.send$' \
  '{"dead-letter-exchange":"email.send.dlx","dead-letter-routing-key":"email.send.dlq"}'
```

Примените policy до запуска сервиса. Без неё отклонённые сообщения не попадут в DLQ. При другом имени очереди измените pattern, exchange и routing key в policy; сервис использует имена `<queue>.dlx` и `<queue>.dlq`.

### Docker Compose

`docker-compose.yaml` запускает Worker и использует `app/.env`. RabbitMQ настраивается и запускается отдельно.

```bash
docker compose config --quiet
docker compose up -d --build
docker compose logs -f email-worker
```

Остановка и повторный запуск:

```bash
docker compose stop email-worker
docker compose start email-worker
```

Удаление контейнера Worker и его сети:

```bash
docker compose down
```

Образ собирается в два этапа. В итоговый образ копируется исполняемый файл; процесс работает без прав root. Политика `restart: unless-stopped` включает автоматический перезапуск, кроме ручной остановки.

### Запуск через Go

Приложение читает переменные окружения и не загружает `.env` автоматически:

```bash
go mod download

set -a
source app/.env
set +a

go run ./app
```

Остановка — `Ctrl+C` или `SIGTERM`.

## Формат сообщения

```json
{
  "id": "email-task-001",
  "to": "recipient@example.com",
  "subject": "Подтверждение регистрации",
  "body": "Спасибо за регистрацию!"
}
```

Все поля обязательны и имеют тип `string`. Пустые строки и строки из пробелов не принимаются. В `to` указывается один адрес без имени получателя и пробелов по краям. Неизвестные поля и дополнительные JSON-значения отклоняются.

Для публикации через default exchange:

| Параметр | Значение |
| --- | --- |
| Exchange | `""` |
| Routing key | Значение `RABBITMQ_QUEUE` |
| Content type | `application/json` |
| Delivery mode | `2` — persistent |

Производитель и сервис должны подключаться к одному vhost.

## Интеграция с FastAPI

В `api-backend` задачи формируются моделью `EmailTask` и публикуются через FastStream в `email.send`. Для текущей интеграции значение `RABBITMQ_QUEUE` у Worker должно быть `email.send`.

Публикация использует persistent-сообщения, publisher confirms и возврат ошибки при отсутствии маршрута. ID задачи также передаётся в AMQP `message_id`.

При создании логина по email бэкенд сохраняет неподтверждённый адрес и публикует письмо со ссылкой вида `/confirm-email#token=...`. Повторная отправка доступна из профиля. Подпись токена, срок его действия и обновление `email_verified_at` обрабатываются в FastAPI.

## Обработка задач

Сообщения обрабатываются последовательно с `prefetch=1`. Перед обработкой каждой задачи выдерживается пауза в одну секунду. Таймаут обработки — 15 секунд, без учёта паузы.

- После принятия письма Postbox сервис подтверждает сообщение через ACK.
- Некорректный JSON или ошибка валидации приводят к `Reject(false)`. При настроенной policy сообщение уходит в DLQ, обработка очереди продолжается.
- Ошибки отправки, ACK или Reject завершают работу сервиса. Неподтверждённые сообщения возвращаются в очередь при закрытии канала.
- При остановке отменяется активная обработка, закрываются канал и соединение RabbitMQ.

Возможна повторная отправка письма при сбое между принятием письма Postbox и ACK. Поле `id` пока не используется для дедупликации. Автоматического переподключения к RabbitMQ нет.

## Логи

Сервис пишет JSON в stdout. Для обработанной задачи доступны `queue`, `delivery_tag`, `task_id`, `message_id` и `duration_ms`. Замер длительности не включает секундную паузу.

```json
{
  "level": "INFO",
  "msg": "Email delivery processed",
  "queue": "email.send",
  "delivery_tag": 1,
  "task_id": "email-task-001",
  "message_id": "postbox-message-id",
  "duration_ms": 386
}
```

Это событие означает, что Postbox принял письмо и вызов ACK завершился без ошибки. Доставка в почтовый ящик получателя происходит отдельно.

Отклонённые задачи записываются с уровнем `WARN`; ошибки обработки, ACK и Reject — с уровнем `ERROR`.

## Тесты

```bash
go test ./...
go vet ./...
```

Unit-тестам не нужны подключения к RabbitMQ и Postbox.

## План версий

### 1.0

- [x] Структурированное логирование
- [x] Dockerfile и Docker Compose
- [x] Интеграция с FastAPI и подтверждение email
- [ ] Проверка развёртывания на сервере

Локально проверены отправка письма из контейнера, остановка и повторный запуск Worker, а также сценарий подтверждения email через FastAPI и фронтенд. Релиз пока не опубликован.

### 2.0

- Повторные попытки и классификация ошибок Postbox
- Учёт квот и ограничение скорости для нескольких экземпляров
- Переподключение к RabbitMQ
- Завершение активной задачи при остановке
- Защита от повторной отправки
- HTML-шаблоны
- Расширение тестов и автоматизация интеграционных проверок

История изменений — [CHANGELOG.md](CHANGELOG.md).
