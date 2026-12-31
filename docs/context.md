# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M2** (target: 45 new files; running total: 82)
- Completed Milestones: M1 (tests & vet green; pending final `make migrate-up` + commit of 8 root/ops/fix files)

## Files Completed in M2 (11 / 45)

- `db/migration/000002_users_alerts.up.sql`, `db/migration/000002_users_alerts.down.sql`
- `db/query/user.sql`, `db/query/session.sql`, `db/query/watch.sql`, `db/query/alert.sql`
- `internal/auth/password.go`, `internal/auth/paseto.go`, `internal/auth/auth_test.go`
- `internal/db/tx_create_user.go`
- `internal/alert/evaluator.go`, `internal/alert/evaluator_test.go`

## Remaining in M2 (34 files)

- Worker & mail: `internal/mail/sender.go`, `internal/worker/distributor.go`, `internal/worker/processor.go`, `internal/worker/task_verify_email.go`, `internal/worker/task_alert_email.go`, `internal/worker/outbox_relay.go`
- Proto & API: `proto/cicada.proto`, `internal/api/server.go`, `internal/api/interceptor.go`, `internal/api/user.go`, `internal/api/shop.go`, `internal/api/watch.go`, `internal/api/alert.go`, `internal/api/api_test.go`, `internal/api/http.go`
- Adapters: `internal/adapter/shopb/*`, `internal/adapter/shopc/*` (6 files)
- Frontend (TS scaffold): `web/package.json`, `web/vite.config.ts`, `web/index.html`, `web/src/main.ts`, `web/src/App.vue`, `web/src/api.ts`, `web/src/router.ts`, `web/src/views/{Login,Watches,PageHistory,Alerts}.vue`
- CI: `.github/workflows/ci.yaml`

## Dependencies for M2 Batch 2

- Run `go get golang.org/x/crypto` and `go mod tidy` so `internal/auth` compiles.
- Wire `internal/mail/sender.go` and `internal/worker/*` (outbox relay `FOR UPDATE SKIP LOCKED` + Asynq tasks).
