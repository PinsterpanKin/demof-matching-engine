package book

import (
	"errors"
	"math"

	"github.com/PinsterpanKin/demof-matching-engine/internal/model"
)

type MatchResult struct {
	Trades    []model.Trade
	Remaining int64
	Resting   bool
}

type DepthSnapshot struct {
	Bids, Asks []DepthLevel
}

type DepthLevel struct {
	Price, TotalVolume int64
	OrderCount         int
}

// OrderBook belongs to one symbol. Callers serialize all operations,
// including Depth, and must not copy the book.
type OrderBook struct {
	symbol     string
	bids, asks priceIndex
	active     map[uint64]*orderNode
	accepted   map[uint64]struct{}
}

// NewOrderBook panics if symbol is empty.
func NewOrderBook(symbol string) *OrderBook {
	if symbol == "" {
		panic("empty book symbol")
	}
	return &OrderBook{symbol: symbol, bids: priceIndex{bids: true}, active: make(map[uint64]*orderNode), accepted: make(map[uint64]struct{})}
}

func (ob *OrderBook) validate(r model.OrderRequest) error {
	switch {
	case r.ID == 0:
		return errors.New("zero order ID")
	case r.Symbol != ob.symbol:
		return errors.New("wrong symbol")
	case r.Side != model.Buy && r.Side != model.Sell:
		return errors.New("invalid side")
	case r.Quantity <= 0:
		return errors.New("nonpositive quantity")
	case r.Type == model.Limit && r.Price <= 0:
		return errors.New("nonpositive limit price")
	case r.Type == model.Market && r.Price != 0:
		return errors.New("nonzero market price")
	case r.Type != model.Limit && r.Type != model.Market:
		return errors.New("invalid order type")
	}
	if _, ok := ob.accepted[r.ID]; ok {
		return errors.New("duplicate order ID")
	}
	return nil
}

// Submit executes in arrival order. Accepted IDs remain reserved for life.
func (ob *OrderBook) Submit(r model.OrderRequest) (MatchResult, error) {
	if err := ob.validate(r); err != nil {
		return MatchResult{}, err
	}
	own, opposite := &ob.bids, &ob.asks
	if r.Side == model.Sell {
		own, opposite = opposite, own
	}
	var resting *priceLevel
	if r.Type == model.Limit {
		// An existing level at this price means the entire request will rest
		// because the book is uncrossed.
		resting = own.lookup(r.Price)
		if resting != nil && r.Quantity > math.MaxInt64-resting.TotalVolume {
			return MatchResult{}, errors.New("level volume overflow")
		}
	}
	ob.accepted[r.ID] = struct{}{}
	result := MatchResult{Remaining: r.Quantity}
	for result.Remaining > 0 {
		l := opposite.best()
		if l == nil || (r.Type == model.Limit && opposite.better(r.Price, l.Price)) {
			break
		}
		for result.Remaining > 0 && l.head != nil {
			maker := l.head
			fill := min(result.Remaining, maker.remaining)
			result.Trades = append(result.Trades, model.Trade{MakerOrderID: maker.id, TakerOrderID: r.ID, Price: l.Price, Quantity: fill})
			result.Remaining -= fill
			maker.remaining -= fill
			l.TotalVolume -= fill
			if maker.remaining == 0 {
				ob.remove(maker)
			}
		}
	}
	if r.Type == model.Limit && result.Remaining > 0 {
		if resting == nil {
			resting = &priceLevel{DepthLevel: DepthLevel{Price: r.Price}}
			own.insert(resting)
		}
		ob.active[r.ID] = resting.append(r.ID, result.Remaining)
		result.Resting = true
	}
	return result, nil
}

func (ob *OrderBook) remove(n *orderNode) {
	l := n.level
	l.unlink(n)
	delete(ob.active, n.id)
	if l.head == nil {
		l.owner.remove(l.Price)
	}
}

func (ob *OrderBook) Cancel(id uint64) bool {
	n := ob.active[id]
	if n == nil {
		return false
	}
	ob.remove(n)
	return true
}

// Depth returns caller-owned values, best price first on each side.
func (ob *OrderBook) Depth(maxLevels int) (DepthSnapshot, error) {
	if maxLevels < 0 {
		return DepthSnapshot{}, errors.New("negative depth")
	}
	return DepthSnapshot{Bids: ob.bids.depth(maxLevels), Asks: ob.asks.depth(maxLevels)}, nil
}
