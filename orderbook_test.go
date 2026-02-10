package main

import (
	"fmt"
	"testing"
)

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

func TestOrderbook(t *testing.T) {
	ob := NewOrderbook()

	buyOrderA := NewOrder(true, 10)
	buyOrderB := NewOrder(true, 2000)

	ob.PlaceOrder(18_000, buyOrderA)
	ob.PlaceOrder(18_000, buyOrderB)

	fmt.Printf("%+v ddd", ob)

	// for i := 0; i < len(ob.Bids); i++ {
	// 	fmt.Printf("%+v", ob.Bids[i])
	// }

}
