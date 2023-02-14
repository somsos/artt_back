package orders

import (
	"testing"
	"users_api/src/errorss"
	"users_api/src/product"
)

//Reduce

func Test_getNewProductsAvailability_ToReduce_amountAndAvailabilityAreEquals(t *testing.T) {
	//All new Product Availabilities need to be zero
	order := Order{
		Id: 1,
		Lines: []Lines{
			{IdProduct: 1, Amount: 1},
			{IdProduct: 2, Amount: 2},
			{IdProduct: 3, Amount: 3},
		},
	}
	products := []product.ProductModel{
		{ID: 1, Availability: 1},
		{ID: 2, Availability: 2},
		{ID: 3, Availability: 3},
	}

	newProductAvailabilities := order.getNewProductsAvailability(products, true)

	for i := range newProductAvailabilities {
		if newProductAvailabilities[i].Availability != 0 {
			t.Errorf("Expected: 0, Got %v", newProductAvailabilities[i].Availability)
		}
	}

}

func Test_getNewProductsAvailability_ToReduce_thereIsAvailabilityEnough(t *testing.T) {
	//All new Product Availabilities are bigger that zero
	order := Order{
		Id: 1,
		Lines: []Lines{
			{IdProduct: 1, Amount: 2},
			{IdProduct: 2, Amount: 3},
			{IdProduct: 3, Amount: 4},
		},
	}
	products := []product.ProductModel{
		{ID: 1, Availability: 3},
		{ID: 2, Availability: 5},
		{ID: 3, Availability: 7},
	}

	newProductAvailabilities := order.getNewProductsAvailability(products, true)
	expected := []uint{1, 2, 3}

	for i := range newProductAvailabilities {
		if newProductAvailabilities[i].Availability != expected[i] {
			t.Errorf("Expected: %v, Got %v", expected[i], newProductAvailabilities[i].Availability)
		}
	}
}

func Test_getNewProductsAvailability_ToReduce_mustPanicSoldOut(t *testing.T) {
	//The last product does not have enough availability, so must panict
	order := Order{
		Id: 1,
		Lines: []Lines{
			{IdProduct: 1, Amount: 1},
			{IdProduct: 2, Amount: 2},
			{IdProduct: 3, Amount: 6},
		},
	}
	products := []product.ProductModel{
		{ID: 1, Availability: 1},
		{ID: 2, Availability: 3},
		{ID: 3, Name: "aaa", Availability: 5},
	}

	defer func() {
		err := recover()
		goodPanic := false
		if errEsp, ok := err.(errorss.ErrorResponseModel); ok {
			if errEsp.Cause == "Error getting availability and Amount: Product aaa is sold out, availability is 5 and amount requested is 6" {
				goodPanic = true
			}
		}

		if !goodPanic {
			t.Log(err)
			t.Errorf("panic is wrong")
		}

	}()
	order.getNewProductsAvailability(products, true)
	t.Errorf("did not panic")

}

func Test_getNewProductsAvailability_ToIncrase_thereIsAvailabilityEnough(t *testing.T) {
	//All new Product Availabilities are bigger that zero
	order := Order{
		Id: 1,
		Lines: []Lines{
			{IdProduct: 1, Amount: 2},
			{IdProduct: 2, Amount: 0},
			{IdProduct: 3, Amount: 500},
		},
	}
	products := []product.ProductModel{
		{ID: 1, Availability: 3},
		{ID: 2, Availability: 0},
		{ID: 3, Availability: 510},
	}

	newProductAvailabilities := order.getNewProductsAvailability(products, false)
	expected := []uint{5, 0, 1010}

	for i := range newProductAvailabilities {
		if newProductAvailabilities[i].Availability != expected[i] {
			t.Errorf("Expected: %v, Got %v", expected[i], newProductAvailabilities[i].Availability)
		}
	}
}
