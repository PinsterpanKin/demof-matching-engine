package book

import "https://github.com/PinsterpanKin/demof-matching-engine/internal/model"

type orderNode struct {
	order *model.Order
	prev *orderNode
	next *orderNode
	level *priceLevel
}

type PriceLevel struct {
	Price int64
	TotalVolume int64
	OrderCount int
	head *orderNode
	tail *orderNode
}