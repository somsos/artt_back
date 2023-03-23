package home

import (
	"net/http"
	"users_api/src/blog"
	"users_api/src/errorss"
	"users_api/src/helpers"
	"users_api/src/product"

	"github.com/gin-gonic/gin"
)

type HomeSSRHandler struct{}

func (HomeSSRHandler) home(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	allProducts := productServ.FindAllProductResume(true)
	allProductsJSONLD := product.ProductModelToArrayJSONLD(*allProducts)

	var allBlogs = blogS.FindOnHomeScreen()
	allBlogsJSONLD := blog.BlogModelToArrayJSONLD(*allBlogs)

	c.HTML(
		http.StatusOK,
		"home",
		gin.H{
			"PRODUCTS_JSONLD": allProductsJSONLD.Val,
			"BLOGS_JSONLD":    allBlogsJSONLD.Val,
			"LOCALBUS_JSONLD": localInfoLDJson,
		})

}

func (HomeSSRHandler) generalInfo(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	c.HTML(
		http.StatusOK,
		"general-info",
		gin.H{
			"LOCALBUS_JSONLD": localInfoLDJson,
		})
}

func (HomeSSRHandler) getPostalCode(c *gin.Context) {

	defer apiHelper.HandleApiError(c)

	cp := c.Param("cp")

	place := helpers.Place{Code: cp}
	err := place.GetByCP()
	if err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: err.Error()})
	}

	c.JSON(http.StatusOK, &place)

}

type BrowserLog struct {
	Id                   uint   `json:"id"`
	IdUser               uint   `json:"idUser"`
	Name                 string `json:"name"`
	IdBrowser            string `json:"idBrowser"`
	Url                  string `json:"url"`
	BrowserName          string `json:"browserName"`
	Os                   string `json:"os"`
	CreatedAt            string `json:"createdAt"`
	LastMoveTime         string `json:"lastMoveTime"`
	LastMoveName         string `json:"lastMoveName"`
	SecondsSinceLastMove uint   `json:"secondsSinceLastMove"`
}

func (BrowserLog) TableName() string {
	return "browser_logs"
}

func (l *BrowserLog) fromRequest(c *gin.Context) {
	if err := c.ShouldBindJSON(&l); err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "bad order json format"})
	}
}

func (l *BrowserLog) save() {
	tx := dbHelper.DB.Create(l)
	if tx.Error != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 500, Cause: "Error saving browser log: " + tx.Error.Error()})
	}
}

func (l *BrowserLog) showAsJson(c *gin.Context) {
	if l != nil {
		c.JSON(http.StatusOK, l)
	} else {
		c.JSON(http.StatusNotFound, errorss.ErrorResponseModel{HttpStatus: 404, Cause: "orders not found"})
	}
}

func (HomeSSRHandler) saveBrowserLog(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	logReceived := BrowserLog{}
	logReceived.fromRequest(c)
	logReceived.save()
	logReceived.showAsJson(c)
}
