include .env

.PHONY: up down restart logs ps db-shell migrate-up migrate-down test test-race vet check ngrok mock-webhook

up:
	docker compose up --build -d

down:
	docker compose down

restart:
	docker compose restart backend bot

logs:
	docker compose logs -f backend bot

ps:
	docker compose ps -a

db-shell:
	docker compose exec db sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker compose run --rm migrate -path /migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@db:5432/$(POSTGRES_DB)?sslmode=disable" down

test:
	go test -v ./...

test-race:
	CGO_ENABLED=1 go test -race ./...

vet:
	go vet ./...

ngrok:
	ngrok http 8081 --url https://clump-oink-ambiance.ngrok-free.dev

ifeq ($(OS),Windows_NT)
mock-webhook:
	fnm exec --using=default cmd.exe /d /c mockgateway.cmd listen --forward-to http://localhost:8080/api/webhooks/payments/mock
else
mock-webhook:
	mockgateway listen --forward-to http://localhost:8080/api/webhooks/payments/mock
endif

check: test vet

.PHONY: swagger
swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g main.go -d cmd/backend,internal/backend/handlers/user,internal/backend/handlers/payment_provider,internal/backend/handlers/plan,internal/backend/handlers/plan_payment_provider,internal/backend/handlers/order,internal/backend/handlers/subscription,internal/backend/handlers/notification,internal/service/user,internal/service/payment_provider,internal/service/plan,internal/service/plan_payment_provider,internal/service/order,internal/service/subscription,internal/service/notification,internal/errors --parseInternal -o docs
