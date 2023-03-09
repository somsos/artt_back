package helpers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type RequestInfo struct {
	IdRequest       int
	RemoteIp        string
	Path            string
	Method          string
	Headers         string
	IdUser          string
	Body            string
	LatencySec      float64
	ResponseStatus  int
	ResponseHeaders string
	ResponseBody    string
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (rInfo *RequestInfo) getRequestInfoFromRequestContext(c *gin.Context) {

	rInfo.RemoteIp = c.RemoteIP()
	rInfo.Path = c.Request.URL.Path
	rInfo.Method = c.Request.Method

	if len(c.Request.Header) > 0 {
		headers, _ := json.Marshal(c.Request.Header)
		rInfo.Headers = string(headers)
		token := c.Request.Header.Get("Token")
		if token != "" {
			tP := strings.Split(token, ".")
			if len(tP) == 3 {
				jwtDataRaw := tP[1]
				jwtDataRawData, _ := base64.StdEncoding.DecodeString(jwtDataRaw)
				jwtDataString := string(jwtDataRawData)
				jwtData := map[string]string{}
				json.Unmarshal([]byte(jwtDataString), &jwtData)
				user, ok := jwtData["jti"]
				if ok {
					rInfo.IdUser = user
				} else {
					logrus.Warn("Second try getting user id in token")
					jwtDataString = jwtDataString + "\"}"
					json.Unmarshal([]byte(jwtDataString), &jwtData)
					user2, ok2 := jwtData["jti"]
					if ok2 {
						rInfo.IdUser = user2
					} else {
						rInfo.IdUser = jwtDataString
						logrus.Error("Error Getting user token")
					}

				}
			}
		}
	}

	body, _ := ioutil.ReadAll(c.Request.Body)
	rInfo.Body = string(body)
	c.Request.Body = ioutil.NopCloser(bytes.NewReader(body))

}

func (rInfo *RequestInfo) GetRequestResponseInfoFromRequestContext(c *gin.Context, startTime time.Time, bw *bodyLogWriter) {
	rInfo.LatencySec = time.Since(startTime).Seconds()
	rInfo.ResponseStatus = c.Writer.Status()

	mapHeaders := c.Writer.Header()
	if len(mapHeaders) > 0 {
		jsonHeaders, _ := json.Marshal(mapHeaders)
		rInfo.ResponseHeaders = string(jsonHeaders)
	}
	body := bw.body.String()
	rInfo.ResponseBody = body
}

func (info *RequestInfo) LogApiRequest() {
	logrus.Info(fmt.Sprintf("Request(%d) Ip: %s", info.IdRequest, info.RemoteIp))
	logrus.Info(fmt.Sprintf("Request(%d) Url: %s", info.IdRequest, info.Path))
	logrus.Info(fmt.Sprintf("Request(%d) Method: %s", info.IdRequest, info.Method))
	logrus.Info(fmt.Sprintf("Request(%d) Headers %s", info.IdRequest, info.Headers))
	logrus.Info(fmt.Sprintf("Request(%d) User %s", info.IdRequest, info.IdUser))
	logrus.Info(fmt.Sprintf("Request(%d) Body %s", info.IdRequest, info.Body))
}

func (info *RequestInfo) LogBrowserRequest() {
	logrus.Debug(fmt.Sprintf("Request(%d) Ip: %s", info.IdRequest, info.RemoteIp))
	logrus.Debug(fmt.Sprintf("Request(%d) Url: %s", info.IdRequest, info.Path))
	logrus.Debug(fmt.Sprintf("Request(%d) Method: %s", info.IdRequest, info.Method))
	logrus.Debug(fmt.Sprintf("Request(%d) Headers %s", info.IdRequest, info.Headers))
}

func (info *RequestInfo) LogApiResponse() {
	logrus.Info(fmt.Sprintf("Request(%d) Latency: %fs", idRequest, info.LatencySec))
	statusLog := fmt.Sprintf("Request(%d) Response Status: %d", idRequest, info.ResponseStatus)
	if info.ResponseStatus < 399 {
		logrus.Info(statusLog)
	} else if info.ResponseStatus > 399 && info.ResponseStatus < 499 {
		logrus.Warn(statusLog)
	} else if info.ResponseStatus > 499 {
		logrus.Warn(statusLog)
	}
	logrus.Info(fmt.Sprintf("Request(%d) Response Headers %s", idRequest, info.ResponseHeaders))
	logrus.Info(fmt.Sprintf("Request(%d) Response Body %s", idRequest, info.ResponseBody))
}

func (info *RequestInfo) LogBrowserResponse() {
	logrus.Debug(fmt.Sprintf("Request(%d) Latency: %fs", idRequest, info.LatencySec))
	statusLog := fmt.Sprintf("Request(%d) Response Status: %d", idRequest, info.ResponseStatus)
	if info.ResponseStatus < 399 {
		logrus.Debug(statusLog)
	} else if info.ResponseStatus > 399 && info.ResponseStatus < 499 {
		logrus.Warn(statusLog)
	} else if info.ResponseStatus > 499 {
		logrus.Warn(statusLog)
	}
	logrus.Debug(fmt.Sprintf("Request(%d) Response Headers %s", idRequest, info.ResponseHeaders))
}
