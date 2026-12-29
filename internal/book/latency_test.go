package book

import (
	"os"
	"slices"
	"testing"
	"time"
)

type latencySamples struct {
	limit, market, cancel []time.Duration
}

// rank is in thousandths. Input must be sorted and nonempty.
func nearestRank(sorted []time.Duration, rank int) time.Duration {
	return sorted[(len(sorted)*rank+999)/1000-1]
}

func TestNearestRank(t *testing.T) {
	values := make([]time.Duration, 1001)
	for i := range values {
		values[i] = time.Duration(i + 1)
	}
	for _, tc := range []struct{ n, rank, want int }{
		{1, 999, 1}, {4, 500, 2}, {5, 500, 3}, {1000, 999, 999}, {1001, 999, 1000},
	} {
		if got := nearestRank(values[:tc.n], tc.rank); got != time.Duration(tc.want) {
			t.Fatalf("n=%d rank=%d: got %d, want %d", tc.n, tc.rank, got, tc.want)
		}
	}
}

// Opt in to a fixed sample count independently of testing.B calibration.
func TestTailLatency(t *testing.T) {
	if os.Getenv("BOOK_LATENCY") != "1" {
		t.Skip("set BOOK_LATENCY=1 to collect latency percentiles")
	}
	initial, trace := mixedTrace()
	const runs = 8
	const total = runs * replaySize
	samples := latencySamples{
		limit:  make([]time.Duration, 0, total/2),
		market: make([]time.Duration, 0, total/4),
		cancel: make([]time.Duration, 0, total/4),
	}
	clock := make([]time.Duration, replaySize)
	for i := range clock {
		start := time.Now()
		clock[i] = time.Since(start)
	}
	replayMixed(t, seededBook(t, initial), trace, nil)
	for i := 0; i < runs; i++ {
		replayMixed(t, seededBook(t, initial), trace, &samples)
	}
	if len(samples.limit) != total/2 || len(samples.market) != total/4 || len(samples.cancel) != total/4 {
		t.Fatal("unexpected sample counts")
	}
	report := func(name string, values []time.Duration) {
		slices.Sort(values)
		t.Logf("%s n=%d ns p50=%d p95=%d p99=%d p99.9=%d", name, len(values),
			nearestRank(values, 500), nearestRank(values, 950), nearestRank(values, 990), nearestRank(values, 999))
	}
	all := make([]time.Duration, 0, total)
	all = append(all, samples.limit...)
	all = append(all, samples.market...)
	all = append(all, samples.cancel...)
	report("all", all)
	report("limit", samples.limit)
	report("market", samples.market)
	report("cancel", samples.cancel)
	report("clock", clock)
}
