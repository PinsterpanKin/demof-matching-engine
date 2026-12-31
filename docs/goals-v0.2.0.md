# v0.2.0 goals · Matching core performance

Reduce heap allocation and tail latency in the single-writer Go matching
engine while preserving the [v0.1 matching rules](specification-v0.1.md).

## Priorities

The [v0.1.0 benchmark report](benchmarks-v0.1.md) attributes about 69% of
mixed replay allocation bytes to accepted order IDs and FIFO nodes. Start
with those two sites and measure each change separately.

1. **Order ID history.** Add a long-running workload with a stable active
   order count. Measure retained heap as accepted IDs accumulate and test
   capacity sizing. Keep duplicate detection exact for the book's lifetime.
2. **Order nodes.** Evaluate bounded reuse after fills and cancellations.
   Check that reused nodes have clean links and preserve FIFO priority.
3. **Results and depth.** Test allocation strategies for multi-fill trades
   and depth snapshots. Previously returned data must remain independent
   of later book updates.

## Acceptance criteria

- Replay identical inputs on both versions and compare trades, remaining
  quantities, cancellation results and depth. Pass build, vet, unit and race
  checks, with regression tests for any changes to object lifetimes.
- Repeat B1–B5 against tag `v0.1.0` on the same host and Go toolchain.
  Report throughput, ns/op, B/op, allocs/op, p99, p99.9, GC activity and
  run-to-run variation. Track retained heap separately from allocated bytes.
- Demonstrate a repeatable reduction in mixed-workload B/op or tail latency.
  Investigate any throughput, memory or latency regression before merging.
  Publish the comparison and trade-offs for independent review.

Networking, persistence and multi-symbol scheduling remain future work.
