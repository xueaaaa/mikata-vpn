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

> [!IMPORTANT]
> Данный репозиторий демонстрирует возможности разработки и не предназначен для нарушения законодательства какой-либо страны. Использование VPN строго регулируется законодательством вашего государства. Пожалуйста, используйте этот исходный код исключительно в соответствии с законом.
>
> Автор не несет ответственности за любые производные проекты, созданные на основе данного исходного кода.

## Возможности

Mikata VPN помогает продавать VPN-подписки через Telegram. Пользователь выбирает тариф и оплачивает его в боте. После подтверждения платежа Mikata обновляет доступ в Remnawave.

- **В пользовательском боте** можно купить или продлить подписку, проверить срок действия и получить ссылку для подключения.
- **В боте администратора** можно создавать тарифы, назначать цены для разных способов оплаты, управлять пользователями и отправлять рассылки.

## Установка

Понадобятся Docker Compose с поддержкой `include`, два бота от [BotFather](https://t.me/BotFather), публичный Telegram-канал и аккаунт в платёжной системе. Направьте на сервер два домена — для панели и для страницы подписки.

```sh
git clone https://github.com/xueaaaa/mikata-vpn.git
cd mikata-vpn
cp -n .env.example .env
cp -n remnawave/.env.example remnawave/.env
```

## Настройка

### 1. Заполните два файла окружения

- [`.env`](.env.example) — задайте пароли для базы и панели, укажите основной домен и поддомены, токены ботов и данные платёжной системы. В `ADMIN_TELEGRAM_ID` впишите свой числовой ID в Telegram, в `TELEGRAM_USERNAME` — имя пользовательского бота без `@`. Поле `SUB_PAGE_API_TOKEN` пока оставьте пустым.
- [`remnawave/.env`](remnawave/.env.example) — сгенерируйте новый `APP_SECRET`. Задайте отдельный пароль для базы Remnawave и укажите его в `POSTGRES_PASSWORD` и `DATABASE_URL`.

В `BASE_DOMAIN` укажите домен без протокола. В примере ниже панель доступна на `panel.example.com`, а страница подписки — на `sub.example.com`. Чтобы открыть панель на основном домене, оставьте `PANEL_SUBDOMAIN` пустым. В обоих адресах вебхуков укажите полный домен панели. Боты сами зарегистрируют вебхуки при запуске.

```dotenv
BASE_DOMAIN=example.com
PANEL_SUBDOMAIN=panel
SUB_PAGE_SUBDOMAIN=sub
TELEGRAM_WEBHOOK_ADDRESS=https://panel.example.com/api/webhooks/bot
TELEGRAM_ADMIN_WEBHOOK_ADDRESS=https://panel.example.com/api/webhooks/admin-bot
```

Укажите ссылку на свой канал в поле `channel_link` в [файле локализации](internal/bot/locales/ru.locale.yml). Добавьте пользовательского бота в администраторы канала, чтобы он мог проверять подписку.

### 2. Запустите панель

```sh
docker compose up -d --build caddy remnawave-init
```

Откройте домен панели и войдите в Remnawave с логином и паролем администратора из `.env`. Создайте API-токен для страницы подписки и вставьте его в `SUB_PAGE_API_TOKEN` в корневом `.env`. Подключите VPN-узлы в Remnawave.

### 3. Запустите все сервисы

```sh
docker compose up -d --build
docker compose ps -a
```

Отправьте `/start` обоим ботам. В боте администратора должно открыться меню управления.

### 4. Подключите оплату

Посмотрите, какие платёжные провайдеры зарегистрированы в системе.

```sh
docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT id, code FROM payment_providers;"'
```

В кабинете платёжной системы укажите адрес для уведомлений об оплате — `https://panel.example.com/api/webhooks/payments/<code>`. Подставьте домен панели и значение из столбца `code`. Значение `id` понадобится для настройки цены.

### 5. Создайте первый тариф

Отправьте команды боту администратора. Во второй команде подставьте ID тарифа из ответа бота и ID провайдера из шага 4.

```text
/new_plan Standard | 30 | 3 | - | Monthly access
/new_price <plan_id> <provider_id> 199.90 RUB
```

Получится тариф на 30 дней для трёх устройств без ограничения трафика. Откройте `/price <price_id>` и `/plan <plan_id>`, затем включите цену и тариф. Для каждого дополнительного способа оплаты создайте и включите отдельную цену через `/new_price`.

### 6. Отключите прием сообщений

Если вы хотите отключить обработку ботом сообщений, измените значение переменной окружения `TELEGRAM_ACCEPT_MESSAGES` на `false`, затем перезапустите контейнер бота:

```sh
docker compose restart bot
```

Чтобы бот вновь обрабатывал сообщения, измените значние указанной переменной на `true`.

Похожим образом доступно отключение оформления и продления заказов через изменение переменных окружения `TELEGRAM_ACCEPT_NEW_ORDERS` and `TELEGRAM_ACCEPT_RENEWALS`.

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
