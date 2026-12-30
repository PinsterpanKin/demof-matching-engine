# Go Matching Engine

**v0.1 prototype** · A deterministic, in-memory matching engine written in Go,
featuring a price-time priority limit order book with support for limit orders,
market orders, cancellations, and depth queries.

The engine matches limit and market orders by price and arrival order. Each
book handles one symbol. Given the same sequence of calls, it produces the
same fills and book state. This prototype focuses on matching correctness and
the cost of processing orders in memory.

[Matching rules](docs/specification-v0.1.md) · [Benchmark report](docs/benchmarks-v0.1.md) · [Matching core](internal/book/orderbook.go)

## Run a trade

Use Go 1.22 or later. Run the following command from the repository root
to see each fill and the resulting order book.

```bash
go test -v -count=1 -run '^TestSweep$/^buy$' ./internal/book
```

In this example, order **#200** buys 10 units with a limit of 102 ticks.
The book already contains four sell orders. Maker #13 arrived first, but
#11 and #12 offer a better price. At 101, #11 has priority over #12.

| Fill | Resting sell order | Price (ticks) | Units filled | Buy quantity left |
|---:|---:|---:|---:|---:|
| 1 | #11 | 101 | 3 | 7 |
| 2 | #12 | 101 | 4 | 3 |
| 3 | #13 | 102 | 2 | 1 |

The next seller, #14, asks 103. The buyer's limit stops the sweep, leaving
**1 unit bid at 102** and **8 units offered at 103**. The
[executable example](internal/book/orderbook_test.go) checks the trades
and both sides of the book. It also covers the mirrored sell case.

## Implemented in v0.1

Create a book with `book.NewOrderBook(symbol)` and serialize all calls on
that book, including reads. The caller controls arrival order. Prices use
integer ticks and quantities use integer units.

| Operation | Behavior |
|---|---|
| `Submit(req)` with a limit | Match at the resting order's price up to the limit. Queue any remainder at the submitted price. |
| `Submit(req)` with a market order | Set the order type to `model.Market` and the price to zero. Sweep available liquidity and return any unfilled quantity with `Resting=false`. |
| `Cancel(id)` | Remove the remaining quantity of an active order. Return `false` for unknown or completed orders. |
| `Depth(k)` | Return up to k price levels per side, best first, with total volume and order count. Callers own the snapshot. |

A successful submission returns ordered trades, remaining quantity and
resting status. Partial fills preserve the maker's queue position. Invalid
requests, duplicate IDs and price-level volume overflow are rejected before
the book changes. Each accepted ID stays reserved for the book's lifetime,
so ID history grows even when the active order count stays constant.

### Data structures

- Each side uses a [left-leaning red-black tree](internal/book/price_index.go).
  With P active prices on that side, price lookup, insertion and deletion
  take O(log P).
- Each price level holds a [doubly linked FIFO queue](internal/book/price_level.go).
  A map from active IDs to queue nodes gives average O(1) lookup and O(1)
  unlinking. Removing the final order at a price also deletes the tree node.

The entry point for v0.1 is the Go package in `internal/book`. State lives
in memory and ends with the process. The [architecture design](docs/design.md)
also describes future work on network access, durable replay and market data
publishing. The server entry point is a placeholder.

## Verify correctness

```bash
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

The tests cover **99.4% of statements in `internal/book`** (161 of 162).
Run `go test -count=1 -cover ./internal/book` to reproduce this result.

The race detector requires a supported platform, cgo and a C compiler.
The suite covers empty and partially filled books, market orders with
insufficient liquidity, cancellation, invalid requests, overflow and
snapshot independence. It checks tree balance and FIFO links after mutations.

Two complementary tests exercise mixed traffic.

- `TestMixed` checks the book after each of 3,000 seeded commands, including
  price priority, quantity conservation and consistency of the active index.
- `TestMixedTrace` replays 32,768 commands against fills predicted by
  independent FIFO lists and checks the final active and accepted ID counts.

## Reproduce the performance baseline

The mixed workload starts with 128 orders on each side. It uses 50% passive
limit orders, 25% market orders and 25% successful cancellations. Each market
order fills one unit against one maker. A command is one submission or
cancellation. A fresh book starts every 32,768 commands.

```bash
go test ./internal/book -run '^$' -bench '^BenchmarkMixed$' -benchmem -benchtime=524288x -count=5 -cpu=1
BOOK_LATENCY=1 go test ./internal/book -run '^TestTailLatency$' -v -count=3 -cpu=1
```

| Metric | Recorded baseline | Measurement |
|---|---:|---|
| Mixed throughput | 2.81 million commands/s | Median of five runs, 1.91–3.42 million commands/s |
| Allocated bytes | 72 B/command | Timed mixed replay including result checks |
| p99 call latency | 1.092 µs | Median of three run percentiles, 0.901–2.323 µs |
| p99.9 call latency | 18.107 µs | Median of three run percentiles |

Recorded with Go 1.22.12 on Linux amd64, AMD EPYC 9V74, GOMAXPROCS=1.
Throughput and latency use separate runs. Latency measures synchronous
calls in a closed loop, excluding queueing and network time. The
[full report](docs/benchmarks-v0.1.md) includes individual operations,
scaling by order count and price levels, CPU profiles, allocations and GC.
