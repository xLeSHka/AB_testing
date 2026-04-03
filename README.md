# LOTTY A/B Platform — Документация сдачи проекта
Проект с индивидуального тура прода, нуждается в небольшой доработке
> Backend A/B-тестирования · Go · PostgreSQL · ClickHouse · Redis · Kafka

| Артефакт | Статус |
|---|---|
| Runbook запуска и проверки | ✅ |
| Пакет тестовых данных и сценариев демо | ✅ |
| Архитектурный пакет диаграмм (C4 L1/L2/L3) | ✅ |
| Отчёт по тестированию | ✅ |
| Набор подтверждений наблюдаемости (B9) | ✅ |
| Матрица соответствия задание-критерий-реализация | ✅ |

---

## Содержание

1. [Runbook запуска и проверки (B1)](#1-runbook-запуска-и-проверки-b1)
2. [Пакет тестовых данных и сценарии демо](#2-пакет-тестовых-данных-и-сценарии-демо)
3. [Архитектурный пакет диаграмм (B7)](#3-архитектурный-пакет-диаграмм-b7)
4. [Карта репозитория (B7-8)](#4-карта-репозитория-b7-8)
5. [Ключевые архитектурные решения (B7-4)](#5-ключевые-архитектурные-решения-b7-4)
6. [Ключевые ограничения и упрощения (B7-9)](#6-ключевые-ограничения-и-упрощения-b7-9)
7. [Отчёт по тестированию (B8)](#7-отчёт-по-тестированию-b8)
8. [Эксплуатационная готовность и наблюдаемость (B9)](#8-эксплуатационная-готовность-и-наблюдаемость-b9)
9. [Матрица соответствия (B7-3)](#9-матрица-соответствия-b7-3)

---

## 1. Runbook запуска и проверки (B1)

### 1.1 Предусловия (B1-1)

- **Docker Desktop ≥ 24.x** или Docker Engine ≥ 24.x с Docker Compose v2
- **Свободные порты:** 80 (nginx), 5432 (postgres), 6379 (redis), 9000/9009 (clickhouse), 9092 (kafka), 9090 (prometheus), 3000 (grafana)


### 1.2 Переменные окружения

### 1.2 Переменные окружения

При необходимости переопределить — создай `.env` в корне проекта.

| Переменная | Значение по умолчанию       | Описание                                                                  |
|---|-----------------------------|---------------------------------------------------------------------------|
| `SERVER_PORT` | `8080`                      | Порт HTTP-сервера внутри контейнера                                       |
| `SERVER_HOST` | `0.0.0.0`                   | Хост HTTP-сервера                                                         |
| `IS_CONTROL` | `true`                      | Включает control-режим (управление экспериментами, отчёты)                |
| `IS_EVENT` | `false`                     | Включает event-режим (приём и обработка событий)                          |
| `DB_HOST` | `postgres`                  | Хост PostgreSQL                                                           |
| `DB_PORT` | `5432`                      | Порт PostgreSQL                                                           |
| `DB_USER` | `postgres`                  | Пользователь PostgreSQL                                                   |
| `DB_PASSWORD` | `postgres`                  | Пароль PostgreSQL                                                         |
| `DB_NAME` | `abtesting`                 | База данных PostgreSQL                                                    |
| `CLICKHOUSE_HOST` | `clickhouse`                | Хост ClickHouse                                                           |
| `CLICKHOUSE_PORT` | `9000`                      | Порт ClickHouse (native protocol)                                         |
| `CLICKHOUSE_USERNAME` | `clickhouse`                | Пользователь ClickHouse                                                   |
| `CLICKHOUSE_PASSWORD` | `clickhouse`                | Пароль ClickHouse                                                         |
| `CLICKHOUSE_DATABASE` | `abtesting`                 | База данных ClickHouse                                                    |
| `REDIS_CLUSTER_ADDRS` | `redis:6379`                | Адрес Redis (кэш решений и warm-up флагов)                                |
| `REDIS_DB` | `0`                         | Номер БД Redis                                                            |
| `KAFKA_BROKERS` | `kafka:9092`                | Адрес Kafka-брокера                                                       |
| `KAFKA_PRODUCER_BATCH_TIMEOUT` | `5ms`                       | Таймаут батча Kafka producer                                              |
| `PROMETHEUS_URL` | `http://prometheus:9090`    | URL Prometheus для запросов guardrail-воркера                             |
| `GRAFANA_URL` | `http://grafana:3000`       | URL Grafana                                                               |
| `GRAFANA_METRICS_DASHBOARD_UID` | `exp-custom-metrics`        | UID дашборда Grafana с метриками экспериментов                            |
| `BATCH_SIZE` | `100`                       | Размер батча при записи событий в ClickHouse                              |
| `WINDOW_MINUTE` | `5`                         | Период флаша буфера событий в ClickHouse (минуты)                         |
| `GLOBAL_SALT` | `my_secure_global_salt`     | Глобальная соль для HMAC-хэша субъектов                                   |
| `GLOBAL_HOLDOUT_PCT` | `1000`                      | Глобальный holdout в промилле (1000 = все участвуют, 100 = 10% в holdout) |
| `RANDOM_SECRET` | `<base64-secret>`           | Секрет для подписи JWT-токенов                                            |
| `ADMIN_EMAIL` | `admin@tbank.ru`            | Email начального администратора (создаётся при старте)                    |
| `ADMIN_PASSWORD` | `admiN1234!`                | Пароль начального администратора                                          |
| `DEBUG` | `true`                      | Режим отладки (verbose логи)                                              |
| `TELEGRAM_BOT_TOKEN` | _(необхоидмо)_              | Токен Telegram-бота для уведомлений о guardrail                           |
| `SMTP_HOST` | _(необхоидмо)_             | SMTP-хост для email-уведомлений                                           |
| `SMTP_USERNAME` | _(необхоидмо)_             | SMTP-логин                                                                |
| `SMTP_PASSWORD` | _(необхоидмо)_             | SMTP-пароль                                                               |
| `SMTP_FROM` | _(необхоидмо)_             | Email отправителя                                                         |
| `SLACK_TOKEN` | _(необхоидмо)_             | Slack Bot Token для уведомлений (`xoxb-...`)                              |
| `NOTIFICATION_BACKEND_URL` | `http://notif_backend:8080` | URL сервиса уведомлений (внутренний)                                      |
| `RAMP_DURATION` | `15s`                       | Период тика авторампинга (как часто воркер проверяет ramp-план)           |
| `GUARDRAIL_DURAION` | `20s`                       | Период тика guardrail-воркера (как часто проверяются пороги)              |
| `BATCH_DURATION` | `20s`                       | Период тика  clickhoue writer (как часто отправляются батчи)              |

### 1.3 Команды запуска (B1-2, B1-3)

```bash
# Сборка и запуск всего стека
docker compose up -d --build

# Остановка
docker compose down

# Логи конкретного сервиса
docker compose logs -f control_backend
```

### 1.4 Проверка готовности (B1-4)

**Readiness** — готов принимать запросы (ожидаемое время: до 60 сек):
```bash
curl http://localhost/api/v1/ready
```
Ожидаемый ответ:
```json
{"details":{"cache_warmup":"ok","clickhouse":"ok","postgres":"ok","redis":"ok"},"status":"ready"}
```

**Liveness** — процесс жив:
```bash
curl http://localhost/api/v1/health
```
Ожидаемый ответ: `ok`

### 1.5 Scalar UI

```
http://localhost/api/v1/docs
```

---

## 2. Пакет тестовых данных и сценарии демо

### 2.1 Сквозной Happy Path (B1-5)

Полный цикл: флаг → пользователи → апрув-группа → эксперимент → ревью → запуск → событие → отчёт.

#### Шаг 1. Аутентификация администратора

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "admin@tbank.ru",
  "password": "admiN1234!"
}
```
**Ожидаемый результат:** HTTP 200, JWT-токен. Сохрани как `ADMIN_TOKEN` и в `readme/main.go`.

#### Шаг 2. Создание пользователей

```http
POST /api/v1/users
Authorization: Bearer ADMIN_TOKEN

{
  "email":     "approver@test.ru",
  "full_name": "Bob Approver",
  "password":  "passworD!1",
  "role":      "approver"
}
```
**Ожидаемый результат:** HTTP 201. Сохрани `APPROVER_ID` и в `readme/main.go`.
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email":     "approver@test.ru",
  "password":  "passworD!1"
}
```
**Ожидаемый результат:** HTTP 200, JWT-токен. Сохрани как `APPROVER_TOKEN` и в `readme/main.go`.


```http
POST /api/v1/users
Authorization: Bearer ADMIN_TOKEN

{
  "email":     "approver2@test.ru",
  "full_name": "Bob Approver",
  "password":  "passworD!1",
  "role":      "approver"
}
```
**Ожидаемый результат:** HTTP 201. Сохрани `APPROVER2_ID`и в `readme/main.go`.
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email":     "approver2@test.ru",
  "password":  "passworD!1"
}
```
**Ожидаемый результат:** HTTP 200, JWT-токен. Сохрани как `APPROVER2_TOKEN` и в `readme/main.go`.

```http
POST /api/v1/users
Authorization: Bearer ADMIN_TOKEN

{
  "email":     "experimenter@test.ru",
  "full_name": "Alice Tester",
  "password":  "passworD!1",
  "role":      "experimenter"
}
```
**Ожидаемый результат:** HTTP 201. Сохрани `EXPERIMENTER_ID`и в `readme/main.go`.
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email":     "experimenter@test.ru",
  "password":  "passworD!1"
}
```
**Ожидаемый результат:** HTTP 200, JWT-токен. Сохрани как `EXPERIMENTER_TOKEN` и в `readme/main.go`.

#### Шаг 3. Создание фича-флага

```http
POST /api/v1/features
Authorization: Bearer EXPERIMENTER_JWT

{
  "key": "button_color",
  "default_value": "green",
  "description": "Цвет кнопки Купить",
  "value_type": "string"
}
```
**Ожидаемый результат:** HTTP 201.

#### Возврат default без акктивного экперимента

```http
POST /api/v1/experiments/decide
Authorization: Bearer EXPERIMENTER_JWT

{
  "flags": [
    "button_color"
  ],
  "subject_id": "user_1"
}
```
**Ожидаемый результат:** HTTP 200.


#### Шаг 4. Создание апрув-группы

```http
POST /api/v1/approval-group
Authorization: Bearer EXPERIMENTER_JWT

{
  "approval_threshold": 1,
  "approvers": ["APPROVER_ID"],
  "experimenter_id": "EXPERIMENTER_ID"
}
```
**Ожидаемый результат:** HTTP 201. Сохрани `APPROVAL_GROUP_ID`.
#### Шаг 4.5. Создание правил таргетинга
```http
POST /api/v1/axperiments/targeting
Authorization: Bearer EXPERIMENTER_JWT

{
  "fields": [
    {
      "field": "age",
      "value_type": "number"
    }
  ]
}
```
#### Шаг 5. Создание эксперимента

```http
POST /api/v1/experiments
Authorization: Bearer EXPERIMENTER_JWT

{
  "flag_key": "button_color",
  "name": "Button Color Experiment",
  "description": "Тест синий vs красный",
  "audience_percent": 0.6,
  "layer": "layer_1",
  "layer_alloc_percent": 0.75,
  "salt": "salt_1",
  "targeting": "age > 21",
  "variants": [
    {"name":"control","value":"green","weight":0.2,"is_control":true},
    {"name":"blue","value":"blue","weight":0.2,"is_control":false},
    {"name":"red","value":"red","weight":0.2,"is_control":false}
  ]
}
```
**Ожидаемый результат:** HTTP 201, `status=draft`. Сохрани `EXPERIMENT_ID`.

#### Шаг 6. Отправка на ревью

```http
PATCH /api/v1/experiments/EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"in_review"}
```
**Ожидаемый результат:** `status=in_review`.

#### Шаг 7. Одобрение (approver)

```http
POST /api/v1/experiments/EXPERIMENT_ID/review
Authorization: Bearer APPROVER_JWT

{
  "comment": "Good experiment",
  "decision": "approved"
}
```
**Ожидаемый результат:** `status=approved` (порог 1/1 достигнут).

#### Шаг 8. Запуск эксперимента

```http
PATCH /api/v1/experiments/EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"running"}
```
**Ожидаемый результат:** `status=running`.

#### Шаг 9. Runtime Decide — запрос варианта

```http
POST /api/v1/decide
Authorization: Bearer EXPERIMENTER_JWT

{
  "fields": [
    {
      "field": "age",
      "value": 24
    }
  ],
  "flags": ["button_color"],
  "subject_id": "user"
}
```
**Ожидаемый результат:** HTTP 200, `value=blue` (при полном следовании запросам). Запомни `decide_id`.

#### Шаг 10. Отправка события exposure

```http
POST /api/v1/events
Authorization: Bearer EXPERIMENTER_JWT
{
  "decide_id": "DECISION_ID",
  "event_type": "exposure",
  "properties": {
    "element": "checkout_button"
  },
 "timestamp": "2025-01-01T10:00:00Z"
}
```
**Ожидаемый результат:** HTTP 201, `accepted=1`.

#### Шаг 11. Отправка события purchase

```http
POST /api/v1/events
Authorization: Bearer EXPERIMENTER_JWT
{
  "decide_id": "DECISION_ID",
  "event_type": "purchase",
  "properties": {
    "revenue": "99.9",
    "load_time":"1200"
  },
 "timestamp": "2025-01-01T10:00:00Z"
}

```
**Ожидаемый результат:** HTTP 201, `accepted=1`.
#### Шаг 12. Создание ratio метрики

```http
POST /api/v1/experiments/EXPERIMENT_ID/metrics
Authorization: Bearer EXPERIMENTER_JWT
{
  "denominator_event": "exposure",
  "metric_type": "ratio",
  "name": "Метрика покупка/показ",
  "numerator_event": "purchase",
  "requires_attribution": true,
  "value_property": "element,load_time"
}

```
**Ожидаемый результат:** HTTP 201, Запомни `metric_id`.
#### Шаг 13. Получение отчёта

```http
GET /api/v1/reports/EXPERIMENT_ID?from=2025-01-01T00:00:00Z&to=2025-12-31T23:59:59Z
Authorization: Bearer EXPERIMENTER_JWT
```
**Ожидаемый результат:** разбивка по вариантам, метрики exposures / conversions / revenue.

#### Шаг 14. Запуск эксперимента

```http
PATCH /api/v1/experiments/EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"completed"}
```
**Ожидаемый результат:** `status=completed`.


#### Шаг 15. Добавление эксперимента в базу знаний

```http
PATCH /api/v1/experiments/EXPERIMENT_ID/learnings
Authorization: Bearer EXPERIMENTER_JWT

{
  "action": "rollout",
  "hypothesis": "От цвета кнопки могут зависеть продажи",
  "insights": "Красная кнопка привлекает больше внимания, поэтому на нее чаще обращают внимание",
  "metric_id": "METRIC_ID",
  "outcome": "Конверсия в покупку выросла на 15%",
  "result": "winner"
}
```
**Ожидаемый результат:** `status=completed`.


#### Шаг 16.  Архивирование эксперимента(архивированные эксперименты нельзя менять)

```http
PATCH /api/v1/experiments/EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"archived"}
```
**Ожидаемый результат:** `status=archived`.


---

### 2.2 Негативные сценарии

#### Нарушение таргетинга
```http
POST /api/v1/decide
Authorization: Bearer EXPERIMENTER_JWT

{
  "fields": [
    {
      "field": "age",
      "value": 18
    }
  ],
  "flags": ["button_color"],
  "subject_id": "user"
}
```
**Ожидаемый результат:** HTTP 200, `value=green (default)`.

#### Нет обязательного поля
```http
POST /api/v1/events
Authorization: Bearer EXPERIMENTER_JWT
{
  "decide_id": "DECISION_ID",
  "event_type": "exposure",
 "timestamp": "2025-01-01T10:00:00Z"
}
```
**Ожидаемый результат:** HTTP 201 error: Missing required property: element: invalid value.

#### Не было показа
```http
POST /api/v1/events
Authorization: Bearer EXPERIMENTER_JWT
{
  "decide_id": "DECISION_ID",
  "event_type": "purchase",
  "properties": {
    "revenue": "99.9",
    "load_time":"1200"
  },
 "timestamp": "2025-02-01T10:00:00Z"
}

```
**Ожидаемый результат:** HTTP 201, в отчете не засчитается, тк не было атрибуции

```http
GET /api/v1/reports/EXPERIMENT_ID?from=2025-01-01T00:00:00Z&to=2025-12-31T23:59:59Z
Authorization: Bearer EXPERIMENTER_JWT
```

### Тот же ивент"
```http
POST /api/v1/events
Authorization: Bearer EXPERIMENTER_JWT
{
  "decide_id": "DECISION_ID",
  "event_type": "purchase",
  "properties": {
    "revenue": "99.9",
    "load_time":"1200"
  },
 "timestamp": "2025-01-01T10:00:00Z"
}

```
**Ожидаемый результат:** HTTP 201, но не засчитается в отчете.

### Запуск без одобрения
```http
POST /api/v1/experiments
Authorization: Bearer EXPERIMENTER_JWT

{
  "flag_key": "button_color",
  "name": "Button Color Experiment",
  "description": "Тест синий vs красный",
  "audience_percent": 0.6,
  "layer": "layer_1",
  "layer_alloc_percent": 0.75,
  "salt": "salt_1",
  "targeting": "age > 21",
  "variants": [
    {"name":"control","value":"green","weight":0.2,"is_control":true},
    {"name":"blue","value":"blue","weight":0.2,"is_control":false},
    {"name":"red","value":"red","weight":0.2,"is_control":false}
  ]
}
```
```http
PATCH /api/v1/experiments/NEW_EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"running"}
```
**Ожидаемый результат:** HTTP 422, 
### Архивирование не оконченного эксперимента
```http
PATCH /api/v1/experiments/NEW_EXPERIMENT_ID/status
Authorization: Bearer EXPERIMENTER_JWT

{"status":"archived"}
```
**Ожидаемый результат:** HTTP 422, 

---

## 3. Архитектурный пакет диаграмм (B7)

### 3.1 C4 Level 1 — Context (B7-5)

**Что должно быть на диаграмме:**
- Прямоугольник **LOTTY A/B Platform** (система-под-описанием) в центре
- Внешние **люди** (акторы): Аналитик/PM, Аппрувер
- Внешние **системы**: Продуктовое приложение, Prometheus, Grafana, Telegram/Email/Slack
- **Стрелки** с подписью типа взаимодействия (REST API, scrape metrics, webhook alert)
- **Без внутренних деталей** — только граница системы

| Актор / Система | Тип | Взаимодействие |
|---|---|---|
| Аналитик / PM | Человек | Управляет флагами, экспериментами, ревью, просматривает отчёты через REST API |
| Аппрувер | Человек | Одобряет или отклоняет эксперименты через REST API |
| Продуктовое приложение | Внешняя система | Запрашивает варианты (`POST /decide`), отправляет события (`POST /events`) |
| Prometheus | Инфраструктура | Scrape `/metrics` со всех backend-сервисов |
| Grafana | Инфраструктура | Визуализирует дашборды по метрикам платформы |
| Loki + Promtail | Инфраструктура | Агрегирует структурированные логи контейнеров |
| SMTP / Telegram / Slack | Внешние каналы | Получают уведомления о срабатывании guardrail |

```
┌──────────────────────────────────────────────────────────────┐
│                                                              │
│   [Аналитик]──REST──►┐                                       │
│   [Аппрувер]──REST──►│   ┌──────────────────────┐            │
│                       ├─►│  LOTTY A/B Platform  ├──alerts──►[Telegram/Email]
│   [Продукт]──decide/  │  └──────────┬───────────┘            │
│           events─────►┘             │                        │
│                                     └──metrics──►[Prometheus→Grafana]
└──────────────────────────────────────────────────────────────┘
```

---

### 3.2 C4 Level 2 — Container (B7-6)

**Что должно быть на диаграмме:**
- Все **контейнеры** (процессы/сервисы) внутри платформы
- **Технология** каждого контейнера (Go+Echo, PostgreSQL 15, и т.д.)
- **Стрелки** между контейнерами с протоколом (HTTP, SQL, Redis protocol, Kafka topic)
- Внешние акторы по краям (упрощённо, без деталей)
- **Без компонентов внутри контейнеров**

| Контейнер | Технология | Ответственность |
|---|---|---|
| **nginx** | Nginx 1.x | Reverse-proxy, маршрутизация `/api` → backend-сервисы |
| **control_backend** | Go + Echo | Управление флагами, экспериментами, пользователями, апрув, отчёты, guardrail/ramp-воркеры |
| **decide_backend** | Go + Echo | Runtime-решения (`/decide`), кэш Redis, выдача вариантов |
| **events_backend** | Go + Echo | Приём событий, валидация, атрибуция, публикация в Kafka |
| **notif_backend** | Go + Echo | Диспетчер уведомлений (Telegram, Email, Slack) |
| **PostgreSQL** | PostgreSQL 15 | Флаги, эксперименты, варианты, пользователи, метрики, guardrails |
| **ClickHouse** | ClickHouse 23.x | Хранение и агрегация событий для отчётов |
| **Redis** | Redis 7.x | Кэш активных экспериментов и флагов (low-latency decide) |
| **Kafka** | Kafka (KRaft) | Асинхронная доставка событий: events_backend → ClickHouse writer |
| **Prometheus** | Prometheus | Сбор метрик со всех backend-сервисов |
| **Grafana** | Grafana | Дашборды наблюдаемости |

```
┌────────────────────────── LOTTY A/B Platform ──────────────────────────┐
│                                                                          │
│  [Продукт]──HTTP──►[nginx]──►[decide_backend]──Redis GET──►[Redis]       │
│                       │             │                                     │
│  [Аналитик]───────►[nginx]──►[control_backend]──SQL──►[PostgreSQL]       │
│                       │             │                                     │
│                    [nginx]──►[events_backend]──Kafka Pub──►[Kafka]        │
│                       │                                       │           │
│                    [nginx]──►[notif_backend]       [Kafka Sub/ClickHouse Writer]
│                                                               │           │
│                                                          [ClickHouse]     │
│                                                               ▲           │
│                                             report queries────┘           │
└──────────────────────────────────────────────────────────────────────────┘
```

---

### 3.3 C4 Level 3 — Component (B7-7)

**Что должно быть на диаграмме:**
- Компоненты **одного ключевого контейнера** (или связки decide_backend + events_backend + control_backend)
- Критичный путь: `decide → event → report/guardrail`
- Каждый компонент: имя, ответственность, технология
- Стрелки с описанием вызова
- **Без детализации до классов и методов**

| Компонент | Слой | Роль в критичном потоке |
|---|---|---|
| **ExperimentHandler** | Transport | `POST /decide` → десериализует запрос, вызывает ExperimentService |
| **ExperimentService.GetRuntimeDecide** | Application | Проверяет global holdout, получает feature из кэша, применяет DSL таргетинга, хэширует subject |
| **DSL Parser** (`pkg/dsl`) | Domain/Pkg | Компилирует и выполняет `targeting_rules`: логические операторы, сравнения атрибутов |
| **Hasher** (`pkg/hasher`) | Pkg | Детерминированный HMAC-SHA256(subjectID + salt) → бакет 0..999 для разбивки по весам |
| **Redis CacheRepository** | Infra | Хранит активные эксперименты и флаги (warm-up при старте) |
| **EventHandler** | Transport | `POST /events` → валидирует поля, проверяет `requiresExposure`, публикует в Kafka |
| **EventService** | Application | Дедупликация по `idempotency_key`, атрибуция конверсий через `decision_id` |
| **Kafka Publisher** | Infra | Батч-публикация в topic `events.raw` |
| **ClickHouse Writer** | Infra | Буферная запись событий в ClickHouse (BATCH_SIZE + WINDOW_MINUTE) |
| **ReportService** | Application | Агрегирует события из ClickHouse по периоду, эксперименту, вариантам |
| **GuardrailWorker** | Infra | Фоновый тикер: читает метрики из ClickHouse, при превышении threshold → pause/rollback + пишет `GuardrailIncident` |
| **RampWorker** | Infra | Фоновый тикер: постепенно увеличивает `audience_pct` по ramp_plan, step-back при деградации |

```
      [Продуктовое приложение]
             │ POST /decide
             ▼
      ┌─────────────────┐
      │ ExperimentHandler│ (Transport)
      └────────┬────────┘
               │
               ▼
      ┌─────────────────────────┐
      │ ExperimentService       │ (Application)
      │ .GetRuntimeDecide()     │
      │  ├─ global holdout?──►[Hasher]
      │  ├─ get feature ─────►[Redis Cache]──►[PostgreSQL если cache miss]
      │  ├─ targeting ───────►[DSL Parser]
      │  └─ variant bucket──►[Hasher]──► return variant + decision_id
      └─────────────────────────┘

      [Продуктовое приложение]
             │ POST /events
             ▼
      ┌─────────────────┐
      │  EventHandler   │ (Transport)
      └────────┬────────┘
               │
               ▼
      ┌──────────────────────┐
      │    EventService      │ (Application)
      │  ├─ validate fields  │
      │  ├─ dedup by idem.key│──►[PostgreSQL / Redis]
      │  └─ attribution ─────│──► link conversion→exposure via decision_id
      └────────┬─────────────┘
               │ publish
               ▼
      ┌──────────────┐     ┌──────────────────┐
      │Kafka Publisher│────►│ClickHouse Writer │──►[ClickHouse]
      └──────────────┘     └──────────────────┘
                                    ▲
              ┌────────────────────┐│ query
              │  ReportService     ││
              │  (Application)     ││
              └───────────────┬────┘│
                              │     │ query
              ┌───────────────▼─────┴──┐
              │    GuardrailWorker     │──► pause/rollback experiment
              │    (Infra, ticker)     │──► write GuardrailIncident
              └────────────────────────┘
```

---

## 4. Карта репозитория (B7-8)

| Путь | Что находится |
|---|---|
| `cmd/control/`, `cmd/decide/`, `cmd/events/`, `cmd/notif/` | Точки входа (`main.go`) для каждого из 4 backend-сервисов |
| `app/` | DI-сборка (fx.Module): списки репозиториев, сервисов, транспорта |
| `internal/domain/entities/` | Доменные сущности: `Experiment`, `Feature`, `Variant`, `Guardrail`, `Event`, `Metric`, `User`, `RampPlan`, `Report` |
| `internal/domain/repositories/` | Интерфейсы репозиториев (contracts) |
| `internal/application/services/` | Бизнес-логика: `ExperimentService`, `EventService`, `GuardrailService`, `ReportService`, и др. |
| `internal/application/command/`, `query/` | CQRS команды и запросы |
| `internal/infra/postgres/` | Реализации репозиториев на PostgreSQL (sqlc-генерированный код) |
| `internal/infra/clickhouse/` | Клиент и запросы ClickHouse для событий и отчётов |
| `internal/infra/redis/` | Реализация `CacheRepository` (warm-up, get/set feature/experiment) |
| `internal/infra/kafka/` | Kafka producer, consumer, ClickHouse writer |
| `internal/infra/guardrail/` | `GuardrailWorker` — фоновая проверка guardrail-правил |
| `internal/infra/autoramp/` | `RampWorker` — авторампинг `audience_pct` |
| `internal/infra/metrics/` | Prometheus-метрики: регистрация, счётчики, гистограммы |
| `internal/infra/logger/` | Структурированный логгер |
| `internal/transport/api/handlers/` | HTTP-хэндлеры: `experiment`, `feature`, `event`, `report`, `user`, `approval`, `guardrail`, `metric`, `rampplan` |
| `internal/transport/api/middlewares/` | Аутентификация JWT, логирование запросов |
| `pkg/dsl/` | DSL таргетинга: лексер, парсер, исполнитель правил |
| `pkg/hasher/` | Детерминированный хэш для разбивки субъектов по бакетам |
| `sql/migrations/postgres/` | Миграции PostgreSQL (`001_init.sql`) |
| `sql/migrations/clickhouse/` | ClickHouse DDL |
| `sql/queries/` | SQL-запросы для sqlc |
| `tests/` | Интеграционные тесты (testcontainers): `000–015_*_test.go` |
| `monitoring/` | Конфиги Prometheus, Grafana, Loki, Promtail |
| `docs/` | Swagger-документация (`swagger.json` / `swagger.yaml`) |

### Критичный поток по коду

**decide:**
```
cmd/decide → app/decide_app.go
  → internal/transport/api/handlers/experiment
  → internal/application/services/experiment_service.go (GetRuntimeDecide)
  → pkg/hasher, pkg/dsl
  → internal/infra/redis
```

**event:**
```
cmd/events → internal/transport/api/handlers/event
  → internal/application/services/event_service.go
  → internal/infra/kafka
```

**report:**
```
cmd/control → internal/transport/api/handlers/report
  → internal/application/services/report_service.go
  → internal/infra/clickhouse
```

**guardrail:**
```
internal/infra/guardrail/worker
  → internal/application/services/guardrail_service.go
  → internal/infra/clickhouse + postgres
```

---

## 5. Ключевые архитектурные решения (B7-4)

| Решение | Обоснование | Риски / Ограничения |
|---|---|---|
| Монорепо с 4 отдельными бинарями (control, decide, events, notif) | Изолированное масштабирование горячих путей (decide, events) без деплоя всей платформы | Общая кодовая база усложняет CI при большом числе сервисов |
| Redis как кэш активных экспериментов (warm-up на старте) | Decide критически требует low-latency (<10ms); чтение из PG на каждый запрос недопустимо | Инвалидация кэша при изменении эксперимента требует явного сброса |
| ClickHouse для событий и отчётов | Колоночная СУБД оптимальна для агрегатных запросов по миллионам событий | Отчёт с задержкой буферизации Kafka (`WINDOW_MINUTE`) |
| Kafka между events_backend и ClickHouse writer | Развязывает приём событий (low-latency API) и запись в ClickHouse (batch) | Потеря событий при сбое Kafka без репликации |
| DSL для `targeting_rules` | Позволяет аналитику задавать произвольные правила таргетинга без деплоя кода | Сложные DSL-выражения могут снижать производительность decide |
| HMAC-SHA256 хэш для разбивки субъектов | Детерминированность и равномерное распределение по бакетам 0..999 | Смена соли меняет распределение — нельзя менять `salt` у активного эксперимента |
| Global holdout (`GLOBAL_HOLDOUT_PCT`) | Зарезервированный процент пользователей, не участвующих ни в каком эксперименте | Снижает общий охват; настраивается через env |
| Атрибуция через `decision_id` | Конверсия засчитывается только для пользователей, фактически получивших вариант | Требует от продукта явной передачи `decision_id` при отправке событий |
| fx (Uber DI) | Граф зависимостей декларативен, тестируем, без глобального состояния | Крутая кривая обучения для новых разработчиков |
| Идемпотентность событий (`idempotency_key`) | Защита от дублирования при retry на стороне клиента | Ключ = `type:userID:experimentID` — не покрывает повторный клик в пределах одной сессии |

---

## 6. Ключевые ограничения и упрощения (B7-9)

| Ограничение / упрощение                                             | Где проявляется                                     | Комментарий                                                                            |
|---------------------------------------------------------------------|-----------------------------------------------------|----------------------------------------------------------------------------------------|
| Guardrail срабатывает на данных ClickHouse с задержкой буферизации  | `internal/infra/guardrail/worker.go`                | Настраивается в конфиге                                                                
| Статистический тест не реализован (p-value, доверительный интервал) | `internal/application/services/report_service.go`   | Отчёт показывает сырые метрики (counts, rates); статзначимость на усмотрение аналитика |
| Низкая наблюдаемость  , сниженная эффективность Experiment Insights UI                    |  | Метрики проставленны мало где , собирается мало данных                                 |
---

## 7. Отчёт по тестированию (B8)

### 7.1 Тестовые наборы и команды запуска

| Набор тестов | Пакет | Команда |
|---|---|---|
| Интеграционные тесты (testcontainers) | `./tests/...` | `task test:integration` или `go test ./tests/... -v -timeout 300s` |
| Все тесты + покрытие | все пакеты | `task test:cover` → генерирует `unit.out` + `integration.out` + `coverage.html` |

**Пакеты покрытия:**
```
backend/internal/application/...
backend/internal/domain/...
backend/internal/infra/...
backend/internal/transport/...
```

### 7.2 Перечень тестовых файлов

| Файл | Что тестируется | Тип |
|---|---|---|
| `tests/004_user_test.go` | CRUD пользователей, роли, аутентификация | Интеграционный |
| `tests/005_feature_test.go` | CRUD feature flags, типы значений, дефолты | Интеграционный |
| `tests/006_approvegroup_test.go` | Апрув-группы, пороги, роли аппруверов | Интеграционный |
| `tests/007_experiment_test.go` | Жизненный цикл, переходы статусов, варианты, таргетинг | Интеграционный |
| `tests/008_event_test.go` | Валидация событий, обязательные поля, дедупликация | Интеграционный |
| `tests/009_guardrail_test.go` | Создание guardrail, срабатывание, действия, аудит | Интеграционный |
| `tests/010_metric_test.go` | CRUD метрик, типы, каталог | Интеграционный |
| `tests/011_learning_test.go` | LearningService: targeting fields | Интеграционный |
| `tests/012_notification_test.go` | Уведомления guardrail | Интеграционный |
| `tests/013_rampplan_test.go` | Ramp-план, шаги, авторамп, step-back | Интеграционный |
| `tests/014_report_test.go` | Отчёт по периоду и вариантам | Интеграционный |
| `tests/015_fullflow_test.go` | Полный E2E: decide → event → report → guardrail | E2E |
| `internal/domain/...` | Валидация сущностей, бизнес-правила, ошибки | Unit |
| `pkg/dsl/...` | DSL-парсер: позитивные/негативные выражения | Unit |
| `pkg/hasher/...` | Детерминизм хэша, распределение по бакетам | Unit |

### 7.3 Негативные тесты (B8-1)
- `tests` Каждый эндпоинт проверяется на авторизацию, права доступа, конфликты уникальных значений, на несуществующие сущности, на валидацию данных

### 7.4 Интеграционные / контрактные тесты (B8-2)

`tests/015_fullflow_test.go` — end-to-end тест критичного пути:

```
POST /decide → POST /events (exposure) → POST /events (purchase) → GET /reports
```

Проверяет: атрибуцию, корректность `decision_id`, попадание в отчёт.

---

## 8. Эксплуатационная готовность и наблюдаемость (B9)

### 8.1 Health / Readiness (B9-1, B9-2)

| Endpoint | HTTP | Поведение |
|---|---|---|
| `GET /api/v1/health` | 200 | Текст `ok` — liveness. Отвечает пока Go-процесс жив |
| `GET /api/v1/ready` | 200 / 503 | `{status:ready}` когда все зависимости живы. 503 при деградации. Достигает 200 ≤ 180 сек после старта |

Реализация: `internal/infra/health/check.go` — параллельный ping PostgreSQL, Redis, ClickHouse (timeout 2s каждый) + флаг `cache_warmup`.

### 8.2 Метрики Prometheus (B9-3)

Endpoint: `GET /metrics` (Prometheus text format)
Реализация: `internal/infra/metrics/metrics.go`

| Метрика | Тип | Что измеряет |
|---|---|---|
| `http_requests_total{method,path,status}` | Counter | HTTP-запросы по методу, маршруту, коду ответа |
| `http_request_duration_seconds{method,path}` | Histogram | Латентность HTTP-запросов |
| `http_requests_in_flight` | Gauge | Активных HTTP-запросов в данный момент |
| `kafka_published_total{topic}` | Counter | Событий опубликовано в Kafka |
| `kafka_publish_errors_total{topic}` | Counter | Ошибки публикации в Kafka |
| `events_received_total{event_key}` | Counter | ⭐ Событий получено от клиентов |
| `events_accepted_total{event_key}` | Counter | ⭐ Событий принято после валидации |
| `events_duplicated_total{event_key}` | Counter | ⭐ Дублирующих событий отклонено |
| `events_rejected_total{event_key,reason}` | Counter | Событий отклонено с причиной |
| `attribution_attributed_total` | Counter | ⭐ Конверсий атрибутировано к экспозициям |
| `guardrail_triggered_total{experiment_id,action}` | Counter | ⭐ Срабатываний guardrail |
| `experiment_metric_value{experiment_id,variant,metric}` | Gauge | ⭐ Текущее значение метрики эксперимента |
| `clickhouse_insert_duration_seconds` | Histogram | Задержка записи в ClickHouse |
| `ramp_current_traffic{experiment_id}` | Gauge | ⭐ Текущий % трафика в ramp-плане |

> ⭐ — продуктовые метрики, непосредственно связанные с выдачей/событиями/отчётом

### 8.3 Структурированные логи (B9-4)

Реализация: `internal/infra/logger/` — JSON-логгер. Пример:

```json
{
  "time": "2025-01-01T10:00:05Z",
  "level": "INFO",
  "msg": "decide request",
  "request_id": "abc123",
  "subject_id": "user-001",
  "flags": ["button_color"],
  "variant": "blue",
  "experiment_id": "exp-uuid",
  "latency_ms": 4
}
```

Каждый HTTP-запрос логируется middleware с полями: `request_id`, `method`, `path`, `status`, `latency`, `user_id`.

### 8.4 Поведение под нагрузкой и рост данных (B9-6, B9-7)

- **Redis кэш** — decide не обращается к PG на каждый запрос; warm-up при старте загружает все активные флаги единоразово
- **ClickHouse** масштабируется горизонтально; колоночное хранение обеспечивает производительность агрегатов при росте строк
- **Kafka** обеспечивает back-pressure между events_backend и ClickHouse writer; при пиковой нагрузке события буферизуются, а не теряются
- **PostgreSQL индексы:** `experiments(status, flag_key)`, `guardrail_incidents(experiment_id, triggered_at)`.Для List запросов к большим данным добавленны `LIMIT/pagination`
- **ClickHouse партиционирование** по `toYYYYMM(timestamp)` — старые партиции архивируются без блокировки записи
- **Дедупликация** по `idempotency_key` снижает риск раздутия ClickHouse при retry-шторме клиентов

### 8.5 Линтинг и форматирование (B10)

| Инструмент | Версия | Команда | Назначение |
|---|---|---|---|
| `golangci-lint` | v2.1.5 | `task lint` | Статический анализ (конфиг: `.golangci.yaml`) |
| `gofumpt` | v0.8.0 | `task format` | Форматирование Go-кода |
| `gci` | v0.13.6 | `task format` | Сортировка импортов: standard → default → prefix(backend) |

Инструменты устанавливаются локально в `./bin/`: `task install-formatters` / `task install-golangci-lint`.

---

## 9. Матрица соответствия (B7-3)

| ID задания | ID критерия | Проблема/риск | Где реализовано                                                                                                                                                                                                                                                                                      | Как проверяется                                           | Данные                                                           | Статус |
|---|---|---|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------|------------------------------------------------------------------|---|
| 3.1 | B1-1 | Нет предусловий — жюри не может воспроизвести | [Условия запуска, переменные окружения](#1-runbook-запуска-и-проверки-b1)                                                                                                                                                                                                                            | Нужно определить все переменные окружения                 | —                                                                | ✅ |
| 3.1 | B1-2 | Нет команд старта | [Команда запуска](#1-runbook-запуска-и-проверки-b1)                                                                                                                                                                                                                                                  | `docker compose up -d --build`                            | —                                                                | ✅ |
| 3.1 | B1-3 | Скрытые ручные шаги | `docker-compose.yml` init-сервисы                                                                                                                                                                                                                                                                    | Запуск строго по инструкции                               | —                                                                | ✅ |
| 3.1 | B1-4 | Сервисы не стартуют | `docker-compose.yml` healthcheck                                                                                                                                                                                                                                                                     | `GET /ready → {status:ready}`                             | Стек docker compose                                              | ✅ |
| 3.1 | B1-5 | Happy-path не воспроизводится | [Сценарии демо](#2-пакет-тестовых-данных-и-сценарии-демо)                                                                                                                                                                                                                                            | Шаги 1–16 демо-сценария                                   | [Пакет данных](#2-пакет-тестовых-данных-и-сценарии-демо)         | ✅ |
| 3.4 | B2-1 | Default не возвращается при отсутствии эксперимента | `internal/application/services/experiment_service.go GetRuntimeDecide`                                                                                                                                                                                                                               | `POST /decide` без running-эксперимента → `value=default` | Флаг `button_color`, нет running-эксперимента, subject_id `user` | ✅ |
| 3.4 | B2-2 | Пользователь вне таргетинга получает вариант | `pkg/dsl` + `internal/application/service/experiment_service.go GetRuntimeDecide`                                                                                                                                                                                                                    | `POST /decide` с атрибутами вне правила → `default`       | Эксперимент с `country=RU`; subj `country=US`                          | ✅ |
| 3.4 | B2-3 | При применимости возвращается default | `pkg/hasher` + `internal/application/service/experiment_service.go GetRuntimeDecide`                                                                                                                                                                                                                 | `POST /decide` → вариант (повторить 100 раз)              | Эксперимент 60%, 3 варианта, 100 subjectID                             | ✅ |
| 3.4 | B2-4 | Недетерминизм при одинаковой конфигурации | `pkg/hasher` + murmur3                                                                                                                                                                                                                                                                               | Один subjectID → всегда один вариант                      | subject_id `user`, неизменная конфиг                                  | ✅ |
| 3.4 | B2-5 | Веса не соблюдаются | `pkg/hasher` + бакеты 0..9999                                                                                                                                                                                                                                                                        | Статистика по 1000 decide-запросам → ~20/20/20            | 1000 уникальных subjectID                                        | ✅ |
| 3.5 | B3-1 | Переход `draft→in_review` отсутствует | `entities/experiment.go Transitions`                                                                                                                                                                                                                                                                 | `PATCH /experiments/{id}/status {status:in_review}`       | Эксперимент в `draft`                                                  | ✅ |
| 3.5 | B3-2 | `in_review→approved` не работает | `internal/application/service/approval_group_service.go`                                                                                                                                                                                                                                             | `POST /experiments/{id}/review`                           | Порог 1, 1 аппрувер                                              | ✅ |
| 3.5 | B3-3 | Запуск без апрувов | `internal/application/service/experiment_service.go` check approvals                                                                                                                                                                                                                                 | `PATCH status→running` без апрувов → HTTP 422             | Эксперимент `draft`, нет апрувов                                       | ✅ |
| 3.5 | B3-4 | Запрещённые переходы выполняются | `entities/experiment.go IsAllowedTransition`                                                                                                                                                                                                                                                         | `PATCH status→archived` из `running` → HTTP 422           | Эксперимент `running`                                                  | ✅ |
| 3.5 | B3-5 | Неназначенный аппрувер влияет на ревью | `internal/application/service/approval_group_service.go` роль-проверка                                                                                                                                                                                                                               | Аппрувер вне группы → HTTP 403                            | Два пользователя: один в группе, один нет                        | ✅ |
| 3.6 | B4-1 | Неверный тип поля принимается | `internal/application/service/event_service.go` `ValidateEvent -> ValidateProperties`                                                                                                                                                                                                                | `POST /events` с `revenue=abc` → HTTP 422                 | Event `purchase`, `revenue=abc`                                  | ✅ |
| 3.6 | B4-2 | Неполное событие принимается | `internal/application/service/event_service.go` `RequiredProperties`                                                                                                                                                                                                                                 | `POST /events` без поля `element` → HTTP 422              | Event `exposure` без `element`                                   | ✅ |
| 3.6 | B4-3 | Дубликат учитывается | `internal/application/service/event_service.go` `GenerateIdempotencyKey`                                                                                                                                                                                                                             | `POST /events` дважды → счётчик в report не растёт        | Два одинаковых запроса                                           | ✅ |
| 3.6 | B4-4 | Экспозиция не связана с `decision_id` | `internal/domain/entities/events.go` `DecideID`                                                                                                                                                                                                                                                      | `GET /reports` → exposure имеет `decision_id`             | `POST /decide` → `POST /events` с `decide_id`                    | ✅ |
| 3.6 | B4-5 | Конверсия без экспозиции учитывается | `enternal/application/service/event_service.go` атрибуция                                                                                                                                                                                                                                            | `POST purchase` без exposure → не попадает в конверсии    | `POST purchase`, нет exposure для subj                           | ✅ |
| 3.7 | B5-1 | `metric_key` guardrail не задан | `internal/domain/entities/guardrail.go` `MetricID`                                                                                                                                                                                                                                                   | `POST /guardrails` с `metric_id` → 201                    | Метрика в каталоге                                               | ✅ |
| 3.7 | B5-2 | Порог guardrail не задан | `internal/domain/entities/guardrail.go` `Threshold`                                                                                                                                                                                                                                                  | `POST /guardrails` с `threshold=0.5`                      | GuardrailCreate                                                  | ✅ |
| 3.7 | B5-3 | Превышение не обнаруживается | `infra/guardrail/worker.go`                                                                                                                                                                                                                                                                          | Отправить события деградации → воркер паузирует эксп.     | `GUARDRAIL_DURAION=20s`, события ↑ выше threshold                | ✅ |
| 3.7 | B5-4 | Действие не выполняется | `internal/application/service/guardrail_service.go` + `internal/domain/entities/guardrail.go` `Action`                                                                                                                                                                                               | Эксперимент `paused`/`rolled-back` после срабатывания     | Конфиг `action=pause`                                            | ✅ |
| 3.7 | B5-5 | Срабатывание не в аудите | `postgres: guardrail_incidents`                                                                                                                                                                                                                                                                      | `GET /experiments/{id}/guardrail-incidents`               | После срабатывания                                               | ✅ |
| 3.7 | B5-6 | Ограничение участия не применяется | `pkg/hasher/` `IsSubjectGlobalHoldout`                                                                                                                                                                                                                                                               | `GLOBAL_HOLDOUT_PCT=100` → часть subj вне экспериментов   | Несколько subjectID                                              | ✅ |
| 3.8 | B6-1 | Фильтр периода не работает | `internal/application/service/report_service.go` + `ClickHouse queries`                                                                                                                                                                                                                              | `GET /reports?from=T1&to=T2` с разными окнами             | События в разные периоды                                         | ✅ |
| 3.8 | B6-2 | Нет разреза по вариантам | `internal/application/service/report_service.go` `GROUP BY variant`                                                                                                                                                                                                                                  | `GET /reports` → поле `per_variant`                       | Эксперимент с 3 вариантами                                             | ✅ |
| 3.8 | B6-3 | Нет выбранных метрик | `internal/application/service/report_service.go` `selected metrics`                                                                                                                                                                                                                                  | `GET /reports` → метрики из конфига эксп.                 | Эксперимент с метриками `purchase+click`                               | ✅ |
| 3.8 | B6-4 | Нет фиксации исхода | `internal/domain/entities/learning.go` `ExperimentLearning.Outcome`                                                                                                                                                                                                                                  | `POST /experiments/{id}/learnings` `outcome=rollout`      | Эксперимент `completed`                                                | ✅ |
| 3.8 | B6-5 | Решение без обоснования | `ExperimentLearning.Reason`                                                                                                                                                                                                                                                                          | `POST /experiments/{id}/learnings` `reason=...`           | Фиксация с комментарием                                          | ✅ |
| 3.9 | B7-1..9 | Архитектура не описана | [Архитектурный пакет диаграмм (B7)](#3-архитектурный-пакет-диаграмм-b7) [Карта репозитория (B7-8)](#4-карта-репозитория-b7-8) [Ключевые архитектурные решения (B7-4)](#5-ключевые-архитектурные-решения-b7-4)  [Ключевые ограничения и упрощения (B7-9)](#6-ключевые-ограничения-и-упрощения-b7-9) | Читаемость нейминга, C4 диаграммы, карта репозитория      | —                                                                | ✅ |
| 3.10 | B8-1..4 | Нет тестов / непроверяемо | `tests/*.go`, [Отчёт по тестированию (B8)](#7-отчёт-по-тестированию-b8)                                                                                                                                                                                                                              | `task test:cover`                                         | Docker, все сервисы                                              | ✅ |
| 3.11 | B9-1 | Нет readiness | `internal/infra/health/check.go`                                                                                                                                                                                                                                                                     | `GET /ready` → 200                                        | —                                                                | ✅ |
| 3.11 | B9-2 | Нет liveness | transport handler                                                                                                                                                                                                                                                                                    | `GET /health` → 200 `ok`                                  | —                                                                | ✅ |
| 3.11 | B9-3 | Нет метрик | `internal/infra/metrics/metrics.go`                                                                                                                                                                                                                                                                  | Можно посмотреть в `Grafana dashboars`                    | —                                                                | ✅ |
| 3.11 | B9-4 | Неструктурированные логи | `internal/infra/logger/`                                                                                                                                                                                                                                                                             | `docker compose logs` → JSON                              | —                                                                | ✅ |
| 3.11 | B9-6 | Поведение под ростом не описано | 4 подраздел [Поведение под нагрузкой](#8-эксплуатационная-готовность-и-наблюдаемость-b9)                                                                                                                                                                                                             | Redis cache, ClickHouse partitions, Kafka backpressure    | —                                                                | ✅ |
| 3.11 | B9-7 | Нет оптимизации горячих путей | Redis warm-up,  CH partitions, kafka publisher                                                                                                                                                                                                                                                       | `EXPLAIN ANALYZE` на горячих запросах PG                  | —                                                                | ✅ |
| 3.12 | B10-1 | Линтинг не автоматизирован | `pre-commit.hook`/ `task lint` / `.golangci.yaml`                                                                                                                                                                                                                                                    | `task lint` → 0 ошибок                                    | —                                                                | ✅ |
| 3.12 | B10-2 | Форматирование не автоматизировано | `task format` / gofumpt+gci                                                                                                                                                                                                                                                                          | `task format` → no diff                                   | —                                                                | ✅ |
