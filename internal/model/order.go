package model

type Side uint8

const (
	Buy Side = iota + 1
	Sell
)

type OrderType uint8

const (
	Limit OrderType = iota + 1
	Market
)

type OrderRequest struct {
	ID              uint64
	Symbol          string
	Side            Side
	Type            OrderType
	Price, Quantity int64
}

type Order struct {
	ID                uint64
	Symbol            string
	Side              Side
	Type              OrderType
	Price             int64
	Quantity          int64
	RemainingQuantity int64
	Timestamp         int64
}
