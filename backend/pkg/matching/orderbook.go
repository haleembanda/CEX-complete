package matching

import (
	"fmt"
	"sort"
	"time"
)

type Side string
type OrderType string

const (
	Buy  Side = "buy"
	Sell Side = "sell"

	Limit  OrderType = "limit"
	Market OrderType = "market"
)

type Order struct {
	ID        string
	Side      Side
	Type      OrderType
	Price     float64
	Amount    float64
	Timestamp int64
}

type OrderBook struct {
	Bids []*Order // Sorted descending by Price, then ascending by Timestamp
	Asks []*Order // Sorted ascending by Price, then ascending by Timestamp
}

func NewOrderBook() *OrderBook {
	return &OrderBook{
		Bids: make([]*Order, 0),
		Asks: make([]*Order, 0),
	}
}

// AddOrder places an order into the book or matches it immediately
func (ob *OrderBook) PlaceOrder(order *Order) ([]Match, error) {
	if order.Amount <= 0 {
		return nil, fmt.Errorf("invalid amount")
	}

	matches := []Match{}

	if order.Side == Buy {
		matched, remainingAmt := ob.processBid(order)
		matches = append(matches, matched...)
		
		// If limit order and still has remaining amount, add to book
		if remainingAmt > 0 && order.Type == Limit {
			order.Amount = remainingAmt
			ob.Bids = append(ob.Bids, order)
			ob.sortBids()
		}
	} else {
		matched, remainingAmt := ob.processAsk(order)
		matches = append(matches, matched...)

		if remainingAmt > 0 && order.Type == Limit {
			order.Amount = remainingAmt
			ob.Asks = append(ob.Asks, order)
			ob.sortAsks()
		}
	}

	return matches, nil
}

type Match struct {
	MakerOrderID string
	TakerOrderID string
	Price        float64
	Amount       float64
	Timestamp    int64
}

func (ob *OrderBook) processBid(takerOrder *Order) ([]Match, float64) {
	matches := []Match{}
	remainingAmount := takerOrder.Amount

	// Process against Asks (Sellers)
	// Asks are sorted: Lowest Price First
	
	// While we have asks and the taker still needs to buy...
	for len(ob.Asks) > 0 && remainingAmount > 0 {
		bestAsk := ob.Asks[0]

		// For Limit Bids: Taker Price >= Maker Ask Price
		// For Market Bids: Always match
		if takerOrder.Type == Limit && takerOrder.Price < bestAsk.Price {
			break
		}

		matchAmount := 0.0
		if remainingAmount <= bestAsk.Amount {
			matchAmount = remainingAmount
		} else {
			matchAmount = bestAsk.Amount
		}

		matches = append(matches, Match{
			MakerOrderID: bestAsk.ID,
			TakerOrderID: takerOrder.ID,
			Price:        bestAsk.Price, // Trade executes at Maker's price
			Amount:       matchAmount,
			Timestamp:    time.Now().UnixNano(),
		})

		remainingAmount -= matchAmount
		bestAsk.Amount -= matchAmount

		// Remove filled ask
		if bestAsk.Amount <= 0.00000001 { // epsilon check
			ob.Asks = ob.Asks[1:] // Pop first
		} else {
			break // Best aks not fully filled, so Taker must be fully filled
		}
	}

	return matches, remainingAmount
}

func (ob *OrderBook) processAsk(takerOrder *Order) ([]Match, float64) {
	matches := []Match{}
	remainingAmount := takerOrder.Amount

	// Process against Bids (Buyers)
	// Bids are sorted: Highest Price First

	for len(ob.Bids) > 0 && remainingAmount > 0 {
		bestBid := ob.Bids[0]

		// For Limit Asks: Taker Price <= Maker Bid Price
		if takerOrder.Type == Limit && takerOrder.Price > bestBid.Price {
			break
		}

		matchAmount := 0.0
		if remainingAmount <= bestBid.Amount {
			matchAmount = remainingAmount
		} else {
			matchAmount = bestBid.Amount
		}

		matches = append(matches, Match{
			MakerOrderID: bestBid.ID,
			TakerOrderID: takerOrder.ID,
			Price:        bestBid.Price,
			Amount:       matchAmount,
			Timestamp:    time.Now().UnixNano(),
		})

		remainingAmount -= matchAmount
		bestBid.Amount -= matchAmount

		if bestBid.Amount <= 0.00000001 {
			ob.Bids = ob.Bids[1:]
		} else {
			break
		}
	}

	return matches, remainingAmount
}

// Sorting Helpers
// Bids: Descending Price, then Oldest Time
func (ob *OrderBook) sortBids() {
	sort.Slice(ob.Bids, func(i, j int) bool {
		if ob.Bids[i].Price == ob.Bids[j].Price {
			return ob.Bids[i].Timestamp < ob.Bids[j].Timestamp
		}
		return ob.Bids[i].Price > ob.Bids[j].Price
	})
}

// Asks: Ascending Price, then Oldest Time
func (ob *OrderBook) sortAsks() {
	sort.Slice(ob.Asks, func(i, j int) bool {
		if ob.Asks[i].Price == ob.Asks[j].Price {
			return ob.Asks[i].Timestamp < ob.Asks[j].Timestamp
		}
		return ob.Asks[i].Price < ob.Asks[j].Price
	})
}
