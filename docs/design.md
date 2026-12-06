# High-Performance Limit Order Book & Matching Engine — Design Doc

## 1. Overview & Goals
This project implements a low-latency, deterministic **Limit Order Book (LOB)** and matching engine in Go. It is designed to separate the **Hot Path** (pure in-memory, lock-free order matching) from the **Cold Path** (asynchronous WAL persistence, market data broadcasting, and DB storage).

### Core Design Goals
* **Correctness & Determinism**: Strict Price-Time Priority (FIFO); zero floating-point precision errors; identical input event streams always produce identical order book states.
* **Low Latency & High Throughput**: $O(1)$ order cancellation, $O(\log P)$ price level lookup/insertion ($P$ = active price levels), and zero lock contention on the matching hot path.
* **Fault Tolerance**: Event Sourcing via Write-Ahead Logging (WAL) for deterministic crash recovery.
* **Observability**: Built-in Go benchmarks and `pprof` profiling targets to measure throughput (orders/sec), memory allocations (`allocs/op`), and tail latency (p50/p95/p99).

---

## 2. System Architecture

```text
[Client] ──HTTP/gRPC──▶ [Gateway: Validation / Rate Limit / Sequence ID]
                               │
                     (Go Buffered Channel)
                               ▼
       ┌───────────────────────────────────────────────┐
       │   Matching Engine (1 Goroutine per Symbol)    │ ◀── Hot Path (In-Memory, Lock-Free)
       │   Bids (Desc)  <── Match ──>  Asks (Asc)      │
       └───────────────┬───────────────┬───────────────┘
                       │ (Async)       │ (Async)
                       ▼               ▼
             [WAL Event Log]    [WebSocket Market Data]  ◀── Cold Path (Async I/O)
                       │
                       ▼
       [MySQL (Trades) + Redis (L2 Snapshot / Ticker)]