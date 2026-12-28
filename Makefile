ifeq ($(filter test test-race,$(MAKECMDGOALS)),)
include .env
endif

.PHONY: up down restart logs ps db-shell migrate-up migrate-down test test-race vet check ngrok-bot ngrok-admin-bot mock-webhook

up:
	docker compose up --build -d

down:
	docker compose down

restart:
	docker compose restart backend bot

logs:
	docker compose logs -f backend bot admin-bot

ps:
	docker compose ps -a

db-shell:
	docker compose exec db sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker compose run --rm migrate -path /migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@db:5432/$(POSTGRES_DB)?sslmode=disable" down

ifeq ($(OS),Windows_NT)
ifneq ($(filter test test-race check,$(MAKECMDGOALS)),)
GIT_SH := $(shell git --exec-path)/../../../bin/sh.exe
test test-race: SHELL := $(GIT_SH)
endif
endif

test-race: export CGO_ENABLED := 1
test-race: TEST_FLAGS := -race

test test-race:
	@set -eu; \
	db=$$(docker run -d --rm -p 127.0.0.1::5432 \
		-e POSTGRES_PASSWORD=test -e POSTGRES_DB=test postgres:18); \
	trap 'docker rm -f "$$db" >/dev/null' EXIT; \
	trap 'exit 1' INT TERM; \
	for attempt in $$(seq 1 60); do \
		if docker exec "$$db" pg_isready -q -h 127.0.0.1 -U postgres -d vpn_test; then break; fi; \
		if [ "$$attempt" = 60 ]; then docker logs "$$db"; exit 1; fi; \
		sleep 1; \
	done; \
	addr=$$(docker port "$$db" 5432/tcp); \
	TEST_DATABASE_URL="postgres://postgres:test@$$addr/vpn_test?sslmode=disable" go test $(TEST_FLAGS) -count=1 -v ./...

vet:
	go vet ./...

ngrok-bot:
	ngrok http 8081 --url https://clump-oink-ambiance.ngrok-free.dev --pooling-enabled

ngrok-admin-bot:
	ngrok http 8082 --url https://clump-oink-ambiance.ngrok-free.dev --pooling-enabled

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
