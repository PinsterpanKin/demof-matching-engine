package book

import (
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
