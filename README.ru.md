<div align="center">

  <img src="logo.svg" width="160" alt="Mikata VPN">

  <h1>Mikata VPN</h1>

  <p>
    Платформа для управления VPN-подписками на своём сервере<br>на базе Go и Remnawave.
  </p>

  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img src="https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white">
  <img src="https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white">
  <img src="https://img.shields.io/badge/Telegram-26A5E4?style=flat-square&logo=telegram&logoColor=white">
  <img src="https://img.shields.io/badge/License-PolyForm_Noncommercial-8250DF?style=flat-square">

  <br><br>

  <a href="#возможности">Возможности</a> ·
  <a href="#установка">Установка</a> ·
  <a href="#настройка">Настройка</a> ·
  <a href="#документация">Документация</a> ·
  <a href="#лицензия">Лицензия</a>

  <br><br>

  <a href="README.md">🇬🇧 English</a> | <b>🇷🇺 Русский</b>

</div>

## Возможности

Пользователь выбирает тариф в Telegram, оплачивает его удобным способом и получает ссылку на подписку. Бэкенд обрабатывает вебхук платёжной системы и обновляет доступ в Remnawave.

| Компонент | Возможности |
| --- | --- |
| Telegram-бот | Проверка подписки на канал, выбор тарифа, покупка, продление и просмотр подписки. |
| Бот администратора | Управление тарифами и пользователями, настройка цен для каждого способа оплаты, рассылка уведомлений. |
| Remnawave | Управление доступом к VPN и страница подписки на своём домене. |

<details>
<summary>Архитектура</summary>

```mermaid
flowchart TD
    U[Telegram bot] --> API[Go backend]
    A[Admin bot] --> API
    API --> DB[(PostgreSQL)]
    API -->|Create payment| P[Платёжные шлюзы]
    P -->|Webhook via Caddy| API
    API --> R[Remnawave]
    S[Subscription page] --> R
    R --> N[VPN nodes]
```

</details>

## Установка

Понадобятся Docker с поддержкой `include` в Compose v2, два бота от [BotFather](https://t.me/BotFather), публичный Telegram-канал и учётные данные подключённого платёжного шлюза. Направьте домены панели и страницы подписки на сервер. VPN-узлы подключаются отдельно в Remnawave.

```sh
git clone https://github.com/xueaaaa/mikata-vpn.git
cd mikata-vpn
```

### 1. Подготовьте окружение

Создайте оба файла из раздела [Настройка](#настройка). При первом запуске оставьте `SUB_PAGE_API_TOKEN` пустым до второго шага. В [локализации бота](internal/bot/locales/ru.locale.yml) укажите ссылку на свой публичный канал в `channel_link` и добавьте пользовательского бота в администраторы канала.

#### Вебхуки Telegram

Для обоих ботов достаточно домена панели. В [docker-compose.yml](docker-compose.yml) найдите раздел `configs.caddyfile.content` и добавьте два маршрута Telegram в существующий блок панели. Целиком блок будет выглядеть так.

```caddyfile
https://${CADDY_DOMAIN} {
    reverse_proxy /telegram/bot bot:8080
    reverse_proxy /telegram/admin admin-bot:8080
    reverse_proxy /swagger/* backend:8080
    reverse_proxy /api/webhooks/* backend:8080
    reverse_proxy remnawave:3000
}
```

В `.env` укажите адреса вебхуков по образцу ниже, заменив `panel.example.com` доменом панели. При запуске каждый бот сам регистрирует свой URL в Telegram. Caddy передаёт запрос в нужный контейнер, сохраняя путь.

### 2. Запустите Remnawave

```sh
docker compose config --quiet
docker compose up -d --build caddy remnawave-init
docker compose logs remnawave-init
```

Если регистрация открыта, `remnawave-init` создаст администратора панели с данными из `.env`. Войдите в панель по адресу `https://panel.example.com`, создайте API-токен для страницы подписки и запишите его в `SUB_PAGE_API_TOKEN` в корневом `.env`.

### 3. Запустите Mikata VPN

```sh
docker compose up -d --build
docker compose ps -a
docker compose logs -f backend bot admin-bot
```

Бэкенд ждёт завершения `migrate` и `remnawave-init`. Для обоих контейнеров нормальный статус — `Exited (0)`.

### 4. Настройте платёжные шлюзы

Получите список зарегистрированных провайдеров. Поле `code` нужно для адреса вебхука, а `id` — для привязки цены к тарифу.

```sh
docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT id, code FROM payment_providers;"'
```

В кабинете каждого платёжного шлюза укажите адрес уведомлений `https://panel.example.com/api/webhooks/payments/<code>`. Вместо `<code>` подставьте код соответствующего провайдера. Маршрут для платёжных вебхуков уже есть в Caddy.

### 5. Добавьте первый тариф

В боте администратора создайте тариф на 30 дней для трёх устройств без ограничения трафика. Подставьте ID тарифа из ответа бота и ID провайдера из шага 4. Для каждого дополнительного провайдера повторите команду `/new_price`.

```text
/new_plan Standard | 30 | 3 | - | Monthly access
/new_price <plan_id> <provider_id> 199.90 RUB
```

**Новые тарифы и цены по умолчанию отключены.** Откройте `/price <price_id>` и `/plan <plan_id>` в боте администратора и включите оба. Затем отправьте `/start` пользовательскому боту и проверьте, что тариф и способ оплаты доступны.

## Настройка

### `.env`

Создайте файл в корне репозитория по образцу ниже. Замените значения-заглушки и не добавляйте оба файла окружения в Git. Бэкенду нужен доступ на запись в `.env` для сохранения собственного токена Remnawave.

```dotenv
SERVER_ADDRESS=:8080
POSTGRES_USER=mikata
POSTGRES_PASSWORD=CHANGE_ME
POSTGRES_DB=mikata

CADDY_BIND_IP=0.0.0.0
CADDY_HTTPS_PORT=443
CADDY_DOMAIN=panel.example.com
SUB_PAGE_DOMAIN=sub.example.com
SUB_PAGE_API_TOKEN=

REMNAWAVE_URL=http://remnawave:3000
REMNAWAVE_ADMIN_USERNAME=admin
REMNAWAVE_ADMIN_PASSWORD=CHANGE_ME

ADMIN_TELEGRAM_ID=123456789
TELEGRAM_BOT_ADDRESS=:8080
TELEGRAM_API_TOKEN=USER_BOT_TOKEN
TELEGRAM_USERNAME=your_bot
TELEGRAM_WEBHOOK_ADDRESS=https://panel.example.com/telegram/bot

TELEGRAM_ADMIN_BOT_ADDRESS=:8080
TELEGRAM_ADMIN_API_TOKEN=ADMIN_BOT_TOKEN
TELEGRAM_ADMIN_WEBHOOK_ADDRESS=https://panel.example.com/telegram/admin
```

В `ADMIN_TELEGRAM_ID` укажите числовой ID своего аккаунта Telegram. В `TELEGRAM_USERNAME` укажите имя пользовательского бота без `@`.

Добавьте в этот же файл учётные данные платёжных шлюзов. Перед запуском проверьте список `requiredEnv` и имена переменных в [config.go](internal/config/config.go). Бэкенд требует заполнить все переменные из этого списка, даже если провайдер отключён.

### `remnawave/.env`

Возьмите шаблон окружения для [Remnawave](https://github.com/remnawave/backend) v3. Сгенерируйте новые секреты и задайте отдельные учётные данные PostgreSQL. В строке подключения используйте эти данные и имена сервисов из [Compose](remnawave/docker-compose.yml).

```dotenv
APP_PORT=3000
METRICS_PORT=3001
POSTGRES_USER=remnawave
POSTGRES_PASSWORD=CHANGE_ME
POSTGRES_DB=remnawave
DATABASE_URL=postgresql://remnawave:CHANGE_ME@remnawave-db:5432/remnawave
REDIS_SOCKET=/var/run/valkey/valkey.sock
```

## Документация

- **API** · [OpenAPI JSON](docs/swagger.json) · [YAML](docs/swagger.yaml) · Swagger UI по адресу `https://panel.example.com/swagger/index.html`
- **Бот администратора** · Отправьте `/help`, чтобы открыть меню управления.

<details>
<summary>Команды администратора</summary>

| Раздел | Команды |
| --- | --- |
| Тарифы | `/plans`, `/plan`, `/new_plan`, `/edit_plan` |
| Провайдеры | `/provider`, `/new_provider`, `/edit_provider` |
| Цены | `/price`, `/new_price`, `/edit_price` |
| Пользователи | `/user`, `/username` |
| Уведомления | `/notify`, `/unsent`, `/notification` |

</details>

<details>
<summary>Разработка</summary>

Понадобятся Go 1.27.3, Docker и GNU Make. Все команды собраны в [Makefile](Makefile).

| Команда | Действие |
| --- | --- |
| `make up` | Собрать и запустить сервисы |
| `make logs` | Смотреть логи бэкенда и ботов |
| `make test` | Запустить тесты с временной БД PostgreSQL |
| `make test-race` | Запустить тесты с детектором гонок |
| `make swagger` | Обновить документацию API |
| `make down` | Остановить и удалить контейнеры |

</details>

## Лицензия

Исходный код Mikata VPN доступен на условиях [PolyForm Noncommercial 1.0.0](LICENSE). Для коммерческого использования, включая запуск платного VPN-сервиса, нужно отдельное разрешение правообладателя.
