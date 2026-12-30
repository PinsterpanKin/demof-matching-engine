package book

import (
	"testing"

	"github.com/PinsterpanKin/demof-matching-engine/internal/model"
)

// One op is one API call plus a result check. Rebuild outside the timer
// to bound the number of accepted IDs. Use multiples of 1024 for full batches.
func BenchmarkBook(b *testing.B) {
	for _, scenario := range []string{"RestSamePrice", "CancelSamePrice", "MarketOne", "SweepFive", "Depth5"} {
		b.Run(scenario, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			b.StopTimer()
			for done := 0; done < b.N; {
				n := min(1024, b.N-done)
				ob := NewOrderBook("X")
				var id uint64
				seed := func(side model.Side, price int64) {
					id++
					if r, err := ob.Submit(order(id, side, price, 1)); err != nil || !r.Resting {
						b.Fatalf("seed: %+v %v", r, err)
					}
				}
				switch scenario {
				case "RestSamePrice":
					seed(model.Buy, 100)
				case "CancelSamePrice":
					for i := 0; i < n+1; i++ {
						seed(model.Buy, 100)
					}
				case "MarketOne":
					for i := 0; i < n+1; i++ {
						seed(model.Sell, 101)
					}
				case "SweepFive":
					for i := 0; i < 5*n; i++ {
						seed(model.Sell, 101+int64(i))
					}
				case "Depth5":
					for i := int64(0); i < 100; i++ {
						seed(model.Buy, 100-i)
						seed(model.Sell, 101+i)
					}
				}
				switch scenario {
				case "CancelSamePrice":
					b.StartTimer()
					for i := 1; i <= n; i++ {
						if !ob.Cancel(uint64(i)) {
							b.Fatal("cancel failed")
						}
					}
				case "Depth5":
					b.StartTimer()
					for i := 0; i < n; i++ {
						d, err := ob.Depth(5)
						if err != nil || len(d.Bids) != 5 || len(d.Asks) != 5 {
							b.Fatal("bad depth")
						}
					}
				default:
					price, qty, fills := int64(0), int64(1), 1
					if scenario == "RestSamePrice" {
						price, fills = 100, 0
					}
					if scenario == "SweepFive" {
						qty, fills = 5, 5
					}
					req := order(id, model.Buy, price, qty)
					b.StartTimer()
					for i := 0; i < n; i++ {
						req.ID++
						r, err := ob.Submit(req)
						if err != nil || len(r.Trades) != fills || r.Resting != (fills == 0) || r.Remaining != qty-int64(fills) {
							b.Fatalf("submit: %+v %v", r, err)
						}
					}
				}
				b.StopTimer()
				done += n
			}
		})
	}
}
