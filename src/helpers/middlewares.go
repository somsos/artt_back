package helpers

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nanmu42/gzip"
	"github.com/sirupsen/logrus"
)

var idRequest = 0

func LogRequestsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()
		idRequest++

		info := RequestInfo{}
		info.IdRequest = idRequest
		info.getRequestInfoFromRequestContext(c)

		isApi := strings.HasPrefix(c.Request.URL.Path, "/api/")
		isImage := strings.Contains(c.Request.URL.Path, "image")

		logrus.Info(fmt.Sprintf("####################### Start Request Id %d #######################", info.IdRequest))
		if isApi && !isImage {
			info.LogApiRequest()
		} else {
			info.LogBrowserRequest()
		}

		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		logrus.Info("====")
		c.Next()

		info.GetRequestResponseInfoFromRequestContext(c, t, blw)
		if isApi && !isImage {
			info.LogApiResponse()
		} else {
			info.LogBrowserResponse()
		}
		logrus.Info(fmt.Sprintf("####################### End Request Id %d #######################\n\n", idRequest))
	}
}

func SetCacheToStaticMiddleware(constants Constants) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		isAdminSPAContent := strings.HasPrefix(path, "/admin/")
		if isAdminSPAContent {
			isAdminSPAContent = isNotAdminRoot(path)
		}
		isStaticResources := strings.HasPrefix(path, "/static")
		isOutOfAPI := !strings.HasPrefix(path, "/api")

		if isAdminSPAContent || isStaticResources {
			//keep first the header adds and then the setup of gzip, otherwise the headers will be deleted
			c.Writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			gzip.DefaultHandler().Gin(c)
		} else if isOutOfAPI {
			gzip.DefaultHandler().Gin(c)
		}
	}
}

func RedirectToWWW(constants Constants) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Split(c.Request.Host, ".")
		if parts[0] != "www" {
			logrus.Info("Redirect no-www to www")
			// don't forgget that constants.Url already have the www
			redirectTo := "https://" + constants.Url + ":" + constants.Port + c.Request.URL.Path
			toRender := "<!DOCTYPE html><html><script> location.href = '" + redirectTo + "'; </script><body>Redirect...</body></html>"
			data := []byte(toRender)
			c.Data(http.StatusPermanentRedirect, "text/html", data)
			c.Abort()
		}

		//
	}
}

func isNotAdminRoot(path string) bool {
	var err error = nil
	var result bool = false
	start := strings.LastIndex(path, "/")
	if start != -1 {
		endpoint := path[start+1:]
		result, err = regexp.Match(`\w{1,}`, []byte(endpoint))
		if err != nil {
			return false
		}
	}
	return result
}
