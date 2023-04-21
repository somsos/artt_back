package feedback

import "github.com/gin-gonic/gin"

func AddApiRoutes(r *gin.Engine, prefix string) {
	r.POST(prefix+"/feedback", fHandler.save)
}
