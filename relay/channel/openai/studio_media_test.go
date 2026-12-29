package openai

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// The fixtures are synthetic Studio inputs captured before the gateway.
// Parse the outbound body in memory, without contacting a provider.
func TestStudioMediaRelay(t *testing.T) {
	data, err := os.ReadFile("testdata/studio_media.json")
	require.NoError(t, err)
	var cases []struct {
		Group  int
		Route  string
		Fields map[string]any
	}
	require.NoError(t, common.Unmarshal(data, &cases))
	require.Len(t, cases, 54)
	for _, tc := range cases {
		model := tc.Fields["model"].(string)
		t.Run(fmt.Sprintf("%d/%s/%s", tc.Group, model, tc.Route), func(t *testing.T) {
			var input bytes.Buffer
			contentType := "application/json"
			mode := relayconstant.RelayModeImagesGenerations
			if tc.Route == "/v1/images/edits" {
				mode = relayconstant.RelayModeImagesEdits
				w := multipart.NewWriter(&input)
				for k, v := range tc.Fields {
					require.NoError(t, w.WriteField(k, fmt.Sprint(v)))
				}
				f, err := w.CreateFormFile("image", "ref.png")
				require.NoError(t, err)
				_, err = io.WriteString(f, "mock-image")
				require.NoError(t, err)
				require.NoError(t, w.Close())
				contentType = w.FormDataContentType()
			} else {
				if tc.Route == "/v1/chat/completions" {
					mode = relayconstant.RelayModeChatCompletions
				}
				b, err := common.Marshal(tc.Fields)
				require.NoError(t, err)
				input.Write(b)
			}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", tc.Route, &input)
			c.Request.Header.Set("Content-Type", contentType)
			defer common.CleanupBodyStorage(c)
			info := &relaycommon.RelayInfo{RelayMode: mode, RequestURLPath: tc.Route, OriginModelName: model,
				ChannelMeta: &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeOpenAI, UpstreamModelName: model, ChannelBaseUrl: "https://mock.invalid"}}
			a := &Adaptor{}
			a.Init(info)
			var out any
			if mode == relayconstant.RelayModeChatCompletions {
				mapping, err := common.Marshal(map[string]string{model: "suno_music"})
				require.NoError(t, err)
				c.Set("model_mapping", string(mapping))
				req, err := helper.GetAndValidateTextRequest(c, mode)
				require.NoError(t, err)
				require.NoError(t, helper.ModelMappedHelper(c, info, req))
				out, err = a.ConvertOpenAIRequest(c, info, req)
				require.NoError(t, err)
			} else {
				req, err := helper.GetAndValidOpenAIImageRequest(c, mode)
				require.NoError(t, err)
				if c.Request.MultipartForm != nil {
					defer c.Request.MultipartForm.RemoveAll()
				}
				require.NoError(t, helper.ModelMappedHelper(c, info, req))
				out, err = a.ConvertImageRequest(c, info, *req)
				require.NoError(t, err)
			}
			url, err := a.GetRequestURL(info)
			require.NoError(t, err)
			require.Equal(t, "https://mock.invalid"+tc.Route, url)
			actual := map[string]any{}
			if mode == relayconstant.RelayModeImagesEdits {
				req := httptest.NewRequest("POST", url, out.(io.Reader))
				req.Header.Set("Content-Type", c.Request.Header.Get("Content-Type"))
				require.NoError(t, req.ParseMultipartForm(1<<20))
				defer req.MultipartForm.RemoveAll()
				f, _, err := req.FormFile("image")
				require.NoError(t, err)
				defer f.Close()
				b, err := io.ReadAll(f)
				require.NoError(t, err)
				require.Equal(t, "mock-image", string(b))
				for k, v := range req.PostForm {
					actual[k] = v[0]
				}
			} else {
				raw, err := common.Marshal(out)
				require.NoError(t, err)
				require.NoError(t, common.Unmarshal(raw, &actual))
			}
			for k, v := range tc.Fields {
				if mode == relayconstant.RelayModeChatCompletions && k == "model" {
					v = "suno_music"
				}
				require.Equal(t, v, actual[k], k)
			}
		})
	}
}
