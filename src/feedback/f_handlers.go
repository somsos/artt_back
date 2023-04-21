package feedback

import (
	"net/http"
	"users_api/src/errorss"
	"users_api/src/helpers"

	"github.com/gin-gonic/gin"
)

type feedbackHandler struct {
	apiHelper *helpers.ApiHelper
	dao       *feedbackDAO
}

func (t feedbackHandler) save(c *gin.Context) {
	defer t.apiHelper.HandleApiError(c)
	toSave := t.fromRequest(c)
	saved := t.dao.save(toSave)
	c.JSON(http.StatusOK, &saved)
}

func (t feedbackHandler) fromRequest(c *gin.Context) (f feedback) {
	if err := c.ShouldBindJSON(&f); err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Product json bad format"})
	}
	return f
}
