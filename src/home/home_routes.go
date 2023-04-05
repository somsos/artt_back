package home

import (
	"users_api/src/blog"
	"users_api/src/helpers"
	"users_api/src/product"

	"github.com/gin-gonic/gin"
)

var apiHelper = helpers.ApiHelper{}
var productServ = product.ProductService{}
var blogS blog.IBlogService = blog.BlogService{}
var localInfoLDJson = LocalBusinessLDJSON{}
var constants *helpers.Constants
var dbHelper *helpers.DBHelper = nil

func LinkDependencies(constantsIn *helpers.Constants, dbHelperIn *helpers.DBHelper) {
	constants = constantsIn
	localInfoLDJson.readFromLocalFile(&localInfoLDJson)
	constantsIn.SiteName = localInfoLDJson.Name
	dbHelper = dbHelperIn
}

func AddSsrRoutes(r *gin.Engine, tModels *[]helpers.TemplateModel) {
	homeSSRHandler := HomeSSRHandler{}

	r.GET("/", homeSSRHandler.home)
	r.GET("/informacion-general", homeSSRHandler.generalInfo)
	r.GET("/fabricantes", homeSSRHandler.findAllManufactures)

	r.GET("/postalCode/:cp", homeSSRHandler.getPostalCode)
	r.POST("/api/browser_logs", homeSSRHandler.saveBrowserLog)
	r.GET("/api/browser_logs", homeSSRHandler.findPage)

	templatesH := []helpers.TemplateModel{
		{
			Name:       "home",
			PagePath:   "templates/home.gohtml",
			LayoutPath: helpers.LAYOUT_A,
		},
		{
			Name:       "general-info",
			PagePath:   "templates/general-info.gohtml",
			LayoutPath: helpers.LAYOUT_A,
		},
		{
			Name:       "manufacturers-page",
			PagePath:   "templates/manufacturers-page.gohtml",
			LayoutPath: helpers.LAYOUT_A,
		},
	}
	*tModels = append(*tModels, templatesH...)
}
