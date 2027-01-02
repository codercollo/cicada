# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M2** (45 / 45 files complete; running total: 82 / 82)
- Completed Milestones: M1, M2 (code complete; pending E2E + HTTP/spec.md parity check)
- Last Pushed Commit: `651a814`

## Files Completed in M2 (45 / 45)

- Batch 1: `000002_users_alerts.{up,down}.sql`, `db/query/{user,session,watch,alert}.sql`, `internal/auth/{password,paseto,auth_test}.go`, `internal/db/tx_create_user.go`, `internal/alert/evaluator{,_test}.go`
- Batch 2: `internal/mail/sender.go`, `internal/worker/{distributor,processor,outbox_relay,task_verify_email,task_alert_email}.go`
- Batch 3: `proto/cicada.proto`, `internal/api/{server,interceptor,user,shop,watch,alert,http,api_test}.go`
- Batch 4: `internal/adapter/shopb/{shopb.go,shopb_test.go,testdata/product.html}`, `internal/adapter/shopc/{shopc.go,shopc_test.go,testdata/product.html}`
- Batch 5: `web/{package.json,pnpm-lock.yaml,vite.config.ts,index.html,src/{main.ts,App.vue,api.ts,router.ts,views/{Login,Watches,PageHistory,Alerts}.vue}}`, `.github/workflows/ci.yaml`

## Remaining Before M3

- Align `internal/api/http.go` + `watch.go` with `docs/spec.md` (`/v1/*` and `{ url }` watch payload) and finish `Login.vue` / `App.vue` / `Watches.vue` session & watch wiring.
- Run `pnpm --dir web exec tsc --noEmit && pnpm --dir web run build` and verify `docker compose up` + F1/F2/F5/F7/N2/N3/N7.
