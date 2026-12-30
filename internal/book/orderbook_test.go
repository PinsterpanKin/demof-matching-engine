package book

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/PinsterpanKin/demof-matching-engine/internal/model"
)

func order(id uint64, s model.Side, p, q int64) model.OrderRequest {
	r := model.OrderRequest{ID: id, Symbol: "X", Side: s, Type: model.Limit, Price: p, Quantity: q}
	if p == 0 {
		r.Type = model.Market
	}
	return r
}

func submit(t *testing.T, b *OrderBook, r model.OrderRequest) MatchResult {
	t.Helper()
	got, err := b.Submit(r)
	if err != nil {
		t.Fatalf("%+v: %v", r, err)
	}
	left := r.Quantity
	for _, f := range got.Trades {
		if f.TakerOrderID != r.ID || f.Quantity <= 0 || f.Quantity > left {
			t.Fatalf("invalid fill %+v", f)
		}
		left -= f.Quantity
	}
	n := b.active[r.ID]
	if left != got.Remaining || got.Resting != (left > 0 && r.Type == model.Limit) || got.Resting != (n != nil) || n != nil && n.remaining != left {
		t.Fatalf("unbalanced %+v: %+v", r, got)
	}
	return got
}

func depth(t *testing.T, b *OrderBook, k int) DepthSnapshot {
	t.Helper()
	d, err := b.Depth(k)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSweep(t *testing.T) {
	for _, c := range []struct {
		name         string
		maker, taker model.Side
		step         int64
	}{
		{"buy", model.Sell, model.Buy, 1}, {"sell", model.Buy, model.Sell, -1},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewOrderBook("X")
			p := 101 + c.step
			for _, r := range []model.OrderRequest{
				order(13, c.maker, p, 2),
				order(11, c.maker, 101, 3),
				order(12, c.maker, 101, 4),
				order(14, c.maker, p+c.step, 8),
			} {
				submit(t, b, r)
			}
			got := submit(t, b, order(200, c.taker, p, 10))
			logMatchResult(t, got)
			snapshot := depth(t, b, 5)
			logOrderBook(t, snapshot)

			want := MatchResult{[]model.Trade{
				{MakerOrderID: 11, TakerOrderID: 200, Price: 101, Quantity: 3},
				{MakerOrderID: 12, TakerOrderID: 200, Price: 101, Quantity: 4},
				{MakerOrderID: 13, TakerOrderID: 200, Price: p, Quantity: 2},
			}, 1, true}
			if !reflect.DeepEqual(got, want) {
				t.Fatal(got)
			}
			d := DepthSnapshot{[]DepthLevel{{p, 1, 1}}, []DepthLevel{{p + c.step, 8, 1}}}
			if c.taker == model.Sell {
				d.Bids, d.Asks = d.Asks, d.Bids
			}
			if !reflect.DeepEqual(snapshot, d) {
				t.Fatal(snapshot)
			}
		})
	}
}

func TestMarket(t *testing.T) {
	for _, c := range []struct {
		name      string
		qty, left int64
		fills     int
	}{
		{"empty", 4, 4, 0}, {"exact", 5, 0, 2}, {"short", 8, 3, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewOrderBook("X")
			if c.fills > 0 {
				submit(t, b, order(1, model.Sell, 102, 3))
				submit(t, b, order(2, model.Sell, 101, 2))
			}
			got := submit(t, b, order(3, model.Buy, 0, c.qty))
			if got.Remaining != c.left || len(got.Trades) != c.fills || len(b.active) != 0 || b.asks.best() != nil || b.Cancel(3) {
				t.Fatal(got)
			}
			if c.fills > 0 && (got.Trades[0].MakerOrderID != 2 || got.Trades[1].MakerOrderID != 1) {
				t.Fatal(got)
			}
		})
	}
}

func TestPartialAndCancel(t *testing.T) {
	b := NewOrderBook("X")
	for _, r := range []model.OrderRequest{
		order(11, model.Sell, 101, 3),
		order(12, model.Sell, 101, 4),
		order(13, model.Sell, 102, 2),
		order(14, model.Sell, 103, 8),
		order(15, model.Sell, 101, 1),
	} {
		submit(t, b, r)
	}
	submit(t, b, order(200, model.Buy, 102, 5))
	if b.active[12].remaining != 2 || b.Cancel(11) {
		t.Fatal("partial maker")
	}
	got := submit(t, b, order(201, model.Buy, 101, 1))
	if len(got.Trades) != 1 || got.Trades[0].MakerOrderID != 12 || got.Trades[0].Price != 101 {
		t.Fatal(got)
	}
	if !b.Cancel(12) || b.Cancel(12) || b.Cancel(999) || depth(t, b, 1).Asks[0] != (DepthLevel{101, 1, 1}) {
		t.Fatal("cancel")
	}
	if !b.Cancel(15) || b.asks.lookup(101) != nil {
		t.Fatal("empty level")
	}
}

func TestDepth(t *testing.T) {
	b := NewOrderBook("X")
	for _, r := range []model.OrderRequest{
		order(1, model.Buy, 90, 2),
		order(2, model.Buy, 91, 3),
		order(3, model.Sell, 102, 4),
		order(4, model.Sell, 101, 5),
	} {
		submit(t, b, r)
	}
	if _, err := b.Depth(-1); err == nil {
		t.Fatal("negative depth")
	}
	if d := depth(t, b, 0); len(d.Bids)+len(d.Asks) != 0 {
		t.Fatal(d)
	}
	old := depth(t, b, math.MaxInt)
	if !reflect.DeepEqual(old, DepthSnapshot{[]DepthLevel{{91, 3, 1}, {90, 2, 1}}, []DepthLevel{{101, 5, 1}, {102, 4, 1}}}) {
		t.Fatal(old)
	}
	d := depth(t, b, 1)
	if len(d.Bids) != 1 || len(d.Asks) != 1 || d.Bids[0] != old.Bids[0] || d.Asks[0] != old.Asks[0] {
		t.Fatal(d)
	}
	d.Bids[0].Price = 0
	d.Asks[0].TotalVolume = 0
	if !reflect.DeepEqual(old, depth(t, b, 2)) {
		t.Fatal("caller mutation")
	}
	b.Cancel(2)
	submit(t, b, order(5, model.Sell, 101, 1))
	if old.Bids[0].Price != 91 || old.Asks[0].TotalVolume != 5 {
		t.Fatal("snapshot changed")
	}
}

func TestReject(t *testing.T) {
	b := NewOrderBook("X")
	submit(t, b, order(1, model.Buy, 90, math.MaxInt64))
	submit(t, b, order(2, model.Sell, 100, 1))
	b.Cancel(2)
	submit(t, b, order(3, model.Sell, 100, 1))
	submit(t, b, order(4, model.Buy, 100, 1))
	submit(t, b, order(5, model.Buy, 0, 1))
	for _, edit := range []func(*model.OrderRequest){
		func(r *model.OrderRequest) { r.ID = 0 },
		func(r *model.OrderRequest) { r.Symbol = "" },
		func(r *model.OrderRequest) { r.Symbol = "Y" },
		func(r *model.OrderRequest) { r.Side = 3 },
		func(r *model.OrderRequest) { r.Type = 0 },
		func(r *model.OrderRequest) { r.Quantity = 0 },
		func(r *model.OrderRequest) { r.Quantity = -1 },
		func(r *model.OrderRequest) { r.Price = 0 },
		func(r *model.OrderRequest) { r.Price = -1 },
		func(r *model.OrderRequest) { r.Type = model.Market },
		func(r *model.OrderRequest) { r.Price = 90 },
		func(r *model.OrderRequest) { r.ID = 1 },
		func(r *model.OrderRequest) { r.ID = 2 },
		func(r *model.OrderRequest) { r.ID = 3 },
		func(r *model.OrderRequest) { r.ID = 4 },
		func(r *model.OrderRequest) { r.ID = 5 },
	} {
		r := order(6, model.Buy, 91, 1)
		edit(&r)
		before := depth(t, b, 10)
		if _, err := b.Submit(r); err == nil || !reflect.DeepEqual(before, depth(t, b, 10)) ||
			len(b.accepted) != 5 || len(b.active) != 1 || b.active[1].remaining != math.MaxInt64 {
			t.Fatalf("rejection %+v", r)
		}
	}
	submit(t, b, order(6, model.Buy, 91, 1))
}

func TestMixed(t *testing.T) {
	rng := rand.New(rand.NewSource(1234))
	b := NewOrderBook("X")
	// Track open quantities independently from the book using reported fills.
	open := make(map[uint64]model.OrderRequest)
	for id := uint64(1); id <= 3000; id++ {
		if id > 1 && rng.Intn(5) == 0 {
			target := id - 1 - uint64(rng.Intn(min(int(id)-1, 30)))
			_, ok := open[target]
			if b.Cancel(target) != ok {
				t.Fatalf("step %d cancel %d", id, target)
			}
			delete(open, target)
		} else {
			side, p := model.Buy, int64(80+rng.Intn(25))
			if rng.Intn(2) == 0 {
				side = model.Sell
				p += 15
			}
			if rng.Intn(10) == 0 {
				p = 0
			}
			r := order(id, side, p, int64(1+rng.Intn(20)))
			got := submit(t, b, r)
			for _, f := range got.Trades {
				m := open[f.MakerOrderID]
				if m.Quantity < f.Quantity || m.Side == side || m.Price != f.Price ||
					p != 0 && (side == model.Buy && p < m.Price || side == model.Sell && p > m.Price) {
					t.Fatalf("step %d invalid trade %+v", id, f)
				}
				for _, other := range open {
					if other.Side == m.Side && (other.Price == m.Price && other.ID < m.ID ||
						m.Side == model.Buy && other.Price > m.Price ||
						m.Side == model.Sell && other.Price < m.Price) {
						t.Fatalf("step %d skipped maker %d", id, other.ID)
					}
				}
				m.Quantity -= f.Quantity
				if m.Quantity == 0 {
					delete(open, m.ID)
				} else {
					open[m.ID] = m
				}
			}
			if got.Resting {
				r.Quantity = got.Remaining
				open[id] = r
			}
		}
		checkBook(t, b, open, id)
	}
}

func checkBook(t *testing.T, b *OrderBook, open map[uint64]model.OrderRequest, step uint64) {
	t.Helper()
	bid, ask := b.bids.best(), b.asks.best()
	if bid != nil && ask != nil && bid.Price >= ask.Price {
		t.Fatalf("step %d crossed", step)
	}
	seen := 0
	for _, p := range []*priceIndex{&b.bids, &b.asks} {
		checkTree(t, p)
		for _, d := range p.depth(math.MaxInt) {
			l := p.lookup(d.Price)
			var prev *orderNode
			var volume int64
			count := 0
			for n := l.head; n != nil; n = n.next {
				r := open[n.id]
				_, accepted := b.accepted[n.id]
				if !accepted || n.level != l || n.prev != prev || prev != nil && prev.id >= n.id ||
					b.active[n.id] != n || n.remaining <= 0 ||
					r.Quantity != n.remaining || r.Price != l.Price || (r.Side == model.Buy) != p.bids {
					t.Fatalf("step %d invalid node %d", step, n.id)
				}
				count++
				volume += n.remaining
				prev = n
			}
			if count == 0 || count != d.OrderCount || prev != l.tail || volume != d.TotalVolume {
				t.Fatalf("step %d level %+v", step, d)
			}
			seen += count
		}
	}
	if seen != len(open) || seen != len(b.active) {
		t.Fatalf("step %d active count", step)
	}
}
