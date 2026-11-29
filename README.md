# mini_wrk — gload

A tiny concurrent HTTP load generator in Go (learning project).
Spawns N goroutines, hammers a URL for a fixed duration, reports throughput, p50/p95/p99, and status-code breakdown (e.g. 200 vs 429).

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

## Design

- **Worker pool.** Each worker loops sending requests until the context deadline fires.
- **Connection reuse.** One shared `http.Client` with a tuned `Transport` (idle connections sized to the worker count), so the benchmark measures the server and not TCP handshakes.
- **No shared lock on the hot path.** Each worker records latencies into its own slice. Slices are merged once at the end, then sorted to compute p50, p95 and p99.
- **Status breakdown.** Responses are counted by status code, which makes rate limiting visible (for example 200 vs 429).

## Limitations

- Closed-loop load only: workers wait for each response before sending the next request, so latency can be understated under overload (coordinated omission).
- Single target URL and a single token.
- Not a replacement for `wrk` or `vegeta`. It is a learning project.

## Validation

Not yet run against ShardGate + `wrk`. Comparison table TODO until real ShardGate numbers exist (real numbers only, no placeholders).

## Files

| File | Purpose |
| --- | --- |
| `main.go` | flags, shared client, workers, merge + report |
| `go.mod` | `module gload`, Go 1.21, no external deps |
| `.vibe-wise/learning_notes.md` | build/design log |
