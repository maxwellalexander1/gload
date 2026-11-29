# mini_wrk — gload

A tiny concurrent HTTP load generator in Go (learning project).
Spawns N goroutines, hammers a URL for a fixed duration, reports throughput, p50/p95/p99, and status-code breakdown (e.g. 200 vs 429).

Full design doc (worker pool, connection reuse, validation TODOs): see [architecture.md](./architecture.md).

## Quickstart

```sh
go build -o gload .
./gload -url http://localhost:8080/check -workers 64 -duration 30s -token secret1
```

| Flag | Default | Description |
| --- | --- | --- |
| `-url` | required | Target URL |
| `-workers` | 32 | Number of concurrent goroutines |
| `-duration` | 10s | How long to run |
| `-token` | none | Bearer token sent in the Authorization header |

## Example output (real local run)

From `./gload -url http://127.0.0.1:18081/ -workers 8 -duration 3s` against `python3 -m http.server 18081`:

```
URL:      http://127.0.0.1:18081/
Workers:  8
Duration: 3s (actual 3.001s)
Requests: 2608 (869.0 req/sec)
Latency:  p50=9.031053ms p95=14.709207ms p99=17.075247ms
Status codes:
  200: 2608
```

## Validation

Not yet run against ShardGate + `wrk`. See [architecture.md](./architecture.md) for the comparison table — TODO until real ShardGate numbers exist (real numbers only, no placeholders).

## Files

| File | Purpose |
| --- | --- |
| `main.go` | flags, shared client, workers, merge + report |
| `go.mod` | `module gload`, Go 1.21, no external deps |
| `architecture.md` | full original design doc |
| `.vibe-wise/learning_notes.md` | build/design log |
