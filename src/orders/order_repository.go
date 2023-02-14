package orders

import (
	"users_api/src/errorss"
	"users_api/src/product"
)

type OrderRepository struct {
}

func (dbh OrderRepository) save(newOder *Order) *Order {

	tx := dbHelper.DB.Create(newOder)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving order"})
	}

	for i := range newOder.Lines {
		newOrderProduct := newOder.Lines[i]

		newOrderProduct.IdOrder = newOder.Id
		tx = dbHelper.DB.Create(&newOrderProduct)
		if tx.Error != nil {
			panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving order products"})
		}
	}

	return newOder
}

func (dbh OrderRepository) findById(id int) (order *Order) {

	dbHelper.DB.First(&order, id)
	if order.Id == 0 {
		return nil
	}

	dbh.findOrderProducts(order)

	return order
}

func (dbh OrderRepository) findByIds(ids []int) (orders *[]Order) {

	tx := dbHelper.DB.Find(&orders, ids)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding orders"})
	}
	for i := range *orders {
		dbh.findOrderProducts(&(*orders)[i])
	}

	return orders
}

func (dbh OrderRepository) findAll() (orders *[]Order) {
	tx := dbHelper.DB.Order("id desc").Find(&orders)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding orders"})
	}
	for i := range *orders {
		dbh.findOrderProducts(&(*orders)[i])
	}
	return orders
}

func (dbh OrderRepository) findOrderProducts(order *Order) {

	var orderProduct []Lines
	dbHelper.DB.Find(&orderProduct, order.Id)
	order.Lines = orderProduct

	for j := range order.Lines {
		var product product.ProductModel
		dbHelper.DB.Find(&product, order.Lines[j].IdProduct)
		order.Lines[j].Name = product.Name
		order.Lines[j].Price = product.Price
		order.Lines[j].Manufacturer = product.Manufacturer
	}
}

func (dbh OrderRepository) deleteById(id int) {
	tx := dbHelper.DB.Delete(&Order{}, id)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting order"})
	}

	tx = dbHelper.DB.Delete(&Lines{}, id)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error deleting order products"})
	}
}

func (dbh OrderRepository) updateField(idOrder int, property string, value interface{}) *Order {
	o := Order{Id: idOrder}
	tx1 := dbHelper.DB.Model(&o).Where("id = ?", o.Id).Update(property, value)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error updating " + property + " order products"})
	}

	return &o
}

func (dbh OrderRepository) findByUserId(idOrder uint) (orders *[]Order) {
	tx1 := dbHelper.DB.Where("id_user = ?", idOrder).Order("created_at DESC").Find(&orders)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding orders by user"})
	}

	for i := range *orders {
		dbh.findOrderProducts(&(*orders)[i])
	}

	return orders
}
