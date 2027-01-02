DB_DSN ?= postgres://cicada:cicada@localhost:5432/cicada?sslmode=disable
NETWORK ?= cicada-network

.PHONY: test sqlc migrate-up migrate-down network postgres redis compose-up compose-down

test:
	go test -race -count=1 ./...

sqlc:
	sqlc generate

migrate-up:
	migrate -path db/migration -database "$(DB_DSN)" up

migrate-down:
	migrate -path db/migration -database "$(DB_DSN)" down 1

network:
	docker network inspect $(NETWORK) >/dev/null 2>&1 || docker network create $(NETWORK)

postgres: network
	docker run -d --name cicada-postgres --network $(NETWORK) \
		-e POSTGRES_DB=cicada -e POSTGRES_USER=cicada -e POSTGRES_PASSWORD=cicada \
		-p 5432:5432 -v cicada_pgdata:/var/lib/postgresql/data postgres:17-alpine

redis: network
	docker run -d --name cicada-redis --network $(NETWORK) \
		-p 6379:6379 redis:7-alpine

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down -v

compose-up-fast:
	docker compose up -d

build-cicada:
	CGO_ENABLED=0 go build -trimpath -o bin/cicada ./cmd/cicada

test-fast:
	go test ./internal/api ./internal/auth ./internal/crawler ./internal/db	