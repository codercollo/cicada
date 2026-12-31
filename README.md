<p align="center"><img src="docs/cicada-wasp.svg" alt="Cartoon cicada wasp holding a price tag" width="320"></p>

# Cicada

Multi-site price and stock tracker. It watches product pages, records changes and emails you when a price drops or an item is back in stock.

`schedule → frontier → download → parse → compare → store → alert`

## Stack

Go, PostgreSQL, Redis + Asynq, gRPC + REST, Vue, Docker. A crawler cluster (Serf, Raft) comes last.

## Quick start (planned)

```sh
cp app.env.example app.env
docker compose up
```

## Crawl politely

Each shop gets one request at a time, at least 2 s apart. robots.txt is obeyed from M3. Check a shop's terms before adding it, and prefer an official API or feed.

## Milestones

- [ ] M1: one binary, one shop, Docker
- [ ] M2: API, login, alerts, dashboard, three shops
- [ ] M3: hardening
- [ ] M4: distribution and Kubernetes

## Docs

[Spec](spec.md) · [System design](system-design.md) · [Schema](db.dbml) · [Project structure](project-structure.txt)
