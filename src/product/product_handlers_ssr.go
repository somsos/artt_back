package product

import (
	"net/http"
	"users_api/src/errorss"

	"github.com/gin-gonic/gin"
)

type IProductSsrHadler interface {
	findAll(c *gin.Context)
	findDetails(c *gin.Context)
	findByMaker(c *gin.Context)
}

type ProductSsrHadler struct {
}

func (ProductSsrHadler) findAll(c *gin.Context) {
	defer apiHelper.HandleSSRError(c)
	allProducts := productServ.FindAllProductResume(false)
	allProductsJSONLD := ProductModelToArrayJSONLD(*allProducts)

	c.HTML(
		http.StatusOK, "product-list",
		gin.H{
			"PRODUCTS_JSONLD": allProductsJSONLD.Val,
			"MAKER":           "",
		},
	)
}

func (ProductSsrHadler) findDetails(c *gin.Context) {
	defer apiHelper.HandleSSRError(c)
	id := apiHelper.GetLastNumberInParam(c, "name")
	productDetails := productServ.findById(id)
	productServ.addVisit(id)
	if !productDetails.IsHidden.IsZero() || !productDetails.IsHiddenAdmin.IsZero() {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Producto no encontrado o sin visibilidad"})
	}
	productDetailsLDJson := ProductModelToJSONLD(productDetails, false)
	data := gin.H{
		"PRODUCT": productDetailsLDJson,
	}
	c.HTML(http.StatusOK, "product-details", data)
}

func (ProductSsrHadler) findByMaker(c *gin.Context) {
	defer apiHelper.HandleSSRError(c)
	id := uint(apiHelper.GetLastNumberInParam(c, "name"))

	maker := usrServ.FindById(id)

	productsOfMaker := productServ.findByManufacturer(id)
	productsOfMakerJSONLD := ProductModelToArrayJSONLD(*productsOfMaker)

	c.HTML(
		http.StatusOK,
		"product-list",
		gin.H{
			"PRODUCTS_JSONLD": productsOfMakerJSONLD.Val,
			"MAKER":           maker.Nickname,
		},
	)
}
