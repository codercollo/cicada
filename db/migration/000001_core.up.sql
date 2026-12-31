CREATE TYPE page_kind AS ENUM ('product', 'category');
CREATE TYPE page_status AS ENUM ('active', 'gone', 'blocked');

CREATE TABLE shops (
    id              bigserial PRIMARY KEY,
    hostname        varchar NOT NULL UNIQUE,
    adapter_key     varchar NOT NULL,
    currency        char(3) NOT NULL,
    enabled         boolean NOT NULL DEFAULT true,
    min_delay_ms    int NOT NULL DEFAULT 2000,
    parser_broken   boolean NOT NULL DEFAULT false,
    assignment_epoch bigint NOT NULL DEFAULT 0,
    slot_token      uuid,
    slot_started_at timestamptz,
    next_slot_at    timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pages (
    id              bigserial PRIMARY KEY,
    shop_id         bigint NOT NULL REFERENCES shops (id),
    url             text NOT NULL UNIQUE,
    kind            page_kind NOT NULL,
    status          page_status NOT NULL DEFAULT 'active',
    parent_id       bigint REFERENCES pages (id),
    depth           smallint NOT NULL DEFAULT 0,
    tier            smallint NOT NULL DEFAULT 2,
    name            text,
    price_minor     bigint,
    currency        char(3),
    in_stock        boolean,
    content_hash    bytea,
    suspect_hash    bytea,
    etag            text,
    last_modified   text,
    fail_count      int NOT NULL DEFAULT 0,
    last_checked_at timestamptz,
    last_changed_at timestamptz,
    next_check_at   timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pages_tier_check CHECK (tier BETWEEN 1 AND 3),
    CONSTRAINT pages_depth_check CHECK (depth >= 0)
);

CREATE INDEX pages_frontier_idx ON pages (shop_id, tier, next_check_at);
CREATE INDEX pages_parent_id_idx ON pages (parent_id);

CREATE TABLE price_observations (
    id           bigserial PRIMARY KEY,
    page_id      bigint NOT NULL REFERENCES pages (id),
    name         text NOT NULL,
    price_minor  bigint,
    currency     char(3) NOT NULL,
    in_stock     boolean NOT NULL,
    content_hash bytea NOT NULL,
    observed_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX price_observations_page_observed_idx ON price_observations (page_id, observed_at);

CREATE TABLE crawl_attempts (
    id          bigserial PRIMARY KEY,
    shop_id     bigint NOT NULL REFERENCES shops (id),
    page_id     bigint REFERENCES pages (id),
    http_status int,
    outcome     varchar NOT NULL,
    duration_ms int NOT NULL,
    error       text,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX crawl_attempts_shop_created_idx ON crawl_attempts (shop_id, created_at);
CREATE INDEX crawl_attempts_created_idx ON crawl_attempts (created_at);