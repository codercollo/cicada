# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M2** (31 / 45 files complete; running total: 68 / 82)
- Completed Milestones: M1
- Last Pushed Commit: `8e762dd`

## Files Completed in M2 (31 / 45)

- Batch 1: `000002_users_alerts.{up,down}.sql`, `db/query/{user,session,watch,alert}.sql`, `internal/auth/{password,paseto,auth_test}.go`, `internal/db/tx_create_user.go`, `internal/alert/evaluator{,_test}.go`
- Batch 2: `internal/mail/sender.go`, `internal/worker/{distributor,processor,outbox_relay,task_verify_email,task_alert_email}.go`
- Batch 3: `proto/cicada.proto`, `internal/api/{server,interceptor,user,shop,watch,alert,http,api_test}.go`
- Batch 4: `internal/adapter/shopb/{shopb.go,shopb_test.go,testdata/product.html}`, `internal/adapter/shopc/{shopc.go,shopc_test.go,testdata/product.html}`

## Remaining in M2 (14 files)

- Frontend (TS scaffold): `web/package.json`, `web/vite.config.ts`, `web/index.html`, `web/src/main.ts`, `web/src/App.vue`, `web/src/api.ts`, `web/src/router.ts`, `web/src/views/{Login,Watches,PageHistory,Alerts}.vue` (13 files)
- CI: `.github/workflows/ci.yaml`

## Dependencies for M2 Batch 5

- Pass `go test -race -count=1 ./internal/adapter/...` and `go vet ./...`, then commit & push.
- Align `web/src/api.ts` and `web/src/router.ts` with the existing Vue 3 + TypeScript Vite scaffold.
