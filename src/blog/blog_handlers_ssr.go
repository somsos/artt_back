package blog

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type IBlogSSRHandler interface {
	findAll(c *gin.Context)
	findById(c *gin.Context)
	findByMaker(c *gin.Context)
}

type BlogSSRHandler struct{}

func (BlogSSRHandler) findAll(c *gin.Context) {
	defer apiHelper.HandleApiError(c)

	var allBlogs = blogS.findAll(false)

	allBlogsJSONLD := BlogModelToArrayJSONLD(*allBlogs)

	c.HTML(http.StatusOK, "blog-list", gin.H{"BLOGS_JSONLD": allBlogsJSONLD.Val})

}

func (BlogSSRHandler) findByMaker(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	idMaker := apiHelper.GetLastNumberInParam(c, "name")
	maker := usrServ.FindById(uint(idMaker))
	makerBlogs := blogS.findByMaker(uint(idMaker))

	allBlogsJSONLD := BlogModelToArrayJSONLD(*makerBlogs)
	c.HTML(
		http.StatusOK,
		"blog-list",
		gin.H{
			"BLOGS_JSONLD": allBlogsJSONLD.Val,
			"MAKER":        maker.FullName,
		},
	)
}

func (BlogSSRHandler) findById(c *gin.Context) {
	defer apiHelper.HandleApiError(c)
	id := apiHelper.GetLastNumberInParam(c, "name")
	var finded = blogS.findById(id)
	blogS.addVisit(id)
	finded.Thumbnail = ""

	allBlogsJSONLD := BlogModelToJSONLDWrapped(*finded)

	c.HTML(http.StatusOK, "blog-details", gin.H{
		"BLOG_JSONLD": allBlogsJSONLD.Val,
	})

}
