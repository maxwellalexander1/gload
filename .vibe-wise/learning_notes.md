# Learning Notes — gload

## Preferences
- No `.vibe-wise/preferences.json` found, defaulting to Beginner depth (simple analogies).

## Design (confirmed 2026-11-29)
Goal: concurrent HTTP load generator per README — flags `-url, -workers, -duration, -token`, report req/sec, p50/p95/p99, status breakdown.

Decisions (Option A+A):
- Shutdown: `context.WithTimeout(duration)` — like headphone-timers for runners. Auto-cancels in-flight `http.Request`s. Chosen over done-channel because it's idiomatic and handles in-flight cancel.
- Results: per-worker local `[]time.Duration` + `map[int]int`, merged once at end. Like each cashier has own notebook. Chosen to avoid mutex on hot path (README requirement).

Structure:
```
flags -> main() -> ctx WithTimeout + shared http.Client
  -> N workers loop GET until ctx.Done(), record locally
  -> merge slices -> sort -> percentiles, merge maps -> print
```

Next: Implementation Checkpoint signed off — `go.mod`, `main.go` built.

## Implementation (2026-11-29)
What changed: added `go.mod` (module gload, go 1.21) + `main.go` (single file: flag parsing, shared http.Client with MaxIdleConnsPerHost=workers, context.WithTimeout, WaitGroup workers with local latencies/maps, merge+sort for p50/p95/p99, status breakdown print).
Why: matches confirmed A+A design — context auto-cancels requests; local notebooks avoid lock on hot path; tuned Transport measures server not handshakes.
Test: `go vet` + `go build` clean; `./gload` vs `python3 -m http.server` (8 workers, 3s) → 2308 req, 769 req/sec, p50~9.2ms, all 200s; missing `-url` correctly exits 1.

## Docs split design (confirmed 2026-11-29)
Goal: audit README TODOs + split into architecture.md (full) + new minimal README.md.
Audit: flags/worker-pool/reuse/no-lock/status all done in main.go; Example output + Validation table still TODO — will fill Example with real local python-server run only, leave ShardGate/wrk TODO honest.
Map: README.md (today) -> architecture.md (exact copy) + README.md (new: intro, quickstart, real local output labeled, files table, link to architecture.md).

## Docs split implementation (2026-11-29)
What changed: `architecture.md` = exact cp of old README (2195B preserved); `README.md` overwritten minimal (1522B: intro, quickstart, flags, real local run 2608 req 869/s p50 9.03ms labeled python-server, validation TODO honest, files table).
Why: front-door sign vs blueprints split; no faked ShardGate/wrk numbers.
Test: `go vet + go build` clean.

## Git design (confirmed 2026-11-29)
Goal: git init + push to git@github.com:maxwellalexander1/gload.git with architecture.md ignored.
Decisions: `.gitignore` = architecture.md (requested, stays on disk untracked) + gload binary (9MB build output); commit .vibe-wise/ (small history); regular push -u origin main, no force.
