# wheres-my-pizza

**wheres-my-pizza** — это микросервисная система для управления заказами, кухней, уведомлениями и отслеживанием заказов в ресторане.

## Архитектура

Проект реализован на Go и состоит из нескольких сервисов:
- **Order Service** — обработка заказов клиентов.
- **Kitchen Service** — управление процессом приготовления заказов и работой поваров.
- **Tracking Service** — отслеживание статусов заказов и истории изменений.
- **Notification Service** — отправка уведомлений о смене статусов заказов.

Взаимодействие между сервисами осуществляется через RabbitMQ. Для хранения данных используется PostgreSQL.

## Структура проекта

```
cmd/                — точка входа (main.go)
internal/
	app/              — инициализация и запуск сервисов
	order/            — домен заказов (handlers, services, repository, models)
	kitchen/          — домен кухни (service, repository, models)
	tracking/         — домен отслеживания (handlers, services, repository, models)
	notification/     — домен уведомлений (services, models)
	shared/           — общие модули: брокер сообщений, логгер, работа с БД
migrations/         — SQL-миграции для PostgreSQL
pkg/env/            — работа с переменными окружения
compose.yml         — docker-compose для запуска инфраструктуры (PostgreSQL, RabbitMQ)
Makefile            — команды для сборки и запуска сервисов
```

## Быстрый старт

1. **Запуск инфраструктуры:**
	 ```bash
	 docker compose up -d
	 ```

2. **Сборка приложения:**
	 ```bash
	 make build
	 ```

3. **Запуск сервисов:**
	 - Order Service:
		 ```bash
		 make run-order
		 ```
	 - Kitchen Service:
		 ```bash
		 go run ./cmd/main.go --mode=kitchen-service
		 ```
	 - Tracking Service:
		 ```bash
		 make run-tracking
		 ```
	 - Notification Service:
		 ```bash
		 make run-notification
		 ```

## Переменные окружения

- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`
- `RABBIT_HOST`, `RABBIT_PORT`, `RABBIT_USER`, `RABBIT_PASSWORD`, `RABBIT_VHOST`

## API

- **Order Service:**  
	- `POST /orders` — создать заказ

- **Tracking Service:**  
	- `GET /orders/{order_number}/status` — получить статус заказа  
	- `GET /orders/{order_number}/history` — история изменений  
	- `GET /workers/status` — статус работников кухни

## Миграции

SQL-миграции находятся в папке `migrations/` и автоматически применяются при старте контейнера PostgreSQL.

## Зависимости

- Go 1.24+
- PostgreSQL 15+
- RabbitMQ 3+

---

