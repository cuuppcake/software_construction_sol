# Архитектура ВышМаркет

Проект реализован на Go и состоит из трёх сервисов. Orders и Payments используют отдельные базы PostgreSQL и взаимодействуют через RabbitMQ.

```mermaid
flowchart LR
    Client[Клиент] --> G[Gateway]
    G -->|/orders| O[Orders]
    G -->|/accounts| P[Payments]
    O <--> OD[(orders_db)]
    P <--> PD[(payments_db)]
    O --> R([payment.requested]) --> P
    P --> F([payment.result]) --> O
```

## Структура проекта

- `cmd` — точки входа сервисов.
- `internal/app` — сборка зависимостей.
- `internal/gateway` — маршрутизация запросов.
- `internal/orders` — работа с заказами.
- `internal/payments` — работа со счетами и оплатой.
- `internal/events` — структуры сообщений.
- `internal/rabbit` — взаимодействие с RabbitMQ.
- `internal/outbox` — хранение и отправка событий.
- `migrations` — создание таблиц.
- `tests` — сквозные тесты.

## API

| Метод | Путь | Действие |
|---|---|---|
| POST | /accounts | Создание счёта |
| POST | /accounts/top-ups | Пополнение |
| GET | /accounts/balance | Просмотр баланса |
| POST | /orders | Создание заказа |
| GET | /orders | Список заказов |
| GET | /orders/{id}/status | Статус заказа |

Пользователь определяется по заголовку `X-User-ID`. Суммы хранятся в копейках.

## Обработка заказа

1. Orders сохраняет заказ со статусом `NEW` и событие в outbox одной транзакцией.
2. RabbitMQ передаёт запрос на оплату в Payments.
3. Payments сохраняет сообщение в inbox, проверяет баланс и выполняет списание.
4. Результат оплаты отправляется через outbox в RabbitMQ.
5. Orders меняет статус на `FINISHED` или `CANCELLED`.

## Гарантии

- Transactional Inbox и Outbox обеспечивают надёжную обработку событий.
- Уникальность `order_id` предотвращает повторное списание.
- Атомарные SQL-запросы защищают баланс при параллельных операциях.
- Ручные подтверждения и повторная отправка обеспечивают доставку at-least-once.
- Повторная обработка результата не меняет конечный статус заказа.