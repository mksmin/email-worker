# Email Worker

Сервис отправки писем на Go. Получает задачи из RabbitMQ, проверяет их и отправляет текстовые письма через Yandex Cloud Postbox.

Для работы с Postbox используется SES-совместимый API и AWS SDK for Go v2. HTTP API и база данных сервису не требуются.

## Требования

- Go 1.27.4
- RabbitMQ с доступом по AMQP 0-9-1
- Подтверждённый домен в Yandex Cloud Postbox и ключ сервисного аккаунта с правом отправки писем

## Запуск

Команды выполняются из корня репозитория.

### Конфигурация

Создайте `.env` с настройками подключения:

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

### Запуск сервиса

Приложение читает переменные окружения и не загружает `.env` автоматически:

```bash
go mod download

set -a
source .env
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

## Обработка задач

Сообщения обрабатываются последовательно с `prefetch=1`. Перед обработкой каждой задачи выдерживается пауза в одну секунду. Таймаут обработки — 15 секунд, без учёта паузы.

- После принятия письма Postbox сервис подтверждает сообщение через ACK.
- Некорректный JSON или ошибка валидации приводят к `Reject(false)`. При настроенной policy сообщение уходит в DLQ, обработка очереди продолжается.
- Ошибки отправки, ACK или Reject завершают работу сервиса. Неподтверждённые сообщения возвращаются в очередь при закрытии канала.
- При остановке отменяется активная обработка, закрываются канал и соединение RabbitMQ.

Возможна повторная отправка письма при сбое между принятием письма Postbox и ACK. Поле `id` пока не используется для дедупликации. Автоматического переподключения к RabbitMQ нет.

## Тесты

```bash
go test ./...
go vet ./...
```

Unit-тестам не нужны подключения к RabbitMQ и Postbox.

## План версий

### 1.0

- [ ] Структурированное логирование
- [ ] Dockerfile и конфигурация развёртывания
- [ ] Интеграция с FastAPI

### 2.0

- Повторные попытки и классификация ошибок Postbox
- Учёт квот и ограничение скорости для нескольких экземпляров
- Переподключение к RabbitMQ
- Завершение активной задачи при остановке
- Защита от повторной отправки
- HTML-шаблоны
- Расширение тестов и автоматизация интеграционных проверок

История изменений — [CHANGELOG.md](CHANGELOG.md).
