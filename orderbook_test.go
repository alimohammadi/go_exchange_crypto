package main

import (
	"fmt"
	"reflect"
	"testing"
)

func assertEqual(t *testing.T, a, b interface{}) {
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("Expected %v but got %v", a, b)
	}
}

func TestLimit(t *testing.T) {
	l := NewLimit(10_1000)
	buyOrderA := NewOrder(true, 5)
	buyOrderB := NewOrder(true, 15)
	buyOrderC := NewOrder(true, 25)

	l.AddOrder(buyOrderA)
	l.AddOrder(buyOrderB)
	l.AddOrder(buyOrderC)

	l.DeleteOrder(buyOrderA)
	fmt.Println(l)
}

func TestPlaceLimitOrder(t *testing.T) {
	ob := NewOrderbook()
	sellOrderB := NewOrder(false, 10) // sell order1
	sellOrderA := NewOrder(false, 5)  // sell order2

	assertEqual(t, len(ob.asks), 2)

	ob.PlaceLimitOrder(10_1000, sellOrderA)
	ob.PlaceLimitOrder(10_2000, sellOrderB)

	fmt.Println(ob)
}

func TestPlaceMarketOrder(t *testing.T) {
	ob := NewOrderbook()

	sellOrder := NewOrder(false, 20)
	ob.PlaceLimitOrder(10_000, sellOrder)

	buyOrder := NewOrder(true, 10)
	matches := ob.PlaceMarketOrder(buyOrder)

	assertEqual(t, len(matches), 1)
	assertEqual(t, len(ob.asks), 1)
	assertEqual(t, ob.AskTotalVolume(), 10.0)
	assertEqual(t, matches[0].Ask, sellOrder)
	assertEqual(t, matches[0].Bid, buyOrder)
	assertEqual(t, matches[0].SizeFilled, 10.0)
	assertEqual(t, matches[0].Price, 10_000.0)
	assertEqual(t, buyOrder.IsFilled(), true)

	fmt.Printf("%+v", matches)
}

func TestPlaceMarketOrderMultiFill(t *testing.T) {
	ob := NewOrderbook()

	// Place some buy orders
	ob.PlaceLimitOrder(5000, NewOrder(true, 10))
	ob.PlaceLimitOrder(5000, NewOrder(true, 1))
	ob.PlaceLimitOrder(9000, NewOrder(true, 8))
	ob.PlaceLimitOrder(10000, NewOrder(true, 5))

	// Sell order triggers multi-fill
	sellOrder := NewOrder(false, 20)
	matches := ob.PlaceMarketOrder(sellOrder)

	fmt.Println("Matches:")
	for _, m := range matches {
		fmt.Printf("Bid: %.2f Ask: %.2f Filled: %.2f @ Price %.2f\n", m.Bid.Size, m.Ask.Size, m.SizeFilled, m.Price)
	}

	fmt.Println("Remaining Bid Total Volume:", ob.BidTotalVolume()) // should be 4
	assertEqual(t, len(ob.bids), 1)
	assertEqual(t, len(matches), 3)
}
