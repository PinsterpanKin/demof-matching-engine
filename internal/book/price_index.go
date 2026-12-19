package book

// A left-leaning red-black tree. Left always means better on this side.
// Levels have stable addresses even when deletion replaces a tree key.
type priceIndex struct {
	root *priceNode
	bids bool
}

type priceNode struct {
	level       *priceLevel
	left, right *priceNode
	red         bool
}

func (p *priceIndex) better(a, b int64) bool {
	if p.bids {
		return a > b
	}
	return a < b
}

func (p *priceIndex) lookup(price int64) *priceLevel {
	for n := p.root; n != nil; {
		if price == n.level.Price {
			return n.level
		}
		if p.better(price, n.level.Price) {
			n = n.left
		} else {
			n = n.right
		}
	}
	return nil
}

func first(n *priceNode) *priceNode {
	for n.left != nil {
		n = n.left
	}
	return n
}

func (p *priceIndex) best() *priceLevel {
	if p.root == nil {
		return nil
	}
	return first(p.root).level
}

func (p *priceIndex) depth(limit int) []DepthLevel {
	var out []DepthLevel
	var visit func(*priceNode)
	visit = func(n *priceNode) {
		if n == nil || len(out) == limit {
			return
		}
		visit(n.left)
		if len(out) < limit {
			out = append(out, n.level.DepthLevel)
			visit(n.right)
		}
	}
	visit(p.root)
	return out
}

func red(n *priceNode) bool { return n != nil && n.red }

func rotateLeft(h *priceNode) *priceNode {
	x := h.right
	h.right, x.left = x.left, h
	x.red, h.red = h.red, true
	return x
}

func rotateRight(h *priceNode) *priceNode {
	x := h.left
	h.left, x.right = x.right, h
	x.red, h.red = h.red, true
	return x
}

func flip(h *priceNode) {
	h.red = !h.red
	h.left.red = !h.left.red
	h.right.red = !h.right.red
}

func balance(h *priceNode) *priceNode {
	if red(h.right) && !red(h.left) {
		h = rotateLeft(h)
	}
	if red(h.left) && red(h.left.left) {
		h = rotateRight(h)
	}
	if red(h.left) && red(h.right) {
		flip(h)
	}
	return h
}

// insert adds a previously absent level.
func (p *priceIndex) insert(l *priceLevel) {
	l.owner = p
	p.root = p.put(p.root, l)
	p.root.red = false
}

func (p *priceIndex) put(h *priceNode, l *priceLevel) *priceNode {
	if h == nil {
		return &priceNode{level: l, red: true}
	}
	if p.better(l.Price, h.level.Price) {
		h.left = p.put(h.left, l)
	} else {
		h.right = p.put(h.right, l)
	}
	return balance(h)
}

// Before descending through two black links, borrow a red link
// from the sibling or merge both children with their parent.
func moveRedLeft(h *priceNode) *priceNode {
	flip(h)
	if red(h.right.left) {
		h.right = rotateRight(h.right)
		h = rotateLeft(h)
		flip(h)
	}
	return h
}

func moveRedRight(h *priceNode) *priceNode {
	flip(h)
	if red(h.left.left) {
		h = rotateRight(h)
		flip(h)
	}
	return h
}

// remove requires an indexed price, known from the departing FIFO node.
func (p *priceIndex) remove(price int64) {
	if !red(p.root.left) && !red(p.root.right) {
		p.root.red = true
	}
	p.root = p.erase(p.root, price)
	if p.root != nil {
		p.root.red = false
	}
}

func (p *priceIndex) erase(h *priceNode, price int64) *priceNode {
	if p.better(price, h.level.Price) {
		if !red(h.left) && !red(h.left.left) {
			h = moveRedLeft(h)
		}
		h.left = p.erase(h.left, price)
	} else {
		if red(h.left) {
			h = rotateRight(h)
		}
		if price == h.level.Price && h.right == nil {
			return nil
		}
		if !red(h.right) && !red(h.right.left) {
			h = moveRedRight(h)
		}
		if price == h.level.Price {
			h.level = first(h.right).level
			price = h.level.Price
		}
		h.right = p.erase(h.right, price)
	}
	return balance(h)
}
