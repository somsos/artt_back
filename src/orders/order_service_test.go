package orders

import (
	"testing"
	"users_api/src/product"
)

func Test_CheckAvailability_amountAndAvailabilityAreEquals(t *testing.T) {
	orderService := OrderService{}

	products := []product.ProductModel{
		{ID: 1, Availability: 1},
		{ID: 2, Availability: 2},
		{ID: 3, Availability: 0},
	}

	billLines := []OrderProduct{
		{IdProduct: 1, Amount: 1},
		{IdProduct: 2, Amount: 2},
		{IdProduct: 3, Amount: 0},
	}

	soldOuts := orderService.checkAvailability(products, billLines)

	got := len(soldOuts)
	if got != 0 {
		t.Errorf("Expected: %v, Got %v", 0, got)
	}
}

func Test_CheckAvailability_AvailabilityIsBiggerThanAmount(t *testing.T) {
	orderService := OrderService{}

	products := []product.ProductModel{
		{ID: 1, Availability: 2},
		{ID: 2, Availability: 3},
		{ID: 3, Availability: 2},
		{ID: 4, Availability: 0},
	}

	billLines := []OrderProduct{
		{IdProduct: 1, Amount: 1},
		{IdProduct: 2, Amount: 2},
		{IdProduct: 3, Amount: 1},
	}

	soldOuts := orderService.checkAvailability(products, billLines)

	got := len(soldOuts)
	if got != 0 {
		t.Errorf("Expected: %v, Got %v", 0, got)
	}
}

func Test_CheckAvailability_AvailabilityIsLessThanAmount(t *testing.T) {
	orderService := OrderService{}

	products := []product.ProductModel{
		{ID: 1, Availability: 2},
		{ID: 2, Availability: 3},
		{ID: 3, Availability: 2},
	}

	billLines := []OrderProduct{
		{IdProduct: 1, Amount: 3},
		{IdProduct: 2, Amount: 4},
		{IdProduct: 3, Amount: 3},
	}

	soldOuts := orderService.checkAvailability(products, billLines)

	got := len(soldOuts)
	expected := 3
	if got != expected {
		t.Errorf("Expected: %v, Got %v", expected, got)
	}
}

func Test_CheckAvailability_TwoBiggerTwoLessAndTwoEquals(t *testing.T) {
	orderService := OrderService{}

	products := []product.ProductModel{
		{ID: 1, Availability: 2},
		{ID: 2, Availability: 3},
		{ID: 3, Availability: 4},
		{ID: 4, Availability: 5},
		{ID: 5, Availability: 6},
		{ID: 6, Availability: 7},
	}

	billLines := []OrderProduct{
		{IdProduct: 1, Amount: 3},
		{IdProduct: 2, Amount: 4},
		{IdProduct: 3, Amount: 3},
		{IdProduct: 4, Amount: 4},
		{IdProduct: 5, Amount: 6},
		{IdProduct: 6, Amount: 7},
	}

	soldOuts := orderService.checkAvailability(products, billLines)

	got := len(soldOuts)
	expected := 2
	if got != expected {
		t.Errorf("Expected: %v, Got %v", expected, got)
	}
}
