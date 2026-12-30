package openai

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A provider may change supported combinations without a Studio release.
// Exercise the same request against both answers from a loopback channel.
func TestStudioImageUpstreamDecides(t *testing.T) {
	const route = "/v1/images/generations"
	const model = "seedream-5.5-b"
	const input = `{"model":"seedream-5.5-b","prompt":"test","quality":"high","size":"2160x3840","n":1}`
	for _, status := range []int{400, 200} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				assert.Equal(t, route, r.URL.Path)
				raw, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				var got map[string]any
				assert.NoError(t, common.Unmarshal(raw, &got))
				assert.Equal(t, model, got["model"])
				assert.Equal(t, "2160x3840", got["size"])
				assert.Equal(t, "high", got["quality"])
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				if status == 400 {
					io.WriteString(w, `{"error":{"message":"mock channel dimensions rejected","type":"invalid_request_error"}}`)
					return
				}
				io.WriteString(w, `{"data":[]}`)
			}))
			defer upstream.Close()
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", route, bytes.NewBufferString(input))
			c.Request.Header.Set("Content-Type", "application/json")
			defer common.CleanupBodyStorage(c)
			info := &relaycommon.RelayInfo{RelayMode: relayconstant.RelayModeImagesGenerations, RequestURLPath: route, OriginModelName: model,
				ChannelMeta: &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeOpenAI, UpstreamModelName: model, ChannelBaseUrl: upstream.URL}}
			a := &Adaptor{}
			a.Init(info)
			req, err := helper.GetAndValidOpenAIImageRequest(c, info.RelayMode)
			require.NoError(t, err)
			require.NoError(t, helper.ModelMappedHelper(c, info, req))
			out, err := a.ConvertImageRequest(c, info, *req)
			require.NoError(t, err)
			raw, err := common.Marshal(out)
			require.NoError(t, err)
			result, err := a.DoRequest(c, info, bytes.NewReader(raw))
			require.NoError(t, err)
			resp := result.(*http.Response)
			defer resp.Body.Close()
			require.Equal(t, int32(1), calls.Load())
			require.Equal(t, status, resp.StatusCode)
			if status == 400 {
				failure := service.RelayErrorHandler(c.Request.Context(), resp, false)
				service.RememberChannelRejection(c, resp, failure)
				service.WriteChannelOrigin(c, failure)
				require.Equal(t, "channel", c.Writer.Header().Get("X-New-API-Error-Origin"))
				require.Equal(t, status, failure.StatusCode)
				require.Contains(t, failure.Error(), "mock channel dimensions rejected")
			}
		})
	}
}
