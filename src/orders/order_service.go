package orders

import (
	"fmt"
	"time"
	"users_api/src/errorss"
	"users_api/src/product"

	"github.com/sirupsen/logrus"
)

type OrderService struct {
}

const checkPayment = `<html>
	<head>
		<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
	</head>
	<body>
		<h3>Cliente confirmo pedido</h3>
		<p>Nombre: %s</p>
		<p>Email: %s</p>
		<p>Teléfono: %s</p>
		<p>Id cliente: %v</p>
		<p>Id orden: %v</p>
	</body>
</html>`

const checkingPayment = `<html>
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
</head>
<body>
	<h3>Pago en proceso</h3>
	<p>Recibimos su aviso de pago, en un momento lo confirmaremos</p>
</body>
</html>`

const paymentAccepted = `<html>
<head>
	<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
</head>
<body>
	<h3>Gracias por su pago</h3>
	<p>Procederemos con su envió, en breve le enviaremos información de su envió</p>
</body>
</html>`

var orderRepo = OrderRepository{}

func (OrderService) save(newOder *Order) *Order {
	orderSaved := orderRepo.save(newOder)

	return orderSaved
}

func (OrderService) findById(id int) *Order {
	orderFinded := orderRepo.findById(id)
	if orderFinded == nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "order not found"})
	}

	return orderFinded
}

func (OrderService) findByIds(ids []int) *[]Order {
	ordersFinded := orderRepo.findByIds(ids)

	return ordersFinded
}

func (os OrderService) deleteById(id int) *Order {
	toDel := os.findById(id)
	if toDel.ConfirmedByClient.IsZero() == false {
		os.updateProductsAvailability(*toDel, false)
	}
	orderRepo.deleteById(toDel.Id)
	return toDel
}

func (os OrderService) updateProductsAvailability(order Order, reduce bool) {
	idProducts := order.getIdsProduct()
	products := productDAO.FindByIds(idProducts)
	newAvailability := order.getNewProductsAvailability(products, reduce)

	for i := range newAvailability {
		productDAO.UpdateAvailability(newAvailability[i])
	}
}

func (os OrderService) confirmPaymentByStaff(idOrder int, idUser uint) *Order {
	user := usrServ.FindById(idUser)

	order := orderRepo.findById(idOrder)

	//Set as confirmed by staff
	confirmed := orderRepo.updateField(order.Id, "confirmed_by_staff", time.Now())

	//send email
	go func() {
		logrus.Infof("Sending email for orderId %d...", confirmed.Id)
		err := emailSender.SendEmail(user.Email, "Pago aceptado", paymentAccepted)
		if err != nil {
			logrus.Errorf("Error email not sended for orderId %d: %s", confirmed.Id, err.Error())
		} else {
			logrus.Info(fmt.Sprintf("Email sended for orderId %d", confirmed.Id))
		}
	}()

	return confirmed
}

func (os OrderService) confirmPaymentByClient(idOrder int, idUser uint) *Order {

	user := usrServ.FindById(idUser)
	if !user.CanClientConfirmOrder() {
		panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "Información de usuario incompleta"})
	}

	order := orderRepo.findById(idOrder)

	//change order ownwer if is anon user
	if order.IdUser == 1 {
		orderRepo.updateField(idOrder, "id_user", idUser)
	} else if user.ID != uint(order.IdUser) {
		panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "Error, la orden le pertenece a alguien mas"})
	}

	//ReduceAvailabilityOrder
	os.updateProductsAvailability(*order, true)

	orderConfirmedByClient := orderRepo.updateField(idOrder, "confirmed_by_client", time.Now())
	paid := order.getTotal()
	orderRepo.updateField(idOrder, "paid", paid)
	orderConfirmedByClient.Paid = paid

	//send email to client that the payment will be validated
	go func() {
		err := emailSender.SendEmail(user.Email, "Revisando pago", checkingPayment)
		if err != nil {
			logrus.Error("Error email not sended: " + err.Error())
		} else {
			logrus.Info(fmt.Sprintf("Email sended for orderId %d", order.Id))
		}
	}()

	//send email to staff to start to check the payment
	checkPaymentCustomized := fmt.Sprintf(checkPayment, user.FullName, user.Email, user.Phone, user.ID, orderConfirmedByClient.Id)
	go func() {
		err2 := emailSender.SendEmail("mario51marquez@gmail.com", "Pago confirmado por "+user.Email, checkPaymentCustomized)
		if err2 != nil {
			logrus.Error("Error email not sended: " + err2.Error())
		} else {
			logrus.Info(fmt.Sprintf("Email sended for orderId %d", order.Id))
		}
	}()

	return orderConfirmedByClient
}

func (OrderService) findAll() *[]Order {
	all := orderRepo.findAll()
	return all
}

func (OrderService) findByUserId(idUser uint, resume bool) *[]Order {
	var ordersOfUser *[]Order

	if resume {
		ordersOfUser = orderRepo.findByUserIdResume(idUser)
	} else {
		ordersOfUser = orderRepo.findByUserId(idUser)
	}

	return ordersOfUser
}

func (orS OrderService) setNoteClient(newInfo *Order, IdUser uint) *Order {
	orderFinded := orS.findById(newInfo.Id)
	if uint(orderFinded.IdUser) != IdUser {
		panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "Error, la orden no te pertenece"})
	}

	orderClientNote := orderRepo.updateField(newInfo.Id, "note_client", newInfo.NoteClient)
	return orderClientNote
}

func (orS OrderService) setNoteStaff(newInfo *Order) *Order {
	orS.findById(newInfo.Id)

	var orderStaffNote = &Order{}
	if newInfo.NoteStaffToClient != "" {
		temp1 := orderRepo.updateField(newInfo.Id, "note_staff_to_client", newInfo.NoteStaffToClient)
		orderStaffNote.NoteStaffToClient = temp1.NoteStaffToClient
	}

	if newInfo.NoteStaffPrivate != "" {
		temp2 := orderRepo.updateField(newInfo.Id, "note_staff_private", newInfo.NoteStaffPrivate)
		orderStaffNote.NoteStaffPrivate = temp2.NoteStaffPrivate
	}

	return orderStaffNote
}

func (orS OrderService) confirmSentAt(idOrder int, shippingLink string) *Order {
	oldInfo := orS.findById(idOrder)

	if oldInfo.SentAt.IsZero() {
		orderRepo.updateField(idOrder, "sent_at", time.Now())
	}

	orderRepo.updateField(idOrder, "shipping_link", shippingLink)
	updated := orS.findById(idOrder)
	return updated
}

func (orS OrderService) confirmDeliveredAtByClient(idOrder int) *Order {
	_ = orS.findById(idOrder)
	updated := orderRepo.updateField(idOrder, "confirm_delivered_at_by_client", time.Now())
	return updated
}

func (orS OrderService) confirmDeliveredAtByStaff(idOrder int) *Order {
	_ = orS.findById(idOrder)
	updated := orderRepo.updateField(idOrder, "confirm_delivered_at_by_staff", time.Now())
	return updated
}

func (os OrderService) checkSoldOutProductIds(idOrder int) []int {
	soldOuts := []int{}
	order := os.findById(idOrder)

	//get products of order to get availability
	productsToCheck := []product.ProductModel{}
	for i := range order.Lines {
		pTemp := productDAO.FindById(order.Lines[i].IdProduct)
		if pTemp != nil {
			productsToCheck = append(productsToCheck, *pTemp)
		}
	}

	soldOuts = os.checkAvailability(productsToCheck, order.Lines)

	return soldOuts
}

func (OrderService) checkAvailability(productsToCheck []product.ProductModel, products []Lines) (soldOuts []int) {
	for i := range productsToCheck {
		for j := range products {
			if productsToCheck[i].ID == products[j].IdProduct {
				if int(productsToCheck[i].Availability) < products[j].Amount {
					soldOuts = append(soldOuts, productsToCheck[i].ID)
				}
				break
			}
		}
	}
	return soldOuts
}

func (os OrderService) getEstafetaCostAprox(idUser uint, idOrder int) uint {
	order := os.findById(idOrder)
	if order.ShippingCostAprox > 0 {
		// it means that the calc was already made
		return order.ShippingCostAprox
	}

	shipping := Shipping{}
	shipping.quote = "1"

	shipping.boxCMHigh = "12"
	shipping.boxCMLong = "32"
	shipping.boxCMWidth = "20"

	shipping.boxKgWeight = "2"
	shipping.ZipOrigin = "90300"

	user := usrServ.FindById(idUser)
	shipping.ZipDestination = user.Zip

	if shipping.ZipDestination == "" || len(shipping.ZipDestination) != 5 {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Error verifique su codigo postal"})
	}

	total := shipping.getEstafetaCostAprox()
	// Colchon para que mejor sobre y no falte
	total += 100

	orderRepo.updateField(order.Id, "shipping_cost_aprox", total)

	return uint(total)

}
