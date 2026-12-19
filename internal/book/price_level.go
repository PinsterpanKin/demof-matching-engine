package book

type orderNode struct {
	id         uint64
	remaining  int64
	prev, next *orderNode
	level      *priceLevel
}

type priceLevel struct {
	owner *priceIndex
	DepthLevel
	head, tail *orderNode
}

func (l *priceLevel) append(id uint64, quantity int64) *orderNode {
	n := &orderNode{id: id, remaining: quantity, prev: l.tail, level: l}
	if l.tail == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.OrderCount++
	l.TotalVolume += quantity
	return n
}

func (l *priceLevel) unlink(n *orderNode) {
	if n.prev == nil {
		l.head = n.next
	} else {
		n.prev.next = n.next
	}
	if n.next == nil {
		l.tail = n.prev
	} else {
		n.next.prev = n.prev
	}
	l.OrderCount--
	l.TotalVolume -= n.remaining
	n.prev, n.next, n.level = nil, nil, nil
}
