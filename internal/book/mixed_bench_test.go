package book

import (
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/PinsterpanKin/demof-matching-engine/internal/model"
)

func seededBook(tb testing.TB, initial []model.OrderRequest) *OrderBook {
	tb.Helper()
	ob := NewOrderBook("X")
	for _, req := range initial {
		result, err := ob.Submit(req)
		if err != nil || !result.Resting || result.Remaining != req.Quantity {
			tb.Fatalf("seed %d: %+v, %v", req.ID, result, err)
		}
	}
	return ob
}

type mixedCommand struct {
	req      model.OrderRequest
	cancelID uint64
	want     model.Trade // one expected fill for a market order
}

// Generate the trace without consulting OrderBook. Each side's slice is in
// arrival order, so strict price comparisons keep the oldest maker at a tie.
func mixedTrace() ([]model.OrderRequest, []mixedCommand) {
	rng := rand.New(rand.NewSource(2026))
	var id uint64
	var bids, asks []model.OrderRequest
	addLimit := func(side model.Side) model.OrderRequest {
		id++
		price := int64(rng.Intn(32))
		if side == model.Buy {
			req := order(id, side, 100-price, 1)
			bids = append(bids, req)
			return req
		}
		req := order(id, side, 101+price, 1)
		asks = append(asks, req)
		return req
	}
	initial := make([]model.OrderRequest, 0, 256)
	for i := 0; i < 128; i++ {
		initial = append(initial, addLimit(model.Buy), addLimit(model.Sell))
	}

	// Eight copies of each action per block. A side can lose at most
	// 16 orders before replenishment, so every market and cancel succeeds.
	type action struct {
		side model.Side
		kind string
	}
	var block []action
	for _, side := range []model.Side{model.Buy, model.Sell} {
		for i := 0; i < 8; i++ {
			block = append(block, action{side, "limit"}, action{side, "limit"},
				action{side, "market"}, action{side, "cancel"})
		}
	}
	trace := make([]mixedCommand, 0, replaySize)
	for len(trace) < replaySize {
		rng.Shuffle(len(block), func(i, j int) { block[i], block[j] = block[j], block[i] })
		for _, a := range block {
			own, opposite := &bids, &asks
			if a.side == model.Sell {
				own, opposite = opposite, own
			}
			var cmd mixedCommand
			switch a.kind {
			case "limit":
				cmd.req = addLimit(a.side)
			case "cancel":
				i := rng.Intn(len(*own))
				cmd.cancelID = (*own)[i].ID
				*own = slices.Delete(*own, i, i+1)
			case "market":
				id++
				cmd.req = order(id, a.side, 0, 1)
				best := 0
				for i, candidate := range *opposite {
					price := (*opposite)[best].Price
					if a.side == model.Buy && candidate.Price < price ||
						a.side == model.Sell && candidate.Price > price {
						best = i
					}
				}
				maker := (*opposite)[best]
				cmd.want = model.Trade{MakerOrderID: maker.ID, TakerOrderID: id, Price: maker.Price, Quantity: 1}
				*opposite = slices.Delete(*opposite, best, best+1)
			}
			trace = append(trace, cmd)
		}
	}
	return initial, trace
}

// Passing nil disables per-call timing for throughput and profiling.
func replayMixed(tb testing.TB, ob *OrderBook, trace []mixedCommand, samples *latencySamples) {
	tb.Helper()
	for i := range trace {
		cmd := &trace[i]
		var start time.Time
		if cmd.cancelID != 0 {
			if samples != nil {
				start = time.Now()
			}
			ok := ob.Cancel(cmd.cancelID)
			if samples != nil {
				samples.cancel = append(samples.cancel, time.Since(start))
			}
			if !ok {
				tb.Fatalf("step %d: inactive cancel target %d", i, cmd.cancelID)
			}
			continue
		}
		if samples != nil {
			start = time.Now()
		}
		result, err := ob.Submit(cmd.req)
		if samples != nil {
			elapsed := time.Since(start)
			if cmd.req.Type == model.Market {
				samples.market = append(samples.market, elapsed)
			} else {
				samples.limit = append(samples.limit, elapsed)
			}
		}
		if err != nil {
			tb.Fatalf("step %d: %v", i, err)
		}
		if cmd.req.Type == model.Limit {
			if !result.Resting || result.Remaining != 1 || len(result.Trades) != 0 {
				tb.Fatalf("step %d: expected resting limit, got %+v", i, result)
			}
		} else if result.Resting || result.Remaining != 0 || len(result.Trades) != 1 || result.Trades[0] != cmd.want {
			tb.Fatalf("step %d: expected %+v, got %+v", i, cmd.want, result)
		}
	}
}

func BenchmarkMixed(b *testing.B) {
	b.ReportAllocs()
	b.StopTimer()
	initial, trace := mixedTrace()
	b.ResetTimer()
	for done := 0; done < b.N; {
		ob := seededBook(b, initial)
		n := min(len(trace), b.N-done)
		b.StartTimer()
		replayMixed(b, ob, trace[:n], nil)
		b.StopTimer()
		done += n
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "commands/s")
}

func TestMixedTrace(t *testing.T) {
	initial, trace := mixedTrace()
	if len(trace) != replaySize {
		t.Fatalf("got %d commands", len(trace))
	}
	for i := 0; i < len(trace); i += 64 {
		var limits, markets, cancels int
		for _, cmd := range trace[i : i+64] {
			switch {
			case cmd.cancelID != 0:
				cancels++
			case cmd.req.Type == model.Market:
				markets++
			case cmd.req.Type == model.Limit:
				limits++
			}
		}
		if limits != 32 || markets != 16 || cancels != 16 {
			t.Fatalf("block %d: %d limits, %d markets, %d cancels", i/64, limits, markets, cancels)
		}
	}
	ob := seededBook(t, initial)
	replayMixed(t, ob, trace, nil)
	if len(ob.active) != len(initial) || len(ob.accepted) != len(initial)+3*len(trace)/4 {
		t.Fatal("unexpected final active or accepted count")
	}
}
