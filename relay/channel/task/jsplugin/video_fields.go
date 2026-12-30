package jsplugin

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/gin-gonic/gin"
)

// Only supplement the legacy TaskSubmitReq. Dedicated protocol decoders own
// their body. Do not forward arbitrary input, headers, model or billing fields.
func (a *TaskAdaptor) readVideoFields(c *gin.Context) error {
	a.videoFields = nil
	if a.plugin.Meta.Key != "sora" || a.channelType() != constant.ChannelTypeOpenAI ||
		c.Request == nil || c.Request.Method != http.MethodPost || c.Request.URL.Path != "/v1/videos" {
		return nil
	}
	if req, ok := c.Get("task_request"); !ok || !isBasicTaskRequest(req) {
		return nil
	}
	fields := map[string]any{}
	scalar := []string{"ratio", "aspect_ratio", "resolution", "resolution_name"}
	switch {
	case strings.HasPrefix(c.ContentType(), "multipart/form-data"):
		input := map[string]any{}
		for _, k := range []string{"model", "seconds", "duration", "ratio", "aspect_ratio", "resolution", "resolution_name"} {
			if values, ok := c.Request.PostForm[k]; ok {
				if len(values) != 1 {
					return fmt.Errorf("duplicate video parameter: %s", k)
				}
				input[k] = values[0]
			}
		}
		if err := validateStudioVideo(input); err != nil {
			return err
		}
		// Gin already parsed the form. Leave file forwarding to the plugin.
		for _, key := range scalar {
			if value := c.Request.PostForm.Get(key); value != "" {
				fields[key] = value
			}
		}
	case c.ContentType() == "application/json":
		var input map[string]any
		if err := common.UnmarshalBodyReusable(c, &input); err != nil {
			return err
		}
		if err := validateStudioVideo(input); err != nil {
			return err
		}
		for _, key := range scalar {
			if value, ok := input[key].(string); ok && value != "" {
				fields[key] = value
			}
		}
		for _, key := range []string{"image_urls", "audio_urls", "video_urls"} {
			if values, ok := input[key].([]any); ok {
				fields[key] = values
			}
		}
		for _, key := range []string{"references", "frames"} {
			if values, ok := input[key].(map[string]any); ok {
				fields[key] = values
			}
		}
	}
	a.videoFields = fields
	return nil
}
