<div align="center">

  <img src="logo.svg" width="160" alt="Mikata VPN">

  <h1>Mikata VPN</h1>

  <p>
    Self-hosted VPN subscription management platform
    powered by Go and Remnawave.
  </p>

  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img src="https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white">
  <img src="https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white">
  <img src="https://img.shields.io/badge/Telegram-26A5E4?style=flat-square&logo=telegram&logoColor=white">
  <img src="https://img.shields.io/badge/License-PolyForm_Noncommercial-8250DF?style=flat-square">

  <br><br>

  > [!IMPORTANT]
  > This repository demonstrates development capabilities and is not intended to violate the laws of any country. The use of a VPN is strictly regulated by the jurisdiction of your state. Please use this source code solely in compliance with the law.
  >
  > The author assumes no responsibility for any derivative projects based on this source code.

  <br><br>

  <a href="#features">Features</a> ·
  <a href="#installation">Installation</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#license">License</a>

  <br><br>

  <b>🇬🇧 English</b> | <a href="README.ru.md">🇷🇺 Русский</a>

  <br><br>

</div>

## Features

Subscribers choose a plan in Telegram, pay through available payment gateways and receive a subscription link. The backend processes the payment webhook and updates access in Remnawave.

| Component | What you can do |
| --- | --- |
| Telegram bot | Browse plans, buy or renew a subscription and view its status. |
| Admin bot | Set prices per payment provider, manage plans and users, send announcements. |
| Remnawave | Manage VPN access and serve a subscription page on your own domain. |

<details>
<summary>Architecture</summary>

```mermaid
flowchart TD
    U[Telegram bot] --> API[Go backend]
    A[Admin bot] --> API
    API --> DB[(PostgreSQL)]
    API -->|Create payment| P[Payment gateway]
    P -->|Webhook via Caddy| API
    API --> R[Remnawave]
    S[Subscription page] --> R
    R --> N[VPN nodes]
```

</details>

## Installation

You need Docker with Compose v2 supporting `include`, two bots from [BotFather](https://t.me/BotFather), a public Telegram channel and Platega credentials. Point the panel and subscription domains to your server. Configure VPN nodes separately in Remnawave.

```sh
git clone https://github.com/xueaaaa/mikata-vpn.git
cd mikata-vpn
```

### 1. Prepare the environment

Create both files described in [Configuration](#configuration). On a fresh install, leave `SUB_PAGE_API_TOKEN` empty until step 2. Set `channel_link` in [the bot locale](internal/bot/locales/ru.locale.yml) to your public channel URL and add the user bot as a channel administrator.

### 2. Initialize Remnawave

```sh
docker compose config --quiet
docker compose up -d --build caddy remnawave-init
docker compose logs remnawave-init
```

When registration is open, `remnawave-init` creates the panel administrator using the credentials in `.env`. Sign in at `https://panel.example.com`, create an API token for the subscription page and save it as `SUB_PAGE_API_TOKEN` in the root `.env`.

### 3. Start Mikata VPN

```sh
docker compose up -d --build
docker compose ps -a
docker compose logs -f backend bot admin-bot
```

The backend waits for `migrate` and `remnawave-init` to finish. Both should show `Exited (0)`. Set the Platega callback URL to `https://panel.example.com/api/webhooks/payments/platega`. Replace all example domains with your own.

### 4. Publish your first plan

Send these commands to the admin bot. The example creates a 30-day plan for three devices with unlimited traffic. Replace the two IDs with the plan and provider UUIDs.

```text
/new_plan Standard | 30 | 3 | - | Monthly access
/plans
/new_price <plan_id> <provider_id> 199.90 RUB
```

Find the Platega ID in PostgreSQL with the command below. **New plans and prices are disabled by default.** Open `/price <price_id>` and `/plan <plan_id>` in the admin bot and enable both. Then send `/start` to the user bot and check that the plan and payment method appear.

```sh
docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT id, code FROM payment_providers;"'
```

## Configuration

### `.env`

Use this example in the repository root. Replace the placeholders and keep both environment files out of version control. The backend needs write access to `.env` to save its own Remnawave token.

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
TELEGRAM_WEBHOOK_ADDRESS=https://bot.example.com/user

TELEGRAM_ADMIN_BOT_ADDRESS=:8080
TELEGRAM_ADMIN_API_TOKEN=ADMIN_BOT_TOKEN
TELEGRAM_ADMIN_WEBHOOK_ADDRESS=https://bot.example.com/admin

PLATEGA_MERCHANT_ID=YOUR_MERCHANT_ID
PLATEGA_SECRET=YOUR_SECRET
```

`ADMIN_TELEGRAM_ID` is the numeric ID of your personal Telegram account. Set `TELEGRAM_USERNAME` to the user bot's username without `@`. Platega uses it to return customers to the bot.

### `remnawave/.env`

Start with the environment template for [Remnawave](https://github.com/remnawave/backend) v3. Generate fresh secrets and use separate PostgreSQL credentials. Match the database URL to those credentials and the service names in [Compose](remnawave/docker-compose.yml).

```dotenv
APP_PORT=3000
METRICS_PORT=3001
POSTGRES_USER=remnawave
POSTGRES_PASSWORD=CHANGE_ME
POSTGRES_DB=remnawave
DATABASE_URL=postgresql://remnawave:CHANGE_ME@remnawave-db:5432/remnawave
REDIS_SOCKET=/var/run/valkey/valkey.sock
```

## Documentation

- **API** · [OpenAPI JSON](docs/swagger.json) · [YAML](docs/swagger.yaml) · Swagger UI at `https://panel.example.com/swagger/index.html`
- **Admin bot** · Send `/help` to see the available actions.

<details>
<summary>Admin commands</summary>

| Section | Commands |
| --- | --- |
| Plans | `/plans`, `/plan`, `/new_plan`, `/edit_plan` |
| Providers | `/provider`, `/new_provider`, `/edit_provider` |
| Prices | `/price`, `/new_price`, `/edit_price` |
| Users | `/user`, `/username` |
| Notifications | `/notify`, `/unsent`, `/notification` |

</details>

<details>
<summary>Development</summary>

Use Go 1.27.3, Docker and GNU Make. See the [Makefile](Makefile) for all targets.

| Command | Action |
| --- | --- |
| `make up` | Build and start the stack |
| `make logs` | Follow backend and bot logs |
| `make test` | Run Go tests with temporary PostgreSQL |
| `make test-race` | Run tests with the race detector |
| `make swagger` | Regenerate API documentation |
| `make down` | Stop and remove the containers |

</details>

## License

Mikata VPN is source available under the [PolyForm Noncommercial License 1.0.0](LICENSE). Commercial use, including running a paid VPN service, requires separate permission from the rights holder.

## Features

