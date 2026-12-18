# Matching Engine Prototype v0.1 Specification

## Scope

One in-memory OrderBook per symbol. Callers serialize all operations, including depth reads. Use synchronous Go calls. HTTP, gRPC, channel-based ingress, persistence, and market data publishing belong to later phases.

## Public interface

```go
func NewOrderBook(symbol string) *OrderBook
func (ob *OrderBook) Submit(req model.OrderRequest) (MatchResult, error)
func (ob *OrderBook) Cancel(orderID uint64) bool
func (ob *OrderBook) Depth(maxLevels int) (DepthSnapshot, error)
```

Construct a book with a nonempty symbol and use it by pointer. OrderRequest contains ID (uint64), Symbol (string), Side and Type (existing model enums), and Price and Quantity (int64). Prices use integer ticks and quantities use integer units. The book initializes RemainingQuantity from Quantity and owns all resting orders. Arrival order is defined by serialized Submit calls.

Trade contains MakerOrderID and TakerOrderID (uint64), Price and Quantity (int64). MatchResult contains Trades ([]model.Trade in execution order), Remaining (int64 unfilled units), and Resting (bool). DepthSnapshot contains Bids and Asks as slices of value records with Price, TotalVolume, and OrderCount. Returned slices are caller-owned.

## Behavior

- Reject zero IDs, empty or mismatched symbols, invalid side or type, nonpositive quantity, nonpositive limit price, and nonzero market price. Errors leave the book and accepted-ID history unchanged.
- Reject every previously accepted ID for the lifetime of this book, including terminal orders. Rejected requests do not reserve IDs. Accepted-ID history grows with accepted requests.
- Match the best opposing price first and then the oldest order at that price. A buy limit crosses when the ask is at most its limit. A sell limit crosses when the bid is at least its limit. Execute at the resting maker price for the smaller of the two remaining quantities.
- Reduce maker and taker remaining quantities and maker level volume by the fill as applicable. A partial maker keeps its FIFO position. Remove a fully filled maker from its FIFO and active-ID map. Delete empty levels from the price index.
- Append a limit remainder to its own price-level tail. Market orders sweep available opposite liquidity and terminate after the last fill or when the opposite side empties. Report any unfilled units with Resting=false. No liquidity is a valid result.
- Check potential level-volume overflow before mutation using Quantity > MaxInt64 - TotalVolume. An existing same-side level at the incoming limit cannot cross an opposing level in an uncrossed book, so its whole quantity would rest. A new level starts at zero and its remainder fits in int64. No pre-matching scan is required.
- Cancel returns true when it removes an active resting order and subtracts its remaining volume. Unknown and terminal IDs return false. Delete the level if the last order leaves.
- Depth returns up to maxLevels per side, best first. Zero returns an empty snapshot and negative depth returns an error. Snapshot mutations by the caller cannot change the book.

## Data structures and invariants

Use a red-black tree per side for price levels, a doubly linked FIFO per level, and a map from active IDs to their FIFO nodes. Keep the tree implementation private to book. Map lookup is average O(1) and unlinking is O(1). Removing an empty level adds O(log P), where P is the number of price levels on that side.

After every operation, indexed levels are nonempty. Their counts and volumes agree with their linked nodes. Every active ID points to exactly one resting node with positive remaining quantity. Best bid is strictly below best ask when both sides exist. For an accepted order, submitted quantity equals filled quantity plus unfilled quantity.

## Acceptance tests

| Area | Minimum evidence |
|---|---|
| FIFO structure | Append and unlink head, middle, tail and sole node. Check forward and backward links, endpoints, count and volume. |
| Price index | Verify lookup, insertion, deletion and best-first traversal on both sides. |
| Price-time and maker price | Seed sell orders #11 for 3 at 101, #12 for 4 at 101, #13 for 2 at 102 and #14 for 8 at 103. Buy #200 for 10 at 102. Assert maker IDs and ordered fills 3 at 101, 4 at 101 and 2 at 102. Assert 1 rests at bid 102 and ask 103 remains. Include a mirrored sell case. |
| Partial maker | Buy 5 in the same setup. Assert #12 keeps its position with 2 remaining and fills first on the next crossing order at 101. |
| Market | Test empty book, exact fill and insufficient liquidity across levels. Assert remainder and absence from the active index. |
| Cancel | Test partial maker cancellation, last-order cleanup, repeat cancellation and unknown IDs. |
| Validation | Cover each malformed field, ID reuse after fill and cancellation, and level overflow. Assert unchanged state after errors and successful reuse of an ID from a rejected request. |
| Depth | Test ordering, limits per side, zero and negative limits, and independence of old snapshots from later updates and caller mutation. |
| Mixed sequence | Check all structural invariants and quantity conservation after each command in a fixed-seed sequence. |

Run formatting checks, `go build ./...`, `go vet ./...`, `go test -count=1 ./...`, and `go test -race -count=1 ./...` against the implementation. Confirm the book package executes real tests. Benchmarks are a later milestone.
