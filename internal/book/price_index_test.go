package book

import (
	"math/rand"
	"testing"
)

func checkTree(t *testing.T, p *priceIndex) {
	t.Helper()
	if red(p.root) {
		t.Fatal("red root")
	}
	var previous *priceLevel
	var walk func(*priceNode) int
	walk = func(n *priceNode) int {
		if n == nil {
			return 1
		}
		left := walk(n.left)
		if previous != nil && !p.better(previous.Price, n.level.Price) {
			t.Fatal("price order")
		}
		previous = n.level
		right := walk(n.right)
		if left != right || red(n.right) || n.red && red(n.left) || n.level.owner != p {
			t.Fatalf("invalid tree at %d", n.level.Price)
		}
		if n.red {
			return left
		}
		return left + 1
	}
	walk(p.root)
}

func TestPriceIndex(t *testing.T) {
	for _, bids := range []bool{false, true} {
		p := &priceIndex{bids: bids}
		r := rand.New(rand.NewSource(42))
		const count = 256
		for _, i := range r.Perm(count) {
			l := &priceLevel{DepthLevel: DepthLevel{Price: int64(i + 1)}}
			p.insert(l)
			if p.lookup(l.Price) != l {
				t.Fatal("lookup")
			}
			checkTree(t, p)
		}
		for i, l := range p.depth(count) {
			want := i + 1
			if bids {
				want = count - i
			}
			if l.Price != int64(want) {
				t.Fatal("depth order")
			}
		}
		for i, k := range r.Perm(count) {
			levels := p.depth(count)
			if len(levels) != count-i || p.best().Price != levels[0].Price {
				t.Fatal("best or count")
			}
			price := int64(k + 1)
			p.remove(price)
			if p.lookup(price) != nil {
				t.Fatal("deleted price found")
			}
			checkTree(t, p)
		}
		if p.best() != nil {
			t.Fatal("expected empty tree")
		}
	}
}
