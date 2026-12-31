# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /src

RUN apk add --no-cache ca-certificates curl tar
ARG MIGRATE_VERSION=v4.18.2
RUN curl -fsSL "https://github.com/golang-migrate/migrate/releases/download/${MIGRATE_VERSION}/migrate.linux-amd64.tar.gz" \
  | tar -xz -C /usr/local/bin migrate

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/cicada ./cmd/cicada

FROM alpine:3.21 AS runtime
RUN addgroup -S cicada && adduser -S -G cicada cicada
RUN apk add --no-cache ca-certificates netcat-openbsd tzdata

WORKDIR /app
COPY --from=builder /out/cicada /app/cicada
COPY --from=builder /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=builder /src/db/migration /app/db/migration
COPY --from=builder /src/start.sh /app/start.sh
COPY --from=builder /src/wait-for.sh /app/wait-for.sh
RUN chmod +x /app/start.sh /app/wait-for.sh

USER cicada
EXPOSE 8080 9090
ENTRYPOINT ["/app/start.sh"]