# Cicada: system design

# Part 1: High-level design

## 1.1 Context

```mermaid
flowchart LR
  U[User] --> W[Vue dashboard] --> G[API: gRPC + gateway]
  G --> DB[(PostgreSQL)]
  C[Crawler: one owner per shop] --> S[Shops]
  C --> DB
  R[Outbox relay] --> DB
  R --> Q[(Redis / Asynq)] --> E[Email worker] --> U
```

## 1.2 Pipeline

**Schedule → frontier → download → parse → compare → store → alert**

| Stage | Component | Source of truth |
|---|---|---|
| Schedule, front queues | `frontier.Selector`: weighted pick across 3 tiers | `pages` |
| Politeness, back queues | One loop per owned shop + `frontier.Politeness` | `shops` |
| Download | `fetch.Fetcher`: guard, robots, DNS cache, timeouts | |
| Parse | `adapter.Adapter` per shop | |
| Compare | SHA-256 of normalised name, price, currency, stock | `pages.content_hash` |
| Store | `RecordObservationTx` | Postgres |
| Alert | `alert.Evaluator` in the same transaction, then outbox | `alert_events` |

## 1.3 Key decisions

| Decision | Why | Cost |
|---|---|---|
| Postgres is the frontier | Durable, and 10,000 rows need no separate queue system | One query per fetch |
| Unique index for "URL seen?" | Exact, no Bloom filter at this size | Index growth |
| Transactional outbox | Commit and enqueue cannot be made atomic across Postgres and Redis | Relay delay of about 1 s |
| Hash extracted fields only | Ads and banners don't create false changes | Other page changes are invisible |
| Raft holds only assignments | Small, rarely written state | Needs 3 voters |
| Database guard besides Raft | A partitioned old owner may still think it owns a shop | Two updates per fetch |

## 1.4 Deployment

M1 to M3: one `cicada` process (all roles), Postgres, Redis. M4: the API and worker roles run as a Deployment; crawlers run as a StatefulSet (stable IDs and Raft volumes): 3 voters, extra nodes join as non-voters. In production the image comes from Amazon ECR, Postgres is Amazon RDS, Redis is ElastiCache and secrets come from AWS Secrets Manager. Locally, Docker Compose runs the app, Postgres and Redis (see `spec.md` 5.1).

With 5 shops, a second or third crawler adds failover, not throughput.

# Part 2: Low-level design

## 2.1 Interfaces

```go
type Product struct {
    Name       string
    PriceMinor *int64 // nil when the page shows no price
    Currency   string
    InStock    bool
}

type Adapter interface {
    Key() string
    Normalize(rawURL string) (string, error) // drop tracking params and fragments
    ParseProduct(body []byte) (Product, error)
    ParseCategory(body []byte) (links []string, next string, err error)
}

type Fetcher interface {
    Fetch(ctx context.Context, req Request) (Response, error) // ETag, Last-Modified aware
}

type Ownership interface { // static in M1-M3, Raft-backed in M4
    Owned() <-chan []Assignment // {ShopID, Epoch}
}
```

## 2.2 Crawl loop (one per owned shop)

1. **Claim the slot.** No row back means wait and retry.

```sql
UPDATE shops
SET slot_token = @token,
    slot_started_at = now(),
    next_slot_at = now() + interval '15 seconds' -- longer than the fetch timeout
WHERE id = @shop_id AND enabled AND next_slot_at <= now()
  AND assignment_epoch = @epoch
RETURNING min_delay_ms;
```

2. **Pick a page.** Choose a tier by weight 6:3:1 among tiers with due pages, then:

```sql
SELECT * FROM pages
WHERE shop_id = @shop_id AND tier = @tier AND status = 'active'
  AND next_check_at <= now()
ORDER BY next_check_at
LIMIT 1;
```

3. **Fetch** with a context deadline of 10 s.
4. **Parse and hash.**
5. **Commit** (2.3).
6. **Release:** `next_slot_at = greatest(slot_started_at + delay, now())` where `slot_token = @token`.

If a process dies mid-fetch, the slot frees itself after 15 s. robots.txt fetches, redirects and retries each claim a slot too.

## 2.3 RecordObservationTx

1. `SELECT ... FROM shops WHERE id = @shop FOR SHARE`, and abort unless `slot_token` and `assignment_epoch` still match. This is the fence.
2. `SELECT ... FROM pages WHERE id = @page FOR UPDATE`.
3. Insert the `crawl_attempts` row.
4. If the hash is unchanged: update `last_checked_at`, `next_check_at`, and commit.
5. Else insert `price_observations`, update the page's current values (the ledger and balance pattern).
6. For each enabled alert on the page, evaluate. If the condition is true and `armed`: insert `alert_events`, set `armed = false`. If false: set `armed = true`.
7. Commit.

`price_observations` is never updated or deleted by the application.

**Suspect values:** a move over 50%, or a changed currency, stores nothing. The hash goes to `pages.suspect_hash` and the page is rechecked soon. A second identical result is accepted.

## 2.4 Alert delivery

```mermaid
sequenceDiagram
  participant T as Tx
  participant R as Relay
  participant Q as Asynq
  participant W as Worker
  T->>T: insert alert_event (pending)
  R->>T: poll pending, FOR UPDATE SKIP LOCKED
  R->>Q: enqueue with TaskID = event id
  R->>T: status = queued
  Q->>W: deliver (retry with backoff)
  W->>W: skip if already sent
  W->>T: send email, status = sent
```

A maintenance task requeues events stuck in `queued` for over 15 minutes. After the last retry the status is `failed`. Only verified users receive mail. A crash between sending and marking `sent` can duplicate one email.

## 2.5 Failures and parser health

| Result | Action |
|---|---|
| Timeout, 5xx | Page backoff: 1, 5, 30 min, then its normal interval |
| 429, 503 | Push `shops.next_slot_at` by `Retry-After` or an exponential delay |
| 404, 410 | After 3 in a row, page `status = gone` |
| Parse error or empty name | Keep the last good values, count it |
| Over 30% parse failures in the last 50 attempts | Set `parser_broken`, hold alerts, keep probing 1 page a minute |

Metrics, labelled by shop: `crawl_lag_seconds`, `fetch_total{outcome}`, `parse_failures_total`, `due_pages{tier}`, `outbox_pending`.

## 2.6 Cluster (M4)

```mermaid
flowchart LR
  Serf[Serf membership] -->|join, fail| L[Raft leader]
  L -->|hash ring on hostname| P[Proposed owners]
  P -->|Apply| F[FSM: shop to node, epoch]
  F --> N1[Node 1 loops]
  F --> N2[Node 2 loops]
  F --> N3[Node 3 loops]
```

- The ring hashes shop hostnames onto nodes, with 100 virtual nodes each. With only 5 shops the spread can still be uneven, so the leader caps each node at ceil(shops / live nodes) and moves the overflow to the next node on the ring.
- The FSM stores `{shop_id: node_id, epoch}`. The epoch is the Raft log index of the change.
- A new owner writes `assignment_epoch = epoch` where the stored epoch is lower, then claims slots. The old owner's claims and commits now fail.
- A graceful leave transfers leadership first. A failed node's shops move at once, but it stays a Raft member until it is explicitly removed, so a flapping node does not shrink the quorum.
- Raft and cluster gRPC share one port (byte-prefix multiplexing, as in the Go book), with mutual TLS. Casbin: `crawler` may join and read assignments, `admin` may remove nodes.
- Losing quorum stops reassignment only. Current owners keep crawling.

## 2.7 Security

PASETO access tokens last 15 min; refresh sessions last 30 days and are stored so they can be revoked. Verification codes are stored hashed and expire in 15 min. Passwords use bcrypt. Login and watch creation are rate limited with a Redis token bucket, and each user has a watch quota (default 200). The SSRF guard checks the resolved IP at dial time, which also blocks DNS rebinding.
