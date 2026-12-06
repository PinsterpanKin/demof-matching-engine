# Go Matching Engine

A high-performance, deterministic **Limit Order Book (LOB)** and matching engine written in Go, designed around strict Price-Time Priority (FIFO), lock-free single-goroutine matching per symbol, and Event Sourcing (WAL) crash recovery.

## Architecture

```text
Client ──▶ HTTP/WS Gateway ──▶ Buffered Channel ──▶ Matching Core (1 Goroutine / Symbol)
                                                            │
                                        ┌───────────────────┴───────────────────┐
                                        ▼                                       ▼
                                  WAL Event Log                       WebSocket Market Data
                                        │
                                        ▼
                            MySQL (Trades) + Redis (Snapshots)