package service

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Track the error object, not just the request or HTTP status. Another attempt
// or a local billing error can replace a channel failure before presentation.
const studioResponseError = "studio.channel.response.error"

func RememberChannelRejection(c *gin.Context, resp *http.Response, failure any) {
	if failure != nil && resp != nil && resp.Request != nil && (resp.StatusCode == 400 || resp.StatusCode == 422) {
		c.Set(studioResponseError, failure)
	}
}

func WriteChannelOrigin(c *gin.Context, failure any) {
	if seen, ok := c.Get(studioResponseError); ok && seen == failure && !c.Writer.Written() {
		c.Header("X-New-API-Error-Origin", "channel")
	}
}
