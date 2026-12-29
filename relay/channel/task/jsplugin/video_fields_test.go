package jsplugin

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/plugins"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStudioVideoRelay(t *testing.T) {
	source, err := plugins.Source("sora")
	require.NoError(t, err)
	plugin, err := pluginruntime.NewRegistry().Register(source, pluginruntime.Options{})
	require.NoError(t, err)
	cases, err := os.ReadFile("video_cases.json")
	require.NoError(t, err)
	var rows []struct {
		Multipart bool
		Fields    map[string]any
		Files     []string
	}
	require.NoError(t, common.Unmarshal(cases, &rows))
	require.Len(t, rows, 35)
	for _, row := range rows {
		for _, ratio := range []string{"16:9", "9:16"} {
			model := row.Fields["model"].(string)
			if model == "muse-video" && ratio == "9:16" {
				continue
			}
			t.Run(model+"_"+ratio, func(t *testing.T) {
				expected := maps.Clone(row.Fields)
				if _, ok := expected["ratio"]; ok {
					expected["ratio"] = ratio
				}
				if _, ok := expected["aspect_ratio"]; ok {
					expected["aspect_ratio"] = ratio
				}
				if _, ok := expected["size"]; ok && ratio == "9:16" {
					expected["size"] = "720x1280"
				}
				if ratio == "9:16" && model == "minimax H3" {
					expected["image_urls"] = []any{"https://mock.invalid/ref.png"}
				}
				if ratio == "9:16" && strings.HasPrefix(model, "ch") {
					expected["references"] = map[string]any{"image": "https://mock.invalid/ref.png"}
				}
				raw := maps.Clone(expected)
				var input bytes.Buffer
				contentType := "application/json"
				if row.Multipart {
					w := multipart.NewWriter(&input)
					for k, v := range raw {
						require.NoError(t, w.WriteField(k, fmt.Sprint(v)))
					}
					for _, field := range row.Files {
						f, err := w.CreateFormFile(field, "test.png")
						require.NoError(t, err)
						_, err = f.Write([]byte("test"))
						require.NoError(t, err)
					}
					contentType = w.FormDataContentType()
					require.NoError(t, w.Close())
				} else {
					raw["unrelated_field"] = "must not leak"
					b, err := common.Marshal(raw)
					require.NoError(t, err)
					input.Write(b)
				}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest("POST", "/v1/videos", &input)
				c.Request.Header.Set("Content-Type", contentType)
				_, err := common.GetBodyStorage(c)
				require.NoError(t, err)
				defer common.CleanupBodyStorage(c)
				c.Request.Body = io.NopCloser(c.MustGet(common.KeyBodyStorage).(common.BodyStorage))
				info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeOpenAI, ChannelBaseUrl: "https://mock.invalid", UpstreamModelName: model}, TaskRelayInfo: &relaycommon.TaskRelayInfo{}, OriginModelName: model}
				a := New(plugin)
				a.Init(info)
				require.Nil(t, a.ValidateRequestAndSetAction(c, info))
				_, err = a.ExtractUsageFactsValidated(c, info)
				require.NoError(t, err)
				body, err := a.BuildRequestBody(c, info)
				require.NoError(t, err)
				url, err := a.BuildRequestURL(info)
				require.NoError(t, err)
				require.Equal(t, "https://mock.invalid/v1/videos", url)
				request := httptest.NewRequest("POST", url, body)
				require.NoError(t, a.BuildRequestHeader(c, request, info))
				// Dispatch only to this in-process upstream, never over the network.
				upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					actual := map[string]any{}
					if len(row.Files) > 0 {
						require.NoError(t, r.ParseMultipartForm(1048576))
						defer r.MultipartForm.RemoveAll()
						for k, v := range r.PostForm {
							actual[k] = v[0]
						}
						for _, k := range row.Files {
							require.Len(t, r.MultipartForm.File[k], 1)
						}
					} else {
						b, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						require.NoError(t, common.Unmarshal(b, &actual))
					}
					require.NotContains(t, actual, "unrelated_field")
					for k, v := range expected {
						require.Equal(t, v, actual[k], k)
					}
				})
				upstream.ServeHTTP(httptest.NewRecorder(), request)
			})
		}
	}
}
