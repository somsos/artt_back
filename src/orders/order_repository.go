package orders

import (
	"fmt"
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
		dbHelper.DB.Unscoped().Find(&product, order.Lines[j].IdProduct)
		order.Lines[j].Name = product.Name
		order.Lines[j].PriceOnline = product.PriceOnline
		order.Lines[j].Manufacturer = product.Manufacturer
		order.Lines[j].DeletedAt = product.DeletedAt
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

func (dbh OrderRepository) findByUserId(idUser uint) (orders *[]Order) {
	tx1 := dbHelper.DB.Where("id_user = ?", idUser).Order("created_at DESC").Find(&orders)
	if tx1.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error finding orders by user"})
	}

	for i := range *orders {
		dbh.findOrderProducts(&(*orders)[i])
		(*orders)[i].NoteStaffPrivate = ""
	}

	return orders
}

func (dbh OrderRepository) findByUserIdResume(idUser uint) *[]Order {

	q := `select id, id_user, confirmed_by_client, confirmed_by_staff, created_at, products, amounts from orders_resume where id_user = ` + fmt.Sprint(idUser)

	allOrdersResume := []OrderResume{}
	dbHelper.DB.Raw(q).Scan(&allOrdersResume)

	allOrders := []Order{}

	for i := range allOrdersResume {
		newOrder := new(Order).fromOrderResume(allOrdersResume[i])
		allOrders = append(allOrders, newOrder)
	}

	return &allOrders
}
