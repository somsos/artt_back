package orders

import (
	"log"
	"users_api/src/helpers"
	"users_api/src/product"
	"users_api/src/users"

	"github.com/gin-gonic/gin"
)

var dbHelper *helpers.DBHelper = nil
var emailSender *helpers.EmailSender = nil
var logger *log.Logger = nil
var constants helpers.Constants
var usrServ users.IUserService = users.UserService{}
var productDAO = product.ProductRepository{}

var apiHelper = helpers.ApiHelper{}
var orderServ = OrderService{}

func LinkDependencies(db *helpers.DBHelper, emailSenderIn *helpers.EmailSender, loggerIn *log.Logger, constantsIn helpers.Constants) {
	dbHelper = db
	emailSender = emailSenderIn
	logger = loggerIn
	constants = constantsIn
}

func AddApiRoutes(r *gin.Engine, prefix string) {

	orderHanderApi := OrderHandlerApi{}

	r.POST(prefix+"/orders", orderHanderApi.save)

	r.POST(prefix+"/orders/find", orderHanderApi.findByIds)

	r.DELETE(prefix+"/orders/:id", orderHanderApi.deleteById)

	r.GET(prefix+"/orders/findByUserLogged", orderHanderApi.findByUserLogged)

	r.PUT(prefix+"/orders/:id/confirmByClient", orderHanderApi.confirmByClient)

	r.PUT(prefix+"/orders/:id/confirmByStaff", orderHanderApi.confirmByStaff)

	r.GET(prefix+"/orders/:id/checkSoldOutProductIds", orderHanderApi.checkSoldOutProductIds)

	r.GET(prefix+"/orders", orderHanderApi.findAll)

	r.GET(prefix+"/orders/paymentInfo", orderHanderApi.getPaymentInfo)

}
