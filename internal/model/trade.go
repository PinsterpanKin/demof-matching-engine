package model

type Trade struct {
	MakerOrderID, TakerOrderID uint64
	Price, Quantity            int64
}
