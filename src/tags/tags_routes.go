package tags

import "github.com/gin-gonic/gin"

func AddApiRoutes(r *gin.Engine, prefix string) {
	r.GET(prefix+"/tags", tagsApi.findAll)
	r.POST(prefix+"/tags", tagsApi.save)
	r.DELETE(prefix+"/tags/:id", tagsApi.delete)
}
