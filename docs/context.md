# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M2** (17 / 45 files complete; running total: 54 / 82)
- Completed Milestones: M1 (tests & vet green; pending final `make migrate-up` + commit of 8 root/ops/fix files)
- Last Pushed Commit: `56b16ef`

## Files Completed in M2 (17 / 45)

- Batch 1: `000002_users_alerts.{up,down}.sql`, `db/query/{user,session,watch,alert}.sql`, `internal/auth/{password,paseto,auth_test}.go`, `internal/db/tx_create_user.go`, `internal/alert/evaluator{,_test}.go`
- Batch 2: `internal/mail/sender.go`, `internal/worker/{distributor,processor,outbox_relay,task_verify_email,task_alert_email}.go`

## Remaining in M2 (28 files)

- Proto & API: `proto/cicada.proto`, `internal/api/{server,interceptor,user,shop,watch,alert,api_test,http}.go`
- Adapters: `internal/adapter/shopb/*`, `internal/adapter/shopc/*` (6 files)
- Frontend (TS scaffold): `web/package.json`, `web/vite.config.ts`, `web/index.html`, `web/src/main.ts`, `web/src/App.vue`, `web/src/api.ts`, `web/src/router.ts`, `web/src/views/{Login,Watches,PageHistory,Alerts}.vue`
- CI: `.github/workflows/ci.yaml`

## Dependencies for M2 Batch 3

- Run `go get github.com/hibiken/asynq && go mod tidy` and pass `go test -race -count=1 ./...` + `go vet ./...`.
- Align `WorkerStore` / `OutboxStore` adapters with `sqlc` generated types when wiring `cmd/cicada/main.go`.
