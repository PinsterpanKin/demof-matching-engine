package book

import "github.com/PinsterpanKin/demof-matching-engine/internal/model"

type orderNode struct {
	order *model.Order
	prev  *orderNode
	next  *orderNode
	level *PriceLevel
}

type PriceLevel struct {
	Price       int64
	TotalVolume int64
	OrderCount  int
	head        *orderNode
	tail        *orderNode
}
