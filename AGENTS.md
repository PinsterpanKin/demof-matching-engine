# AGENTS.md

## Project Context
This repository implements a deterministic, in-memory trading matching engine in Go. Prototype v0.1 focuses on correctness, testability, and measurable matching-core performance—not production readiness or feature count.

## Required Reading
Before changing code, inspect `docs/design.md`, existing implementation, and tests. Treat design documentation as intent, not proof of implemented behavior. Explain material trade-offs and ask for human approval before changing locked architecture.

## Locked Architecture
- Use idiomatic Go and clear `internal/model` and `internal/book` boundaries.
- Represent prices as integer ticks and quantities as integer units; never use floating-point arithmetic for matching.
- Maintain ordered bid/ask price levels (best bid highest, best ask lowest), with FIFO doubly linked lists within each level.
- Maintain an active OrderID-to-node index. Unlinking a known node is O(1); deleting an empty price level can cost O(log P).
- Match orders through a single writer per symbol. Do not introduce locks or concurrent mutations into the v0.1 order book.
- Preserve price-time priority, deterministic event ordering, and maker-price execution.
- Prefer simple, correct structures; no naive full-book sorting or linear scans to locate arbitrary orders.

## v0.1 Scope
Implement in-memory limit orders, market orders, partial fills, cancellation, depth snapshots, and table-driven tests. Do not implement HTTP/gRPC, WAL, Redis, MySQL, WebSocket, or deployment unless explicitly approved. The current phase does not claim durable order acceptance.

## Behavioral Contracts to Specify Before Coding
- Define validation of side, type, symbol, positive tick prices for limit orders, positive quantities, and overflow handling.
- Define order ID uniqueness and whether IDs can be reused after terminal states.
- Define treatment of market orders with insufficient liquidity (unfilled remainder never rests).
- Define limit-order crossing, partial fills, remaining resting quantities, maker execution prices, and empty-level cleanup.
- Define ownership of input order values and immutable snapshots returned to callers.
- Do not use client timestamps as the sole source of FIFO priority.

## Development Workflow
Proceed in order: Repository Audit -> Specification -> Implementation -> Verification -> Benchmarking -> Independent Review -> Release. Record decisions and acceptance criteria before implementation. Keep changes small, reviewable, and restricted to the current phase. Do not rewrite working components without justification.

## Verification
- Run `gofmt`, `go vet ./...`, `go test ./...`, and `go test -race ./...` on the actual checked-out code.
- Cover price priority, FIFO, partial fills, market sweeping, cancellation, empty levels, invalid inputs, duplicate IDs, and invariants including quantity conservation.
- Never weaken or delete tests to manufacture a pass. Report unexecuted checks as unverified, not passing.

## Benchmarking
- Benchmark the matching core separately from API or network performance.
- Record Go version, OS, CPU, workload, order distribution, benchmark command, throughput, ns/op, B/op, allocs/op, and latency percentiles only when actually measured.
- Compare optimizations against a reproducible baseline; do not invent performance claims or imply production readiness.

## Human Approval and Repository Safety
- Human owns architecture and final acceptance. Ask before major design changes, dependency additions, destructive actions, merging, releasing, or deploying.
- Do not push commits or publish releases without explicit approval for that action.
- Do not access secrets or unrelated files.
- After each milestone, summarize changed files, rationale, tests actually run, remaining risks, and next decision.
