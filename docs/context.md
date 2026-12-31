# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M2** (25 / 45 files complete; running total: 62 / 82)
- Completed Milestones: M1 (tests & vet green; pending final `make migrate-up` + commit of 8 root/ops/fix files)
- Last Pushed Commit: `405ecaf`

## Files Completed in M2 (25 / 45)

- Batch 1: `000002_users_alerts.{up,down}.sql`, `db/query/{user,session,watch,alert}.sql`, `internal/auth/{password,paseto,auth_test}.go`, `internal/db/tx_create_user.go`, `internal/alert/evaluator{,_test}.go`
- Batch 2: `internal/mail/sender.go`, `internal/worker/{distributor,processor,outbox_relay,task_verify_email,task_alert_email}.go`
- Batch 3: `proto/cicada.proto`, `internal/api/{server,interceptor,user,shop,watch,alert,http,api_test}.go`

## Remaining in M2 (20 files)

- Adapters: `internal/adapter/shopb/*`, `internal/adapter/shopc/*` (6 files)
- Frontend (TS scaffold): `web/package.json`, `web/vite.config.ts`, `web/index.html`, `web/src/main.ts`, `web/src/App.vue`, `web/src/api.ts`, `web/src/router.ts`, `web/src/views/{Login,Watches,PageHistory,Alerts}.vue` (13 files)
- CI: `.github/workflows/ci.yaml`

## Dependencies for M2 Batch 4

- Run `go get google.golang.org/grpc github.com/google/uuid && go mod tidy` and pass `go test -race -count=1 ./...` + `go vet ./...`.
- Implement `shopb` and `shopc` adapters with `testdata/product.html` fixtures and unit tests.
