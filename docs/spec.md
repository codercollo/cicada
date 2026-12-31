# Cicada: technical specification

Cicada watches product and category pages across several shops, records each price and stock change, and alerts users. Design detail is in `system-design.md`, the schema in `db.dbml`, the file list in `project-structure.txt`.

## 1. Scope

**In scope:** shop adapters, a polite priority-based recrawler, append-only price history, email alerts, gRPC + REST API, Vue dashboard, 3 shops by M2, a crawler cluster in M4.

**Out of scope:** headless-browser fetching, proxy rotation or anti-bot evasion, matching one product across shops, payments, SMS or push.

## 2. Functional requirements

| ID | Requirement |
|---|---|
| F1 | Register, verify email, log in, renew access token, revoke session. Roles: `user`, `admin`. |
| F2 | A user watches a product or category URL. The host must belong to an enabled shop. |
| F3 | An adapter extracts name, price, currency and stock. |
| F4 | An observation is stored only when the hash of those four fields changes. Every fetch is logged in `crawl_attempts`. |
| F5 | Alert kinds: `price_below`, `back_in_stock`. An alert fires when the condition becomes true and re-arms when it becomes false. A new alert whose condition is already true fires once. |
| F6 | Category pages yield new product URLs, which inherit the category's watchers. No alerts are created automatically. |
| F7 | Users see current values, history and their alert events. |
| F8 | Admins add, pause and configure shops and see crawl health. |

## 3. Non-functional requirements

| ID | Requirement | Check |
|---|---|---|
| N1 | Never more than one request in flight per shop, and starts at least `min_delay_ms` apart, including robots.txt and retries | Test with two crawlers against one fake shop |
| N2 | A committed price change never loses its alert | Kill the process between commit and enqueue |
| N3 | One event per alert per observation. Email is at-least-once, so a rare duplicate is possible | Replay the task |
| N4 | A shop moves to a new owner within 30 s of node death | Cluster test |
| N5 | A stale owner cannot write results | Fencing test |
| N6 | API p95 under 300 ms for reads at 10,000 pages | Load test |
| N7 | Money is integer minor units plus ISO 4217 code, never floats | Schema and lint review |

## 4. Capacity and freshness

At a 2 s interval one shop allows 1,800 requests an hour. With 2,000 pages in a shop, one full pass takes at least 67 minutes. Nodes do not change this.

| Tier | Pages | Target interval | Selection weight |
|---|---|---|---|
| 1 hot | Has an active alert, or 3+ changes in 7 days | 30 min | 6 |
| 2 normal | Watched | 2 h | 3 |
| 3 cold | Unwatched, unchanged for 30 days, and category pages | 12 h | 1 |

These are starting values, held in config. The targets are goals: when demand exceeds the budget, all tiers slip, hot pages least. Keep hot demand under the budget (at 30 min, at most 900 hot pages per shop with nothing else running). The API reports each page's `last_checked_at`, so the UI never implies data is fresher than it is.

## 5. Stack

- Go, one binary, roles chosen by config: `api`, `crawler`, `worker`
- PostgreSQL, pgx, sqlc, golang-migrate
- gRPC + gRPC-Gateway (REST), Gin for health and metrics, Swagger
- bcrypt, PASETO access tokens, refresh sessions
- Redis + Asynq for emails, outbox relay and maintenance
- Viper, zerolog, Testify, gomock
- Vue 3 + Vite dashboard
- Docker, GitHub Actions, Helm, AWS EKS
- M4: hashicorp/serf, hashicorp/raft, Casbin, mutual TLS
- Prometheus metrics and OpenTelemetry tracing (in place of the book's OpenCensus, which is deprecated)

**One change from your brief:** recrawl timers live in Postgres (`pages.next_check_at`), not as Asynq delayed tasks. One owner per shop picks the next due page, which keeps priority and politeness in one place and survives a Redis flush.

### 5.1 Docker

Docker is used for local development, CI and deployment.

| Container | Image | Purpose |
|---|---|---|
| Cicada app | Own multi-stage `Dockerfile` | Go binary (gRPC, REST, Swagger UI, crawler, Asynq workers), `migrate`, migrations, `start.sh`, `wait-for.sh` |
| PostgreSQL | Official `postgres` Alpine image | Database for development, CI and Compose |
| Redis | Official `redis` Alpine image | Asynq broker |

**Image build.** A Go stage compiles a static binary and fetches `migrate`. An Alpine stage copies in only what runs, as a non-root user. From M2 a Node stage also builds the Vue dashboard, which the app serves. Target size is under 50 MB; measure it rather than assume it. Image tags are pinned, and `.dockerignore` keeps `app.env`, `.git` and `node_modules` out.

**Startup.** `wait-for.sh` waits until Postgres and Redis accept connections. `start.sh` runs the migrations, then `exec`s the app so it receives `SIGTERM` and shuts down gracefully.

**Local development.** `make network`, `make postgres` and `make redis` run standalone containers on `cicada-network`, reaching each other by container name. `docker compose up` runs all three services, with a named volume for Postgres data.

**CI (M2).** GitHub Actions starts a Postgres service container, applies the migrations, runs the tests and builds the image.

**Production (M4).** The deploy workflow pushes the image to Amazon ECR and EKS pulls it. Postgres and Redis become Amazon RDS and ElastiCache. Secrets come from AWS Secrets Manager, never from the image.

## 6. API (REST via gateway)

| Method and path | Purpose | Auth |
|---|---|---|
| POST `/v1/users` | Register | none |
| POST `/v1/users/verify` | Verify email | none |
| POST `/v1/sessions` | Log in | none |
| POST `/v1/tokens/renew` | New access token | refresh token |
| DELETE `/v1/sessions/{id}` | Revoke | user |
| GET `/v1/shops` | List shops | user |
| POST, PATCH `/v1/shops[/{id}]` | Manage shop | admin |
| POST `/v1/watches` `{url}` | Watch a page | user |
| GET `/v1/watches`, DELETE `/v1/watches/{id}` | List, remove | user |
| GET `/v1/pages/{id}` | Current values | watcher |
| GET `/v1/pages/{id}/history` | Paginated observations | watcher |
| POST `/v1/alerts`, PATCH, DELETE `/v1/alerts/{id}` | Manage alerts | user |
| GET `/v1/alert-events` | What fired | user |
| GET `/v1/admin/crawl-health` | Lag and failures per shop | admin |

Errors use gRPC status codes. Lists use cursor pagination. Every query for user data filters by the token's user ID.

## 7. Safety and crawl rules

- Before adding a shop, read its terms and prefer an official API or feed.
- Obey robots.txt (cached 24 h). A larger `Crawl-delay` overrides the configured delay. If robots.txt returns 5xx, pause the shop.
- Send an identifying User-Agent with a contact address.
- Because users submit URLs: HTTPS only, host on the shop list, private and link-local IPs rejected after DNS resolution and on every redirect.
- Timeouts: 3 s connect, 10 s total. Body limit 2 MB.
- On 429 or 503, honour `Retry-After` and back off the whole shop.
- Spider traps: URL length 2,048, category depth 3, 500 new URLs per category per day.

## 8. Milestones

Each file in `project-structure.txt` belongs to exactly one milestone. Later milestones also edit earlier files.

### M1: One binary, one shop

Watch one shop from the command line: seed URLs, crawl politely, store history.

**New files: 37 (running total 37)**

- `(root)`: README.md, go.mod, go.sum, Makefile, .gitignore, app.env.example, sqlc.yaml, docker-compose.yaml, Dockerfile, .dockerignore, start.sh, wait-for.sh
- `docs`: cicada-wasp.svg
- `cmd/cicada`: main.go
- `internal/config`: config.go
- `db/migration`: 000001_core.up.sql, 000001_core.down.sql
- `db/query`: shop.sql, page.sql, observation.sql
- `internal/db`: store.go, tx_record_observation.go, tx_record_observation_test.go
- `internal/adapter`: adapter.go, registry.go
- `internal/adapter/shopa`: shopa.go, shopa_test.go
- `internal/adapter/shopa/testdata`: product.html
- `internal/frontier`: selector.go, selector_test.go, politeness.go, politeness_test.go
- `internal/fetch`: fetcher.go, guard.go, guard_test.go
- `internal/crawler`: crawler.go, crawler_test.go

**Done when:**

- [ ] Migration applies and rolls back
- [ ] `docker compose up` starts app, Postgres and Redis, and migrations run
- [ ] Fake-shop test proves N1 and F4
- [ ] Restart resumes from `next_check_at` with no duplicate observations
- [ ] 24 h run against the real shop with no 429s

### M2: The product

API, login, alerts, email, dashboard, two more shops.

**New files: 45 (running total 82)**

- `db/migration`: 000002_users_alerts.up.sql, 000002_users_alerts.down.sql
- `db/query`: user.sql, session.sql, watch.sql, alert.sql
- `internal/db`: tx_create_user.go
- `internal/alert`: evaluator.go, evaluator_test.go
- `internal/auth`: password.go, paseto.go, auth_test.go
- `internal/worker`: distributor.go, processor.go, task_verify_email.go, task_alert_email.go, outbox_relay.go
- `internal/mail`: sender.go
- `proto`: cicada.proto
- `internal/api`: server.go, interceptor.go, user.go, shop.go, watch.go, alert.go, api_test.go, http.go
- `internal/adapter/shopb`: shopb.go, shopb_test.go
- `internal/adapter/shopb/testdata`: product.html
- `internal/adapter/shopc`: shopc.go, shopc_test.go
- `internal/adapter/shopc/testdata`: product.html
- `web`: package.json, vite.config.js, index.html
- `web/src`: main.js, App.vue, api.js, router.js
- `web/src/views`: Login.vue, Watches.vue, PageHistory.vue, Alerts.vue
- `.github/workflows`: ci.yaml

**Done when:**

- [ ] F1, F2, F5 and F7 pass end to end
- [ ] N2, N3 and N7 pass
- [ ] Three adapters pass fixture tests
- [ ] CI green; `docker compose up` gives a working system

### M3: Hardening

robots.txt, retries, category discovery, parser-breakage detection, metrics.

**New files: 12 (running total 94)**

- `internal/fetch`: robots.go, robots_test.go, retry.go, dnscache.go
- `internal/crawler`: discovery.go, discovery_test.go, health.go, health_test.go
- `internal/telemetry`: metrics.go, tracing.go
- `internal/api`: admin.go
- `internal/worker`: task_maintenance.go

**Done when:**

- [ ] F6 and F8 pass
- [ ] SSRF tests reject private IPs and off-list redirects
- [ ] A broken fixture pauses the shop's alerts and raises a metric
- [ ] A price move over 50% is confirmed by a second fetch before alerting
- [ ] N6 load test passes

### M4: Distribution

Serf, then consistent hashing, then Raft, then Kubernetes. Each step works before the next starts.

**New files: 25 (running total 119)**

- `proto`: cluster.proto
- `internal/cluster`: membership.go, ring.go, ring_test.go, fsm.go, raft.go, coordinator.go, transport.go, server.go, cluster_test.go
- `internal/auth`: tls.go, casbin.go
- `certs`: ca-config.json, ca-csr.json, server-csr.json, client-csr.json
- `config`: model.conf, policy.csv
- `deploy/helm/cicada`: Chart.yaml, values.yaml
- `deploy/helm/cicada/templates`: statefulset.yaml, deployment.yaml, service.yaml, ingress.yaml
- `.github/workflows`: deploy.yaml

**Done when:**

- [ ] 3-node cluster: kill the leader and an owner; N1, N4 and N5 still hold
- [ ] Node-to-node calls without a valid certificate fail
- [ ] `helm install` works on a local cluster, then EKS
