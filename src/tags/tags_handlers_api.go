package tags

import (
	"net/http"
	"users_api/src/errorss"
	"users_api/src/helpers"
	"users_api/src/users"

	"github.com/gin-gonic/gin"
)

type tagsApiHandler struct {
	repo      tagsDBRepository
	apiHelper *helpers.ApiHelper
	usrServ   users.IUserService
}

func (t tagsApiHandler) findAll(c *gin.Context) {
	defer t.apiHelper.HandleApiError(c)
	all := t.repo.findAll()
	c.JSON(http.StatusOK, &all)
}

func (t tagsApiHandler) save(c *gin.Context) {
	defer t.apiHelper.HandleApiError(c)

	token := t.apiHelper.GetRequiredToken(c)
	if !t.usrServ.CheckRol([]string{"products", "admin"}, token) {
		panic(errorss.UnAuthUser)
	}

	tagToSave := t.fromRequest(c)
	saved := t.repo.save(tagToSave)
	c.JSON(http.StatusOK, &saved)
}

func (t tagsApiHandler) delete(c *gin.Context) {
	defer t.apiHelper.HandleApiError(c)

	id := t.apiHelper.GetUIntParam(c, "id")

	token := t.apiHelper.GetRequiredToken(c)
	if !t.usrServ.CheckRol([]string{"products", "admin"}, token) {
		panic(errorss.UnAuthUser)
	}

	toDel := Tag{Id: id}
	deleted := t.repo.delete(toDel)
	c.JSON(http.StatusOK, &deleted)
}

func (t tagsApiHandler) fromRequest(c *gin.Context) (tag Tag) {
	if err := c.ShouldBindJSON(&tag); err != nil {
		panic(errorss.ErrorResponseModel{HttpStatus: 400, Cause: "Product json bad format"})
	}
	return tag
}
