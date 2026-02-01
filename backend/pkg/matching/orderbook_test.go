package matching

import (
	"testing"
)

func TestLimitOrderMatching(t *testing.T) {
	ob := NewOrderBook()

	// 1. Place a Buy Limit Order: 1.0 BTC @ 50,000
	buyOrder := &Order{
		ID:        "buy1",
		Side:      Buy,
		Type:      Limit,
		Price:     50000,
		Amount:    1.0,
		Timestamp: 100,
	}
	matches, err := ob.PlaceOrder(buyOrder)
	if err != nil {
		t.Fatalf("Failed to place buy order: %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected 0 matches, got %d", len(matches))
	}
	if len(ob.Bids) != 1 {
		t.Errorf("Expected 1 bid in book, got %d", len(ob.Bids))
	}

	// 2. Place a Sell Limit Order that matches: 0.5 BTC @ 49,000 (Crosses spread)
	// Should match at Maker price (50,000)
	sellOrder := &Order{
		ID:        "sell1",
		Side:      Sell,
		Type:      Limit,
		Price:     49000,
		Amount:    0.5,
		Timestamp: 200,
	}
	matches, err = ob.PlaceOrder(sellOrder)
	if err != nil {
		t.Fatalf("Failed to place sell order: %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("Expected 1 match, got %d", len(matches))
	}

	match := matches[0]
	if match.Price != 50000 {
		t.Errorf("Expected execution price 50000 (Maker price), got %f", match.Price)
	}
	if match.Amount != 0.5 {
		t.Errorf("Expected match amount 0.5, got %f", match.Amount)
	}

	// Verify remaining book state
	// Buy order should have 0.5 remaining
	if ob.Bids[0].Amount != 0.5 {
		t.Errorf("Expected remaining bid amount 0.5, got %f", ob.Bids[0].Amount)
	}
}

func TestMarketOrder(t *testing.T) {
	ob := NewOrderBook()

	// Seed book with sells
	ob.PlaceOrder(&Order{ID: "s1", Side: Sell, Type: Limit, Price: 100, Amount: 10, Timestamp: 1})
	ob.PlaceOrder(&Order{ID: "s2", Side: Sell, Type: Limit, Price: 101, Amount: 10, Timestamp: 2})

	// Market Buy for 15
	marketBuy := &Order{
		ID:     "m1",
		Side:   Buy,
		Type:   Market,
		Amount: 15,
	}
	matches, _ := ob.PlaceOrder(marketBuy)

	if len(matches) != 2 {
		t.Errorf("Expected 2 matches for market order, got %d", len(matches))
	}
	
	// Should match 10 @ 100 and 5 @ 101
	totalCost := 0.0
	totalAmt := 0.0
	for _, m := range matches {
		totalCost += m.Price * m.Amount
		totalAmt += m.Amount
	}

	if totalAmt != 15 {
		t.Errorf("Expected total filled 15, got %f", totalAmt)
	}
	expectedCost := (10.0 * 100.0) + (5.0 * 101.0)
	if totalCost != expectedCost {
		t.Errorf("Expected cost %f, got %f", expectedCost, totalCost)
	}
}
