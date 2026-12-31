# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M1** (target: 37 files)
- Completed Milestones: none

## Files Completed (10 / 37 in M1)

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

## Remaining in M1 (27 files)

- Root & ops: `README.md`, `go.sum`, `Makefile`, `docker-compose.yaml`, `Dockerfile`, `start.sh`, `wait-for.sh`, `docs/cicada-wasp.svg`
- Config & entry: `cmd/cicada/main.go`, `internal/config/config.go`
- DB layer: `internal/db/store.go`, `internal/db/tx_record_observation.go`, `internal/db/tx_record_observation_test.go`
- Adapters: `internal/adapter/adapter.go`, `internal/adapter/registry.go`, `internal/adapter/shopa/shopa.go`, `internal/adapter/shopa/shopa_test.go`, `internal/adapter/shopa/testdata/product.html`
- Frontier: `internal/frontier/selector.go`, `internal/frontier/selector_test.go`, `internal/frontier/politeness.go`, `internal/frontier/politeness_test.go`
- Fetch: `internal/fetch/fetcher.go`, `internal/fetch/guard.go`, `internal/fetch/guard_test.go`
- Crawler: `internal/crawler/crawler.go`, `internal/crawler/crawler_test.go`

## Dependencies for Next Batches

- **M1 Batch 2 (`internal/config`, `internal/db`, `internal/adapter`):** Needs `sqlc generate` output under `internal/db/sqlc` (excluded from file count) before wiring `Store` and `RecordObservationTx`.
- **M1 Batch 3 (`internal/frontier`, `internal/fetch`, `internal/crawler`, `cmd/cicada`):** Depends on `Adapter` interface, `ClaimShopSlot`/`ReleaseShopSlot`, and `RecordObservationTx`.
- **M2 prep:** Confirm whether `web/` stays TypeScript (`.ts`/`.tsx`) so M2 file paths align with the existing scaffold.
