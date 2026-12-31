# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M1** (target: 37 files)
- Completed Milestones: none

## Files Completed (21 / 37 in M1)

- `go.mod`
- `sqlc.yaml`
- `app.env.example`
- `.gitignore`
- `.dockerignore`
- `db/migration/000001_core.up.sql`
- `db/migration/000001_core.down.sql`
- `db/query/shop.sql`
- `db/query/page.sql`
- `db/query/observation.sql`
- `internal/config/config.go`
- `internal/db/store.go`
- `internal/db/tx_record_observation.go`
- `internal/db/tx_record_observation_test.go`
- `internal/adapter/adapter.go`
- `internal/adapter/registry.go`
- `internal/adapter/shopa/testdata/product.html`
- `internal/adapter/shopa/shopa.go`
- `internal/adapter/shopa/shopa_test.go`

_(Note: `internal/config/config.go` + `internal/db/_`+`internal/adapter/_`= 11 files in Batch 2;`go.sum` remains generated.)_

## Remaining in M1 (16 files)

- Root & ops: `README.md`, `go.sum`, `Makefile`, `docker-compose.yaml`, `Dockerfile`, `start.sh`, `wait-for.sh`, `docs/cicada-wasp.svg`
- Entry: `cmd/cicada/main.go`
- Frontier: `internal/frontier/selector.go`, `internal/frontier/selector_test.go`, `internal/frontier/politeness.go`, `internal/frontier/politeness_test.go`
- Fetch: `internal/fetch/fetcher.go`, `internal/fetch/guard.go`, `internal/fetch/guard_test.go`
- Crawler: `internal/crawler/crawler.go`, `internal/crawler/crawler_test.go`

## Dependencies for Next Batches

- **M1 Batch 3 (`internal/frontier`, `internal/fetch`, `internal/crawler`, `cmd/cicada`):** Depends on `db.Store`, `db.RecordObservationTx`, `db.ErrStaleOwner`, `adapter.Adapter`, and `config.Load`.
- **M1 Batch 4 (Root & ops):** `Makefile`, `Dockerfile`, `docker-compose.yaml`, `start.sh`, `wait-for.sh`, `README.md`, `docs/cicada-wasp.svg`.
- **M2 prep:** Confirm whether `web/` stays TypeScript (`.ts`/`.tsx`) so M2 file paths align with the existing scaffold.
