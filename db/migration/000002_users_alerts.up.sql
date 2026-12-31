CREATE TYPE user_role AS ENUM ('user', 'admin');
CREATE TYPE alert_kind AS ENUM ('price_below', 'back_in_stock');
CREATE TYPE event_status AS ENUM ('pending', 'queued', 'sent', 'failed');

CREATE TABLE users (
    id                 bigserial PRIMARY KEY,
    email              varchar NOT NULL UNIQUE,
    hashed_password    varchar NOT NULL,
    role               user_role NOT NULL DEFAULT 'user',
    email_verified     boolean NOT NULL DEFAULT false,
    password_changed_at timestamptz NOT NULL DEFAULT now(),
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE verify_emails (
    id           bigserial PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users (id),
    secret_hash  bytea NOT NULL,
    used         boolean NOT NULL DEFAULT false,
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX verify_emails_user_id_idx ON verify_emails (user_id);

CREATE TABLE sessions (
    id                 uuid PRIMARY KEY,
    user_id            bigint NOT NULL REFERENCES users (id),
    refresh_token_hash bytea NOT NULL,
    user_agent         varchar NOT NULL,
    client_ip          varchar NOT NULL,
    is_blocked         boolean NOT NULL DEFAULT false,
    expires_at         timestamptz NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE watches (
    id         bigserial PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id),
    page_id    bigint NOT NULL REFERENCES pages (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX watches_user_page_idx ON watches (user_id, page_id);
CREATE INDEX watches_page_id_idx ON watches (page_id);

CREATE TABLE alerts (
    id              bigserial PRIMARY KEY,
    watch_id        bigint NOT NULL REFERENCES watches (id) ON DELETE CASCADE,
    kind            alert_kind NOT NULL,
    threshold_minor bigint,
    currency        char(3),
    enabled         boolean NOT NULL DEFAULT true,
    armed           boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX alerts_watch_id_idx ON alerts (watch_id);

CREATE TABLE alert_events (
    id             bigserial PRIMARY KEY,
    alert_id       bigint NOT NULL REFERENCES alerts (id) ON DELETE CASCADE,
    observation_id bigint NOT NULL REFERENCES price_observations (id),
    status         event_status NOT NULL DEFAULT 'pending',
    queued_at      timestamptz,
    sent_at        timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX alert_events_alert_obs_idx ON alert_events (alert_id, observation_id);
CREATE INDEX alert_events_status_created_idx ON alert_events (status, created_at);