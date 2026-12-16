include .env

.PHONY: up down restart logs ps db-shell migrate-up migrate-down test vet check ngrok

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

vet:
	go vet ./...

ngrok:
	ngrok http 8081 --url https://clump-oink-ambiance.ngrok-free.dev

check: test vet