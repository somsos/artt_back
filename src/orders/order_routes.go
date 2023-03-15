package orders

import (
	"users_api/src/helpers"
	"users_api/src/product"
	"users_api/src/users"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/logger"
)

var dbHelper *helpers.DBHelper = nil
var emailSender *helpers.EmailSender = nil
var myLogger logger.Interface
var constants helpers.Constants
var usrServ users.IUserService = users.UserService{}
var productDAO = product.ProductRepository{}

var apiHelper = helpers.ApiHelper{}
var orderServ = OrderService{}
var utils = helpers.Utils{}

func LinkDependencies(db *helpers.DBHelper, emailSenderIn *helpers.EmailSender, constantsIn helpers.Constants) {
	dbHelper = db
	emailSender = emailSenderIn
	constants = constantsIn
}

func AddApiRoutes(r *gin.Engine, prefix string) {

	orderHanderApi := OrderHandlerApi{}

	r.POST(prefix+"/orders", orderHanderApi.save)

	r.POST(prefix+"/orders/find", orderHanderApi.findByIds)

	r.DELETE(prefix+"/orders/:id", orderHanderApi.deleteById)

	r.GET(prefix+"/orders/findByUserLogged", orderHanderApi.findByUserLogged)

	r.GET(prefix+"/orders/findByUserLoggedResume", orderHanderApi.findByUserLoggedResume)

	r.PUT(prefix+"/orders/:id/confirmPaymentByClient", orderHanderApi.confirmPaymentByClient)

	r.PUT(prefix+"/orders/:id/confirmPaymentByStaff", orderHanderApi.confirmPaymentByStaff)

	r.PUT(prefix+"/orders/:id/confirmSentAt", orderHanderApi.confirmSentAt)

	r.PUT(prefix+"/orders/:id/confirmDeliveredAtByClient", orderHanderApi.confirmDeliveredAtByClient)

	r.PUT(prefix+"/orders/:id/confirmDeliveredAtByStaff", orderHanderApi.confirmDeliveredAtByStaff)

	r.PUT(prefix+"/orders/:id/note", orderHanderApi.setNote)

	r.GET(prefix+"/orders/:id/checkSoldOutProductIds", orderHanderApi.checkSoldOutProductIds)

	r.GET(prefix+"/orders", orderHanderApi.findAll)

	r.GET(prefix+"/orders/paymentInfo", orderHanderApi.getPaymentInfo)

	r.GET(prefix+"/orders/:id/calcShipCost", orderHanderApi.calcShipCost)

}
