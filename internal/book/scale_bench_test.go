package book

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/PinsterpanKin/demof-matching-engine/internal/model"
)

const replaySize = 32768

// One cycle replaces a random live bid at its own price. The slot records
// the current ID even when it is picked more than once in a single replay.
func BenchmarkScale(b *testing.B) {
	for _, size := range []struct{ orders, levels int }{
		{1024, 64}, {8192, 64}, {65536, 64},
		{8192, 8}, {8192, 1024}, {8192, 8192},
	} {
		name := fmt.Sprintf("orders=%d/levels=%d", size.orders, size.levels)
		b.Run(name, func(b *testing.B) {
			benchmarkReplace(b, size.orders, size.levels)
		})
	}
}

func benchmarkReplace(b *testing.B, orders, levels int) {
	b.ReportAllocs()
	b.StopTimer()
	rng := rand.New(rand.NewSource(42))
	bids := make([]model.OrderRequest, orders)
	for i := range bids {
		bids[i] = order(uint64(i+1), model.Buy, int64(1+i%levels), 1)
	}
	type replacement struct {
		cancelID uint64
		bid      model.OrderRequest
	}
	changes := make([]replacement, min(b.N, replaySize))
	live := make([]uint64, orders)
	for i := range live {
		live[i] = bids[i].ID
	}
	for i := range changes {
		slot := rng.Intn(orders)
		bid := bids[slot]
		bid.ID = uint64(orders + i + 1)
		changes[i] = replacement{live[slot], bid}
		live[slot] = bid.ID
	}

	b.ResetTimer()
	for done := 0; done < b.N; {
		ob := seededBook(b, bids)
		n := min(len(changes), b.N-done)
		b.StartTimer()
		for _, change := range changes[:n] {
			if !ob.Cancel(change.cancelID) {
				b.Fatalf("missing bid %d", change.cancelID)
			}
			result, err := ob.Submit(change.bid)
			if err != nil || !result.Resting || result.Remaining != 1 || len(result.Trades) != 0 {
				b.Fatalf("replacement %d: %+v, %v", change.bid.ID, result, err)
			}
		}
		b.StopTimer()
		if len(ob.active) != orders || len(ob.bids.depth(levels+1)) != levels {
			b.Fatal("replacement changed book size")
		}
		done += n
	}
}
