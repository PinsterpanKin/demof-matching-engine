package book

import "testing"

func TestFIFO(t *testing.T) {
	l := new(priceLevel)
	a, b, c, d := l.append(1, 1), l.append(2, 2), l.append(3, 3), l.append(4, 4)
	check := func(volume int64, nodes ...*orderNode) {
		t.Helper()
		var prev *orderNode
		cur := l.head
		for _, n := range nodes {
			if cur != n || n.prev != prev || n.level != l {
				t.Fatal("broken FIFO links")
			}
			prev, cur = n, n.next
		}
		if cur != nil || prev != l.tail || l.OrderCount != len(nodes) || l.TotalVolume != volume {
			t.Fatalf("bad level %+v", l)
		}
	}
	check(10, a, b, c, d)
	l.unlink(b)
	check(8, a, c, d)
	l.unlink(a)
	check(7, c, d)
	l.unlink(d)
	check(3, c)
	l.unlink(c)
	check(0)
}
