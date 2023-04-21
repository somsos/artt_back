package main

import (
	"os"
	"users_api/src/blog"
	"users_api/src/feedback"
	"users_api/src/helpers"
	"users_api/src/home"
	"users_api/src/orders"
	"users_api/src/product"
	"users_api/src/tags"
	"users_api/src/users"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {

	//Get enviroment
	constants := helpers.Constants{}
	constants.LoadConstants()
	constants.AdminUserId = 79

	//Create module dependencies

	//log
	logrus.SetOutput(os.Stdout)
	logrus.SetFormatter(&helpers.MyFormatter{TextFormatter: logrus.TextFormatter{
		FullTimestamp:          true,
		TimestampFormat:        "2006-01-02 15:04:05",
		ForceColors:            true,
		DisableLevelTruncation: true,
	}})
	logrus.SetLevel(logrus.DebugLevel)
	//-----log

	dbHelper := &helpers.DBHelper{}
	dbHelper.Connect(constants)

	var emailSender *helpers.EmailSender = helpers.NewEmailSender(constants)

	//Pass dependencies to modules
	apiHelper := &helpers.ApiHelper{}
	users.LinkDependencies(dbHelper)
	product.LinkDependencies(dbHelper, constants)
	blog.LinkDependencies(dbHelper, constants)
	orders.LinkDependencies(dbHelper, emailSender, constants)
	home.LinkDependencies(&constants, dbHelper)
	tags.LinkDependencies(dbHelper, apiHelper, users.UserService{})
	feedback.LinkDependencies(dbHelper, apiHelper)

	gin.SetMode(gin.DebugMode)

	router := gin.New()
	//gin.DisableConsoleColor()
	router.SetTrustedProxies(nil)
	router.Use(helpers.LogRequestsMiddleware())

	//Setup static server
	router.Use(helpers.SetCacheToStaticMiddleware(constants))

	//redirect no-www to www
	router.Use(helpers.RedirectToWWW(constants))

	router.Static("/admin", "./public/admin-spa")
	router.Static(constants.StaticFolder, "./public/static")

	//Setup Cors
	router.Use(helpers.CorsConf)

	//Setup Api
	users.AddApiRoutes(router, constants.ApiPrefix)
	product.AddApiRoutes(router, constants.ApiPrefix)
	blog.AddApiRoutes(router, constants.ApiPrefix)
	orders.AddApiRoutes(router, constants.ApiPrefix)
	tags.AddApiRoutes(router, constants.ApiPrefix)
	feedback.AddApiRoutes(router, constants.ApiPrefix)

	//Setup server side rendering
	templates := []helpers.TemplateModel{}
	templates = append(templates, helpers.CommonTemplates...)

	//specific templates
	product.AddSsrRoutes(router, &templates)
	blog.AddSsrRoutes(router, &templates)
	home.AddSsrRoutes(router, &templates)
	router.HTMLRender = helpers.CreateHTMLRenderHelper(templates, constants)

	url := constants.Domain + ":" + constants.Port

	if constants.Env == "dev" {
		router.Run(url)
	} else {
		router.RunTLS(url, constants.SslInfo.Cert, constants.SslInfo.Key)
	}

}
