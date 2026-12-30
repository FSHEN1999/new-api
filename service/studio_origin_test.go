package service

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStudioChannelOrigin(t *testing.T) {
	for _, tc := range []struct {
		status         int
		sent, replaced bool
		want           string
	}{
		{400, true, false, "channel"}, {422, true, false, "channel"}, {400, false, false, ""}, {400, true, true, ""}, {502, true, false, ""},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		resp := &http.Response{StatusCode: tc.status}
		if tc.sent {
			resp.Request = httptest.NewRequest("POST", "/v1/videos", nil)
		}
		err := errors.New("invalid size")
		RememberChannelRejection(c, resp, err)
		if tc.replaced {
			err = errors.New("invalid size")
		}
		WriteChannelOrigin(c, err)
		require.Equal(t, tc.want, c.Writer.Header().Get("X-New-API-Error-Origin"))
	}
}
