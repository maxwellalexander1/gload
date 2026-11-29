package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

// workerResult holds one worker's local notebook.
// Each worker writes only to its own result, so no mutex is needed on the hot path.
type workerResult struct {
	latencies []time.Duration
	statuses  map[int]int
	errors    int
}

func main() {
	urlFlag := flag.String("url", "", "Target URL")
	workersFlag := flag.Int("workers", 32, "Number of concurrent goroutines")
	durationFlag := flag.Duration("duration", 10*time.Second, "How long to run")
	tokenFlag := flag.String("token", "", "Bearer token sent in the Authorization header")
	flag.Parse()

	if *urlFlag == "" {
		fmt.Fprintln(os.Stderr, "error: -url is required")
		flag.Usage()
		os.Exit(1)
	}
	if *workersFlag <= 0 {
		fmt.Fprintln(os.Stderr, "error: -workers must be > 0")
		os.Exit(1)
	}

	// One shared client so connections are reused.
	// Sizing idle connections to worker count means the benchmark
	// measures the server, not TCP handshakes.
	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConnsPerHost: *workersFlag,
			MaxIdleConns:        *workersFlag,
		},
	}

	// Headphone-timer for all runners: fires once after -duration.
	ctx, cancel := context.WithTimeout(context.Background(), *durationFlag)
	defer cancel()

	start := time.Now()

	var wg sync.WaitGroup
	results := make(chan workerResult, *workersFlag)

	for i := 0; i < *workersFlag; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- worker(ctx, client, *urlFlag, *tokenFlag)
		}()
	}

	// Close results once every worker has stopped.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Merge step: combine all local notebooks once, at the end.
	var allLatencies []time.Duration
	mergedStatuses := make(map[int]int)
	totalErrors := 0
	for r := range results {
		allLatencies = append(allLatencies, r.latencies...)
		for code, n := range r.statuses {
			mergedStatuses[code] += n
		}
		totalErrors += r.errors
	}

	elapsed := time.Since(start)
	total := len(allLatencies) + totalErrors

	sort.Slice(allLatencies, func(i, j int) bool { return allLatencies[i] < allLatencies[j] })

	fmt.Printf("URL:      %s\n", *urlFlag)
	fmt.Printf("Workers:  %d\n", *workersFlag)
	fmt.Printf("Duration: %s (actual %s)\n", *durationFlag, elapsed.Round(time.Millisecond))
	fmt.Printf("Requests: %d (%.1f req/sec)\n", total, float64(total)/elapsed.Seconds())
	if len(allLatencies) > 0 {
		fmt.Printf("Latency:  p50=%s p95=%s p99=%s\n",
			percentile(allLatencies, 0.50),
			percentile(allLatencies, 0.95),
			percentile(allLatencies, 0.99),
		)
	} else {
		fmt.Println("Latency:  no successful responses")
	}
	fmt.Println("Status codes:")
	if len(mergedStatuses) == 0 {
		fmt.Println("  (none)")
	}
	for code, n := range mergedStatuses {
		fmt.Printf("  %d: %d\n", code, n)
	}
	if totalErrors > 0 {
		fmt.Printf("  errors (no response): %d\n", totalErrors)
	}
}

// worker loops sending requests until ctx fires.
// It records into LOCAL slice/map only — no shared lock here.
func worker(ctx context.Context, client *http.Client, url, token string) workerResult {
	res := workerResult{statuses: make(map[int]int)}
	for {
		// Check the timer before starting another lap.
		select {
		case <-ctx.Done():
			return res
		default:
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			res.errors++
			return res // bad URL etc — no point looping
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		start := time.Now()
		resp, err := client.Do(req)
		lat := time.Since(start)
		if err != nil {
			// Context expiring at the end shows up here — just stop.
			if ctx.Err() != nil {
				return res
			}
			res.errors++
			continue
		}
		// Drain + close so the connection can be reused.
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		res.latencies = append(res.latencies, lat)
		res.statuses[resp.StatusCode]++
	}
}

// percentile expects a sorted slice. p is 0.50, 0.95, 0.99 etc.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(p * float64(len(sorted)))
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
