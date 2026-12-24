package book

import "testing"

func logMatchResult(t *testing.T, got MatchResult) {
	t.Helper()

	t.Log("========== Matching Result ==========")
	for i, trade := range got.Trades {
		t.Logf("Trade #%d | Maker=%d | Taker=%d | Price=%d | Qty=%d",
			i+1, trade.MakerOrderID, trade.TakerOrderID, trade.Price, trade.Quantity)
	}
	t.Logf("Remaining: %d", got.Remaining)
	t.Logf("Resting: %t", got.Resting)
}

func logOrderBook(t *testing.T, snapshot DepthSnapshot) {
	t.Helper()

	t.Log("========== Order Book ==========")
	t.Logf("Bids: %+v", snapshot.Bids)
	t.Logf("Asks: %+v", snapshot.Asks)
}
