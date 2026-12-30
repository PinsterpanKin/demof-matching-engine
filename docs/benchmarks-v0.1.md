# Order book benchmarks · v0.1

Measure one synchronous caller on one in-memory book, with GOMAXPROCS=1.
This suite covers service time inside the process. Queueing, an external
arrival rate, networking and persistence are outside its scope.

## Workloads and acceptance criteria

- **B1** keeps the original five microbenchmarks and their 1,024-call batches.
- **B2** measures a replacement cycle. Select a uniformly random live slot,
  cancel its order and submit a new unit bid at the same price with a fresh ID.
  Hold 64 price levels fixed while changing the number of orders. Then hold
  8,192 orders fixed while changing the number of levels. Distribute orders
  evenly. At one order per level, every cycle removes and recreates a tree
  node. Check cancellation, resting quantity and the restored book size.
- **B3** measures one command per operation. Start with 128 unit orders per
  side. Use uniform integer bids from 69 to 100 and asks from 101 to 132.
  Each shuffled block of 64 contains 16 passive limits, 8 markets and
  8 successful cancellations **per side**. An independent FIFO list per side
  selects the best maker and valid random cancellation targets before timing.
  Check every result including maker ID, price, quantity and taker ID. Both
  sides return to 128 orders at block boundaries.
- **B4** measures each B3 call with a monotonic clock after a warm-up.
  Record actual sample counts, nearest-rank p50, p95, p99 and p99.9 overall
  and by command. Keep checks and sorting outside each latency sample.
- **B5** collects CPU and allocation profiles in separate B3 runs. Inspect
  the replay stack, identify hot functions and allocation sites, and record
  GC activity. Treat profiles as diagnostic runs with instrumentation overhead.

Use deterministic inputs, bound ID history with fresh books, fail on unexpected
results, and record the machine, commands and observations. There is no fixed
speed threshold for this baseline.

## Reproduce from the repository root

Use Bash and Go 1.22 or later. For a repository-local toolchain first run
`export PATH="$PWD/.go/bin:$PATH"`. The commands below write outside the
repository. Keep the same Go version, hardware, command counts and seeds for
comparisons. Run each block in the same shell.

```bash
export GOMAXPROCS=1
out="$(mktemp -d)"
echo "$out"
go version
go test ./internal/book -run '^$' -bench '^BenchmarkBook$' -benchmem -benchtime=32768x -count=5 -cpu=1 > "$out/b1.txt"
go test ./internal/book -run '^$' -bench '^BenchmarkScale$' -benchmem -benchtime=262144x -count=5 -cpu=1 > "$out/b2.txt"
go test ./internal/book -run '^$' -bench '^BenchmarkMixed$' -benchmem -benchtime=524288x -count=5 -cpu=1 > "$out/b3.txt"
BOOK_LATENCY=1 go test ./internal/book -run '^TestTailLatency$' -v -cpu=1 -count=3 > "$out/b4.txt"
cat "$out"/b{1,2,3,4}.txt
```

The B4 test is opt-in. The default test suite exercises the trace and
percentile calculation without requiring any machine-specific timing.
For B5, compile once to keep compiler activity out of the GC trace.

```bash
go test -c -o "$out/book.test" ./internal/book
args=(-test.run='^$' -test.bench='^BenchmarkMixed$' -test.cpu=1 -test.benchtime=8388608x)
"$out/book.test" "${args[@]}" -test.cpuprofile="$out/cpu.pprof" > "$out/cpu-run.txt"
"$out/book.test" "${args[@]}" -test.memprofile="$out/mem.pprof" > "$out/mem-run.txt"
GODEBUG=gctrace=1 "$out/book.test" "${args[@]}" > "$out/gc-run.txt" 2> "$out/gc.log"
go tool pprof -top -nodecount=15 "$out/book.test" "$out/cpu.pprof" > "$out/cpu.txt"
go tool pprof -top -cum -focus=replayMixed "$out/book.test" "$out/cpu.pprof" > "$out/cumulative.txt"
go tool pprof -top -alloc_space -focus=replayMixed "$out/book.test" "$out/mem.pprof" > "$out/alloc.txt"
go tool pprof -top -alloc_objects -focus=replayMixed "$out/book.test" "$out/mem.pprof" > "$out/objects.txt"
go tool pprof -alloc_space -focus=replayMixed -list='OrderBook.*Submit' "$out/book.test" "$out/mem.pprof" > "$out/submit.txt"
cat "$out"/{cpu,cumulative,alloc,objects,submit}.txt
awk '/^gc / && !/forced/ {split($5,a,"+"); sum+=a[1]+a[3]; if(a[1]+a[3]>m)m=a[1]+a[3];n++} END {print n,sum,m}' "$out/gc.log"
```

The last line reads the Go 1.22 GC trace format. It reports non-forced
collections, total stop-the-world time in ms and the largest combined stop
time for one collection in ms. The first and third clock terms are pauses.
The middle term includes concurrent work.

## Measurements · 2026-12-29

Base commit `137ded9`. Go 1.22.12, Debian 13, Linux 6.18.64 amd64,
AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=1, default GC settings.
The cloud worker had no CPU affinity pinning. Each B1–B3 cell is the median
of five runs. Ranges show the minimum and maximum run means. B1 and B2 rates
use the reciprocal of the displayed median. B3 uses the reported commands/s.
The timed loops include result checks. Input generation, initial seeding
and resets happen outside the timed intervals.

### B1 · Single operations

Each run uses 32,768 calls in batches of 1,024. Rest and cancel share a
price with another order. MarketOne consumes a single maker and keeps
the level. SweepFive empties five levels per order. Depth5 reads five
levels per side out of 100.

| Call | ns/op | Range (ns) | Calls/s | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|
| RestSamePrice | 242.5 | 201.6–344.7 | 4,123,711 | 178 | 1 |
| CancelSamePrice | 61.39 | 55.65–103.4 | 16,289,298 | 0 | 0 |
| MarketOne | 211.7 | 159.5–314.2 | 4,723,666 | 84 | 1 |
| SweepFive | 2,936 | 2,610–4,204 | 340,599 | 486 | 4 |
| Depth5 | 673.9 | 462.6–2,938 | 1,483,900 | 720 | 8 |

### B2 · Scaling with active orders and price levels

Seed 42, 262,144 cycles per run, fresh book every 32,768 cycles.
One cycle includes both Cancel and Submit. Initial IDs and replacement
IDs are consecutive. Each live slot has one bid at price 1 + slot modulo
the number of levels.

| Active orders | Levels | ns/cycle | Range (ns) | Cycles/s | B/cycle | allocs/cycle |
|---:|---:|---:|---:|---:|---:|---:|
| 1,024 | 64 | 498.4 | 343.7–747.1 | 2,006,421 | 94 | 1 |
| 8,192 | 64 | 513.4 | 391.3–599.8 | 1,947,799 | 84 | 1 |
| 65,536 | 64 | 917.7 | 630.6–1,347 | 1,089,681 | 53 | 1 |
| 8,192 | 8 | 469.2 | 397.7–531.4 | 2,131,287 | 84 | 1 |
| 8,192 | 1,024 | 585.6 | 525.0–977.6 | 1,707,650 | 84 | 1 |
| 8,192 | 8,192 | 1,895 | 1,639–2,248 | 527,704 | 164 | 3 |

At 8,192 orders the single-order levels took 3.24× the median cycle
time of the 1,024-level case. Emptying a level invokes tree deletion
and recreating it allocates a price level and a tree node. Tree size also
changes between these rows. The active-order sweep includes changes in map
capacity and growth thresholds. B/cycle excludes seed allocations and
measures allocation traffic during replacement, so it cannot quantify
resident memory or isolate the complexity of Cancel.

### B3 · Mixed operations

Seed 2026, 524,288 commands per run. Each of the 16 fresh books replays
the same 32,768 commands. Every block contains 50% passive limits, 25%
market orders and 25% cancellations. Each market order fills exactly one
maker. At the end of a replay 256 orders are active and 24,832 IDs are
reserved. The benchmark bounds history at this point.

| Run | ns/command | Commands/s | B/command | allocs/command |
|---|---:|---:|---:|---:|
| 1 | 327.2 | 3,056,028 | 72 | 1 |
| 2 | 522.6 | 1,913,575 | 72 | 1 |
| 3 | 361.3 | 2,767,597 | 72 | 1 |
| 4 | 355.3 | 2,814,154 | 72 | 1 |
| 5 | 292.1 | 3,423,945 | 72 | 1 |
| **Median** | **355.3** | **2,814,154** | **72** | **1** |

This is a synthetic, closed-loop workload. It excludes multi-fill sweeps,
partial fills, failed cancels, burst arrivals, and long-running ID growth.
Go reports integer averages for allocations. Individual calls can allocate
zero or several objects.

### B4 · Per-call latency

One untimed warm-up replay, then eight fresh books per run. Sort the
durations and take the sample at one-based rank ceil(p × count). The
table shows the median of each percentile across three runs, in nanoseconds.
The overall row uses all call samples within each run. Clock readings are
a separate back-to-back Now/Since control and remain included in the timings.

| Calls | Samples/run | p50 | p95 | p99 | p99.9 |
|---|---:|---:|---:|---:|---:|
| All | 262,144 | 190 | 431 | 1,092 | 18,107 |
| Limit | 131,072 | 231 | 490 | 1,953 | 22,895 |
| Market | 65,536 | 201 | 441 | 1,783 | 21,312 |
| Cancel | 65,536 | 70 | 181 | 290 | 2,364 |
| Clock control | 32,768 | 21 | 30 | 31 | 40 |

Overall p99 values were 901, 1,092 and 2,323 ns. The p99.9 values were
17,807, 18,107 and 21,312 ns. The per-call measurements include pauses
during the call. With no requests arriving while the caller is blocked,
they exclude the waiting time that a queued service could accumulate.

### B5 · CPU, allocations and GC

Each profile used 8,388,608 timed commands. Profilers observe the whole
process, including setup and benchmark calibration. The replayMixed filter
selects stacks containing the replay function. Percentages below use the
full profile as their denominator.

- **CPU.** The 3.12 s recording contained 2.94 s of CPU samples. Replay
  accounted for 94.22%. Within replay, Submit had 7.82% self time and
  82.31% cumulative time. runtime.mallocgc had 21.77% cumulative time
  and runtime.mapassign_fast64 had 21.09%. Cumulative stacks overlap.
- **Allocations.** The sampled profile estimated 622.99 MiB allocated
  across the process, including 604.43 MiB under replay. The table uses
  distinct allocation sites. The FIFO node accounts for 43.62% of sampled
  object count across the process. These estimates describe cumulative
  allocations over many books, with no implication of equivalent live heap.
- **GC.** The separate trace contained 135 automatic and 3 forced cycles.
  The automatic cycles had about 4.576 ms of combined stop time and a
  largest combined stop of 0.773 ms for one cycle. Attribution of a B4
  outlier would require time-correlated measurements in the same run.

| Replay allocation site | Estimated MiB |
|---|---:|
| Accepted-ID map insertion | 213.91 |
| FIFO order node | 200.51 |
| New price level | 79.00 |
| Trade slice growth | 62.00 |
| Price index node | 46.50 |
| Active-ID map insertion | 2.50 |

The accepted-ID map and FIFO nodes account for about 69% of allocation
bytes under replay. Future experiments on these sites must preserve ID
uniqueness for the lifetime of the book and FIFO order. Re-run the same
workloads on a stable host before drawing conclusions about small changes.
