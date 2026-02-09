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

func TestOrderbook(t *testing.T) {}
