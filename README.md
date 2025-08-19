# Subscriptions Service

Сервис для управления подписками пользователей на различные онлайн-сервисы.

## Описание

Этот сервис позволяет:

- Создавать, обновлять и получать подписки пользователей
- Рассчитывать общую стоимость подписок
- Хранить даты начала и окончания подписок в формате `YYYY-MM`
- Интеграция с PostgreSQL
- Документация API через Swagger

## Стек технологий

- Go 1.24
- PostgreSQL
- Docker + Docker Compose
- Gorilla Mux (роутинг)
- Zap (логирование)
- Swagger (документация API)

## Установка и запуск

1. Клонируйте репозиторий:

```bash
git clone https://github.com/<ваш-логин>/subscriptions-service.git
cd subscriptions-service
```

2. Запустите сервис через Docker Compose:

```bash
docker-compose up --build
```

Сервис будет доступен на: `http://localhost:8080`  
Swagger документация: `http://localhost:8080/swagger/index.html`

## Примеры API запросов

### Создание подписки

```bash
curl -X POST http://localhost:8080/subscriptions \
-H "Content-Type: application/json" \
-d '{
  "service_name": "Netflix",
  "price": 500,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "2025-09"
}'
```

### Обновление подписки

```bash
curl -X PUT http://localhost:8080/subscriptions/<subscription_id> \
-H "Content-Type: application/json" \
-d '{
  "service_name": "VPN",
  "price": 1000,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "2025-09",
  "end_date": "2025-12"
}'
```

### Получение всех подписок

```bash
curl http://localhost:8080/subscriptions
```

### Получение общей суммы подписок пользователя

```bash
curl http://localhost:8080/subscriptions/total?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba
```

## Docker

Сервис готов к запуску через Docker Compose. В `docker-compose.yml` уже настроены контейнеры:

- `subscriptions-service` — сервис на Go
- `subscriptions-db` — PostgreSQL база данных

## Swagger

Документация доступна после запуска сервиса по адресу:

```
http://localhost:8080/swagger/index.html
```