package product

import (
	"net/http"
	"users_api/src/errorss"

	"github.com/gin-gonic/gin"
)

type IProductSsrHadler interface {
	findAll(c *gin.Context)
	findDetails(c *gin.Context)
}

type ProductSsrHadler struct {
}

func (ProductSsrHadler) findAll(c *gin.Context) {
	defer apiHelper.HandleSSRError(c)
	allProducts := productServ.FindAllProductResume(false)
	allProductsJSONLD := ProductModelToArrayJSONLD(*allProducts)

	c.HTML(http.StatusOK, "product-list", gin.H{"PRODUCTS_JSONLD": allProductsJSONLD.Val})

}

func (ProductSsrHadler) findDetails(c *gin.Context) {
	defer apiHelper.HandleSSRError(c)
	id := apiHelper.GetLastNumberInParam(c, "name")
	productDetails := productServ.findById(id)
	if !productDetails.IsHidden.IsZero() || !productDetails.IsHiddenAdmin.IsZero() {
		panic(errorss.ErrorResponseModel{HttpStatus: 404, Cause: "Producto no encontrado o sin visibilidad"})
	}
	productDetailsLDJson := ProductModelToJSONLD(productDetails, false)
	data := gin.H{
		"PRODUCT": productDetailsLDJson,
	}
	c.HTML(http.StatusOK, "product-details", data)
}
