package main

import (
	"sort"
	"time"
)

type Match struct {
	Ask        *Order
	Bid        *Order
	SizeFilled float64
	Price      float64
}

type Order struct {
	Size      float64
	Bid       bool // true => buy | false => sell
	Limit     *Limit
	Timestamp int64
}

type Limit struct {
	Price       float64
	Orders      []*Order
	TotalVolume float64
}

type Orderbook struct {
	asks []*Limit
	bids []*Limit

	AskLimits map[float64]*Limit
	BidLimits map[float64]*Limit
}

// ------------------- ORDER METHODS -------------------

func NewOrder(bid bool, size float64) *Order {
	return &Order{
		Size:      size,
		Bid:       bid,
		Timestamp: time.Now().UnixNano(),
	}
}

func (o *Order) IsFilled() bool {
	return o.Size == 0
}

// ------------------- LIMIT METHODS -------------------

func NewLimit(price float64) *Limit {
	return &Limit{
		Price:  price,
		Orders: []*Order{},
	}
}

func (l *Limit) AddOrder(o *Order) {
	o.Limit = l
	l.Orders = append(l.Orders, o)
	l.TotalVolume += o.Size
}

// FIFO fill within a limit
func (l *Limit) Fill(o *Order) []Match {
	var matches []Match

	for len(l.Orders) > 0 && !o.IsFilled() {
		order := l.Orders[0] // oldest order first
		match := l.fillOrder(order, o)
		matches = append(matches, match)

		if order.IsFilled() {
			l.DeleteOrder(order)
		}
	}

	return matches
}

func (l *Limit) fillOrder(a, b *Order) Match {
	var bid, ask *Order
	if a.Bid {
		bid = a
		ask = b
	} else {
		bid = b
		ask = a
	}

	var sizeFilled float64
	if a.Size >= b.Size {
		a.Size -= b.Size
		sizeFilled = b.Size
		b.Size = 0
	} else {
		b.Size -= a.Size
		sizeFilled = a.Size
		a.Size = 0
	}

	return Match{
		Bid:        bid,
		Ask:        ask,
		SizeFilled: sizeFilled,
		Price:      l.Price,
	}
}

func (l *Limit) DeleteOrder(o *Order) {
	for i, order := range l.Orders {
		if order == o {
			l.Orders = append(l.Orders[:i], l.Orders[i+1:]...)
			break
		}
	}
	l.recomputeTotalVolume()
	o.Limit = nil
}

func (l *Limit) recomputeTotalVolume() {
	total := 0.0
	for _, order := range l.Orders {
		total += order.Size
	}
	l.TotalVolume = total
}

// ------------------- ORDERBOOK METHODS -------------------

func NewOrderbook() *Orderbook {
	return &Orderbook{
		asks:      []*Limit{},
		bids:      []*Limit{},
		AskLimits: make(map[float64]*Limit),
		BidLimits: make(map[float64]*Limit),
	}
}

func (ob *Orderbook) PlaceLimitOrder(price float64, o *Order) {
	var limit *Limit
	if o.Bid {
		limit = ob.BidLimits[price]
	} else {
		limit = ob.AskLimits[price]
	}

	if limit == nil {
		limit = NewLimit(price)
		if o.Bid {
			ob.bids = append(ob.bids, limit)
			ob.BidLimits[price] = limit
		} else {
			ob.asks = append(ob.asks, limit)
			ob.AskLimits[price] = limit
		}
	}

	limit.AddOrder(o)
}

func (ob *Orderbook) PlaceMarketOrder(o *Order) []Match {
	var matches []Match

	if o.Bid {
		if o.Size > ob.AskTotalVolume() {
			panic("Not enough volume in asks")
		}
		for _, limit := range ob.AsksByPrice() {
			m := limit.Fill(o)
			matches = append(matches, m...)
			if len(limit.Orders) == 0 {
				ob.clearLimit(false, limit)
			}
			if o.IsFilled() {
				break
			}
		}
	} else {
		if o.Size > ob.BidTotalVolume() {
			panic("Not enough volume in bids")
		}
		for _, limit := range ob.BidsByPrice() {
			m := limit.Fill(o)
			matches = append(matches, m...)
			if len(limit.Orders) == 0 {
				ob.clearLimit(true, limit)
			}
			if o.IsFilled() {
				break
			}
		}
	}

	return matches
}

func (ob *Orderbook) clearLimit(bid bool, l *Limit) {
	if bid {
		for i, limit := range ob.bids {
			if limit == l {
				ob.bids = append(ob.bids[:i], ob.bids[i+1:]...)
				delete(ob.BidLimits, limit.Price)
				break
			}
		}
	} else {
		for i, limit := range ob.asks {
			if limit == l {
				ob.asks = append(ob.asks[:i], ob.asks[i+1:]...)
				delete(ob.AskLimits, limit.Price)
				break
			}
		}
	}
}

func (ob *Orderbook) BidTotalVolume() float64 {
	total := 0.0
	for _, limit := range ob.bids {
		total += limit.TotalVolume
	}
	return total
}

func (ob *Orderbook) AskTotalVolume() float64 {
	total := 0.0
	for _, limit := range ob.asks {
		total += limit.TotalVolume
	}
	return total
}

// ------------------- SORTING -------------------

func (ob *Orderbook) AsksByPrice() []*Limit {
	sort.Slice(ob.asks, func(i, j int) bool { return ob.asks[i].Price < ob.asks[j].Price })
	return ob.asks
}

func (ob *Orderbook) BidsByPrice() []*Limit {
	sort.Slice(ob.bids, func(i, j int) bool { return ob.bids[i].Price > ob.bids[j].Price })
	return ob.bids
}
