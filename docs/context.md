# Cicada Build Context

- Module: `github.com/codercollo/cicada`
- Active Milestone: **M4** (complete: 25 / 25 files; running total: 119 / 119)
- Completed Milestones: M1, M2, M3, M4
- Last Pushed Commit: `3173b5f`

## Completed Milestones

- M1: Core scaffold, DB/Docker setup (37 files)
- M2: Auth, workers, gRPC/HTTP API, adapters, Vue 3 frontend, CI (45 files; pushed `651a814`)
- M3: Fetch guards (`dnscache`, `retry`, `robots`), crawler (`discovery`, `health`), telemetry (`metrics`, `tracing`), admin API, maintenance worker (pushed `8928fbd`)
- M4: Cluster proto, mTLS/Casbin auth, cert/policy configs, `internal/cluster` (9 files; pushed `3173b5f`), Helm chart (6 files), ECR/EKS deploy workflow (pending commit/push)

## M4 Progress (25 / 25)

- Batch 1: `proto/cluster.proto`, `certs/{ca-config.json,ca-csr.json,server-csr.json,client-csr.json}`, `config/{model.conf,policy.csv}`, `internal/auth/{tls.go,casbin.go}`
- Batch 2: `internal/cluster/{ring.go,ring_test.go,membership.go,fsm.go,raft.go,coordinator.go,transport.go,server.go,cluster_test.go}`
- Batch 3: `deploy/helm/cicada/{Chart.yaml,values.yaml,templates/{statefulset.yaml,deployment.yaml,service.yaml,ingress.yaml}}`, `.github/workflows/deploy.yaml`

## Verification

- Pending: `go test -race -count=1 ./... && go vet ./...`, `helm lint ./deploy/helm/cicada` (once Helm is available), and Docker Compose E2E flows (F1, F2, F5, F7, N2, N3, N7).
