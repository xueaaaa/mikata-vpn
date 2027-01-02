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

  <a href="#features">Features</a> ·
  <a href="#installation">Installation</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#license">License</a>

  <b>🇬🇧 English</b> | <a href="README.ru.md">🇷🇺 Русский</a>

</div>

> [!IMPORTANT]
> This repository demonstrates development capabilities and is not intended to violate the laws of any country. The use of a VPN is strictly regulated by the jurisdiction of your state. Please use this source code solely in compliance with the law.
>
> The author assumes no responsibility for any derivative projects based on this source code.

## Features

Mikata VPN lets you sell and manage VPN subscriptions through Telegram. Customers choose a plan and pay in the bot. Once the payment gateway confirms the transaction, Mikata updates access in Remnawave.

- **Customers** can buy or renew a subscription, check its status and get a connection link.
- **Admins** can create plans, set a price for each payment method, manage users and send announcements.

## Installation

You’ll need Docker Compose with `include` support, two bots from [BotFather](https://t.me/BotFather), a public Telegram channel and a payment gateway account. Point two domains to your server, one for the panel and one for the subscription page.

```sh
git clone https://github.com/xueaaaa/mikata-vpn.git
cd mikata-vpn
cp -n .env.example .env
cp -n remnawave/.env.example remnawave/.env
```

## Configuration

### 1. Fill in the two environment files

- [`.env`](.env.example) — Set the database and panel credentials, the base domain and subdomains, bot tokens and payment credentials. Use your numeric Telegram ID for `ADMIN_TELEGRAM_ID` and the customer bot’s username without `@` for `TELEGRAM_USERNAME`. Leave `SUB_PAGE_API_TOKEN` empty for now.
- [`remnawave/.env`](remnawave/.env.example) — Generate a new `APP_SECRET`. Set a separate database password and use it in both `POSTGRES_PASSWORD` and `DATABASE_URL`.

Set `BASE_DOMAIN` to the domain without a protocol. The example below serves the panel at `panel.example.com` and the subscription page at `sub.example.com`. Leave `PANEL_SUBDOMAIN` empty to serve the panel at the base domain. Use the full panel domain in both webhook URLs. Both bots register their webhooks automatically.

```dotenv
BASE_DOMAIN=example.com
PANEL_SUBDOMAIN=panel
SUB_PAGE_SUBDOMAIN=sub
TELEGRAM_WEBHOOK_ADDRESS=https://panel.example.com/api/webhooks/bot
TELEGRAM_ADMIN_WEBHOOK_ADDRESS=https://panel.example.com/api/webhooks/admin-bot
```

Set `channel_link` in [the bot’s language file](internal/bot/locales/ru.locale.yml) to your channel URL. Add the customer bot as a channel administrator so it can check membership.

### 2. Start the panel

```sh
docker compose up -d --build caddy remnawave-init
```

Sign in to Remnawave on your panel domain using the admin credentials from `.env`. Create an API token for the subscription page and paste it into `SUB_PAGE_API_TOKEN` in the root `.env`. Connect your VPN nodes in Remnawave.

### 3. Start all services

```sh
docker compose up -d --build
docker compose ps -a
```

Send `/start` to both bots. The admin bot should show the management menu.

### 4. Set up payments

List the payment providers registered by the backend.

```sh
docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT id, code FROM payment_providers;"'
```

In each provider’s dashboard, set the payment notification URL to `https://panel.example.com/api/webhooks/payments/<code>`. Use your panel domain and the value from the `code` column. Save the provider’s `id` for the next step.

### 5. Create your first plan

Send these commands to the admin bot. Use the plan ID from the first reply and the provider ID from step 4.

```text
/new_plan Standard | 30 | 3 | - | Monthly access
/new_price <plan_id> <provider_id> 199.90 RUB
```

This creates a 30-day plan for three devices with unlimited traffic. Open `/price <price_id>` and `/plan <plan_id>` and enable both. Repeat `/new_price` for each additional payment method and enable the new price.

### 6. Disable message reception

If you want to disable message processing by the bot, change the `TELEGRAM_ACCEPT_MESSAGES` environment variable to `false`, then restart the bot container:

```sh
docker compose restart bot
```

To enable processing again, change the specified variable to `true`.

Similarly, it is possible to disable the placement and renewal of orders by modifying environment variables `TELEGRAM_ACCEPT_NEW_ORDERS` and `TELEGRAM_ACCEPT_RENEWALS`.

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

