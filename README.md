# gload

Tiny concurrent HTTP load generator in Go. Hammers a URL for a fixed duration, reports throughput, p50/p95/p99, and status codes.

```sh
go build -o gload .
./gload -url http://localhost:8080/check -workers 64 -duration 30s -token secret1
```

| Flag | Default |
| --- | --- |
| `-url` | required |
| `-workers` | 32 |
| `-duration` | 10s |
| `-token` | none (sent as `Authorization: Bearer`) |

## Example

`./gload -url http://localhost:8080/check -workers 64 -duration 30s -token secret1` vs ShardGate:

```
URL:      http://localhost:8080/check
Workers:  64
Duration: 30s (actual 30.02s)
Requests: 3974864 (132405.3 req/sec)
Latency:  p50=399.023µs p95=833.847µs p99=1.199112ms
Status codes:
  429: 3974833
  200: 31
```

`wrk -t4 -c64 -d30s` same target: 193775 req/sec. Both are closed-loop here (`wrk2` would be open-loop) — gap is Go `net/http` per-request overhead + goroutine scheduling vs `wrk`'s C event loop.

Note: this run is mostly rejections (3974833x429, 31x200). Admitted 31 vs ceiling 10+30=40 (bucket drained by prior smoke run) — matches token-bucket math, limiter correct from the outside.
