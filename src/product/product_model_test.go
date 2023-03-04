package product

import (
	"testing"
)

func Test_calcOnlinePrice(t *testing.T) {

	type UTest struct {
		price    int
		expected int
	}

	utests := []UTest{
		{price: 10, expected: 15},
		{price: 30, expected: 40},
		{price: 70, expected: 85},
		{price: 100, expected: 120},
		{price: 200, expected: 240},
		{price: 640, expected: 770},
		{price: 5760, expected: 6915},
	}

	for _, uTest := range utests {
		p := ProductModel{Price: uTest.price}
		p.calcOnlinePrice()

		if p.PriceOnline != uTest.expected {
			t.Errorf("expected: %d and got: %d", uTest.expected, p.PriceOnline)
		}

	}

}
