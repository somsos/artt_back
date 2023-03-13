package orders

import (
	"net/http"
	"users_api/src/errorss"

	"github.com/gin-gonic/gin"
)

type OrderHandlerApi struct {
}

func (OrderHandlerApi) save(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	newOrder := getOrderFromRequest(c)

	token := apiHelper.GetOptionalToken(c)
	if token.IdUser <= 0 {
		newOrder.IdUser = 1
	} else {
		newOrder.IdUser = int(token.IdUser)
	}

	newOrder.Id = 0
	for i := range newOrder.Lines {
		newOrder.Lines[i].IdOrder = 0
	}

	savedOrder := orderServ.save(newOrder)
	showOrder(c, savedOrder)
}

func (OrderHandlerApi) findByIds(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	var ids []int
	if err := c.BindJSON(&ids); err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "bad request, array of integers required"})
	}

	orders := orderServ.findByIds(ids)

	showOrders(c, orders)

}

func (OrderHandlerApi) deleteById(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	id := apiHelper.GetIntParam(c, "id")
	orderDeleted := orderServ.deleteById(id)

	showOrder(c, orderDeleted)
}

func (OrderHandlerApi) confirmPaymentByClient(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	id := apiHelper.GetIntParam(c, "id")

	token := apiHelper.GetRequiredToken(c)

	confirmedByClient := orderServ.confirmPaymentByClient(id, token.IdUser)

	showOrder(c, confirmedByClient)
}

func (OrderHandlerApi) confirmPaymentByStaff(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	id := apiHelper.GetIntParam(c, "id")

	token := apiHelper.GetRequiredToken(c)
	if !usrServ.CheckRol([]string{"admin"}, token) {
		panic(errorss.UnAuthUser)
	}

	confirmedByStaff := orderServ.confirmPaymentByStaff(id, token.IdUser)

	showOrder(c, confirmedByStaff)
}

func (OrderHandlerApi) findAll(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	token := apiHelper.GetRequiredToken(c)
	if !usrServ.CheckRol([]string{"admin"}, token) {
		panic(errorss.UnAuthUser)
	}

	all := orderServ.findAll()
	showOrders(c, all)
}

func (OrderHandlerApi) findByUserLogged(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	token := apiHelper.GetRequiredToken(c)
	idUser := token.IdUser

	orderFinded := orderServ.findByUserId(idUser, false)
	showOrders(c, orderFinded)
}

func (OrderHandlerApi) getPaymentInfo(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	apiHelper.GetRequiredToken(c)
	c.JSON(200, constants.PaymentInfo)
}

func (OrderHandlerApi) findByUserLoggedResume(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	token := apiHelper.GetRequiredToken(c)
	idUser := token.IdUser

	orderFinded := orderServ.findByUserId(idUser, true)
	showOrders(c, orderFinded)
}

func (OrderHandlerApi) checkSoldOutProductIds(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	idOrder := apiHelper.GetIntParam(c, "id")

	soldOutProducts := orderServ.checkSoldOutProductIds(idOrder)

	c.JSON(http.StatusOK, soldOutProducts)
}

func (OrderHandlerApi) calcShipCost(c *gin.Context) {
	//input
	defer apiHelper.HandleApiError(c)

	token := apiHelper.GetRequiredToken(c)
	idOrder := apiHelper.GetIntParam(c, "id")

	total := orderServ.getEstafetaCostAprox(token.IdUser, idOrder)

	//response
	type shippingCostResponse struct {
		ShippingCostAprox uint `json:"shippingCostAprox"`
	}

	resp := shippingCostResponse{}
	resp.ShippingCostAprox = total

	c.JSON(http.StatusOK, resp)

}

func (OrderHandlerApi) setNote(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	newNoteOrder := getOrderFromRequest(c)
	token := apiHelper.GetRequiredToken(c)

	var orderUpdated *Order
	if usrServ.CheckRol([]string{"admin"}, token) {
		orderUpdated = orderServ.setNoteStaff(newNoteOrder)
	} else {
		orderUpdated = orderServ.setNoteClient(newNoteOrder, token.IdUser)
	}

	showOrder(c, orderUpdated)
}

func (OrderHandlerApi) confirmSentAt(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	idOrder := apiHelper.GetIntParam(c, "id")
	newInfo := getOrderFromRequest(c)

	token := apiHelper.GetRequiredToken(c)
	if !usrServ.CheckRol([]string{"admin"}, token) {
		panic(errorss.UnAuthUser)
	}

	orderUpdated := orderServ.confirmSentAt(idOrder, newInfo.ShippingLink)

	showOrder(c, orderUpdated)
}

func (OrderHandlerApi) confirmDeliveredAtByClient(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	idOrder := apiHelper.GetIntParam(c, "id")

	_ = apiHelper.GetRequiredToken(c)

	orderUpdated := orderServ.confirmDeliveredAtByClient(idOrder)

	showOrder(c, orderUpdated)
}

func (OrderHandlerApi) confirmDeliveredAtByStaff(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	idOrder := apiHelper.GetIntParam(c, "id")

	_ = apiHelper.GetRequiredToken(c)

	orderUpdated := orderServ.confirmDeliveredAtByStaff(idOrder)

	showOrder(c, orderUpdated)
}

//==========

func getOrderFromRequest(c *gin.Context) (o *Order) {
	if err := c.ShouldBindJSON(&o); err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "bad order json format"})
	}

	return o
}

func showOrder(c *gin.Context, p *Order) {
	if p != nil {
		c.JSON(http.StatusOK, &p)
	} else {
		c.JSON(http.StatusNotFound, errorss.ErrorResponseModel{HttpStatus: 404, Cause: "orders not found"})
	}
}

func showOrders(c *gin.Context, orders *[]Order) {
	c.JSON(http.StatusOK, orders)
}
