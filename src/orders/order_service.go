package orders

import (
	"fmt"
	"time"
	"users_api/src/errorss"
	"users_api/src/product"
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

func (oServ OrderService) deleteById(id int) *Order {
	del := oServ.findById(id)
	orderRepo.deleteById(id)
	return del
}

func (OrderService) confirmByStaff(idOrder int, idUser uint) *Order {
	user := usrServ.FindById(idUser)

	//ReduceAvailabilityOrder
	order := orderRepo.findById(idOrder)
	var productIdAndAmount = make(map[int]int)
	for i := range order.Products {
		productIdAndAmount[order.Products[i].IdProduct] = order.Products[i].Amount
	}
	_ = productDAO.ReduceAvailabilityOrder(productIdAndAmount)

	//Set as confirmed by staff
	confirmed := orderRepo.updateField(idOrder, "confirmed_by_staff", time.Now())

	//send email
	go func() {
		logger.Printf("Sending email for orderId %v...", confirmed.Id)
		err := emailSender.SendEmail(user.Email, "Pago aceptado", paymentAccepted)
		if err != nil {
			logger.Printf("Error email not sended for orderId %v: %v", confirmed.Id, err.Error())
		} else {
			logger.Printf("Email sended for orderId %v", confirmed.Id)
		}
	}()

	return confirmed
}

func (OrderService) confirmByClient(idOrder int, idUser uint) *Order {

	//update order as confirmed by cliente
	user := usrServ.FindById(idUser)
	if !user.CanClientConfirmOrder() {
		panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "Información de usuario incompleta"})
	}

	orderConfirmedByClient := orderRepo.updateField(idOrder, "confirmed_by_client", time.Now())
	//change order ownwer if is anon user
	if orderConfirmedByClient.IdUser == 1 {
		orderRepo.updateField(idOrder, "id_user", idUser)
	} else if user.ID != uint(orderConfirmedByClient.IdUser) {
		orderRepo.updateField(idOrder, "confirmed_by_client", nil)
		panic(errorss.ErrorResponseModel{HttpStatus: 403, Cause: "Error, la orden le pertenece a alguien mas"})
	}

	//send email to client that the payment will be validated
	err := emailSender.SendEmail(user.Email, "Revisando pago", checkingPayment)
	if err != nil {
		logger.Print("Error email not sended: " + err.Error())
	}

	//send email to staff to start to check the payment
	checkPaymentCustomized := fmt.Sprintf(checkPayment, user.FullName, user.Email, user.Phone, user.ID, orderConfirmedByClient.Id)
	err2 := emailSender.SendEmail("mario51marquez@gmail.com", "Pedido confirmado por cliente", checkPaymentCustomized)
	if err2 != nil {
		logger.Print("Error email not sended: " + err.Error())
	}

	return orderConfirmedByClient
}

func (OrderService) findAll() *[]Order {
	all := orderRepo.findAll()
	return all
}

func (OrderService) findByUserId(idUser uint) *[]Order {
	ordersOfuser := orderRepo.findByUserId(idUser)
	return ordersOfuser
}

func (os OrderService) checkSoldOutProductIds(idOrder int) []int {
	soldOuts := []int{}
	order := os.findById(idOrder)

	//get products of order to get availability
	productsToCheck := []product.ProductModel{}
	for i := range order.Products {
		pTemp := productDAO.FindById(order.Products[i].IdProduct)
		if pTemp != nil {
			productsToCheck = append(productsToCheck, *pTemp)
		}
	}

	soldOuts = os.checkAvailability(productsToCheck, order.Products)

	return soldOuts
}

func (OrderService) checkAvailability(productsToCheck []product.ProductModel, products []OrderProduct) (soldOuts []int) {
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
