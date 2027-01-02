# Cicada

[![CI](https://github.com/codercollo/cicada/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/codercollo/cicada/actions/workflows/ci.yaml)
[![Go](https://img.shields.io/badge/go-1.27.0-00ADD8?logo=go&logoColor=white)](https://go.dev/)

![Cicada emblem](docs/cicada-wasp.svg)

Cicada is a distributed web spider and crawler for monitoring product and category pages across online shops. It crawls politely, records price and stock changes, evaluates alerts, and exposes results through an HTTP API and dashboard.

## Features

- Shop adapters for product and category pages
- Priority-based crawling with per-shop politeness controls
- Append-only price history and crawl-attempt auditing
- Price-threshold and back-in-stock alerts
- PostgreSQL-backed authentication, watches, alerts, and alert events
- Redis-backed email delivery
- Prometheus metrics and Docker/Kubernetes deployment support

## Architecture

Cicada is a distributed Go application with configurable API, crawler, and worker roles. PostgreSQL stores users, shops, pages, observations, watches, alerts, and crawl state. Redis handles background tasks and email delivery. The Vue dashboard is served by the application.

## Local development

Requirements: Docker, Docker Compose, Go, and Node.js.

```bash
docker compose up --build
```

The API is available at `http://localhost:8080`. PostgreSQL and Redis are exposed on ports `5432` and `6379`.

Useful commands:

```bash
make test
make migrate-up
make compose-down
```

Copy `app.env.example` to `app.env` when running the application outside Compose. Never commit credentials or production secrets.

## API

The REST API is available under `/v1` and `/api/v1`. It supports registration, login, email verification, shop browsing and administration, watches, page history, alerts, alert events, and crawl-health reporting.

Monetary values use integer minor units with a three-letter ISO 4217 currency code. User-owned resources are scoped to the authenticated user; shop administration requires the `admin` role.

## Project layout

```text
cmd/cicada       Application entrypoint
internal/api     HTTP API and PostgreSQL service
internal/crawler Crawling and scheduling
internal/adapter Shop-specific parsers
internal/db      PostgreSQL store and transactions
db/migration     Database migrations
db/query         SQL query definitions
web              Vue dashboard
deploy           Kubernetes deployment manifests
```
