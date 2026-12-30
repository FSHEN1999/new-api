package helper

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
)

var studioDimensions = regexp.MustCompile(`^([0-9]{1,5})[xX]([0-9]{1,5})$`)

// Only apply Studio's pixel contract to its known model aliases. Native
// providers can also use named resolution tiers instead of pixel dimensions.
func validateStudioImage(model, size, quality string) error {
	switch model {
	case "gpt-image-2", "gpt-image-2.5", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst", "gpt-image-2.6-flare", "gpt-image-2.6-sunburst",
		"gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview", "gemini-nano-banana-2.1", "gemini-nano-banana-3",
		"muse-image", "muse-image-cdn", "muse-image-r2", "grok-imagine-image-2.0", "seedream-5.0-pro", "seedream-5.5", "seedream-5.5-b":
	default:
		return nil
	}
	switch strings.ToLower(quality) {
	case "", "auto", "low", "medium", "high", "standard", "hd":
	default:
		return fmt.Errorf("%s: invalid image quality", model)
	}
	switch strings.ToLower(size) {
	case "", "auto", "1k", "2k", "4k":
		return nil
	}
	parts := studioDimensions.FindStringSubmatch(size)
	if parts == nil {
		return fmt.Errorf("%s: invalid image size, use WIDTHxHEIGHT", model)
	}
	w, _ := strconv.Atoi(parts[1])
	h, _ := strconv.Atoi(parts[2])
	if w%16 != 0 || h%16 != 0 || max(w, h) > 3840 || max(w, h) > 3*min(w, h) || w*h < 655360 || w*h > 8294400 {
		return fmt.Errorf("%s: invalid image dimensions, use multiples of 16, max edge 3840, aspect ratio up to 3:1 and 655360–8294400 pixels", model)
	}
	if model == "seedream-5.5-b" && w == 2160 && h == 3840 {
		return fmt.Errorf("seedream-5.5-b 不支持 2160×3840，请改用 2K 或自动尺寸")
	}
	return nil
}

func validateStudioAudio(req *dto.GeneralOpenAIRequest) error {
	speech := false
	switch req.Model {
	case "doubao-seed-audio-1-5-261128", "doubao-seed-audio-1-5-cankaosheng":
		speech = true
	case "minimax-music-2.5", "minimax-music-2.5+", "suno-v4.5", "suno-v6":
	default:
		return nil
	}
	for i := len(req.Messages) - 1; i >= 0; i-- {
		msg := req.Messages[i]
		if msg.Role != "user" {
			continue
		}
		text, ok := msg.Content.(string)
		if !ok {
			// Leave native multimodal content to the provider.
			if parts, ok := msg.Content.([]any); ok && len(parts) > 0 {
				return nil
			}
			break
		}
		text = strings.TrimSpace(text)
		if text == "" || text == "null" || text == "[]" {
			break
		}
		if !strings.HasPrefix(text, "{") {
			return nil
		}
		var body struct {
			Prompt, Style, Lyrics string
			Instrumental          bool
		}
		if err := common.Unmarshal([]byte(text), &body); err != nil {
			return fmt.Errorf("%s: invalid audio parameters", req.Model)
		}
		if speech && strings.TrimSpace(body.Prompt) != "" || !speech && (strings.TrimSpace(body.Style) != "" || !body.Instrumental && strings.TrimSpace(body.Lyrics) != "") {
			return nil
		}
		break
	}
	if speech {
		return fmt.Errorf("%s: 请填写朗读或配音内容", req.Model)
	}
	return fmt.Errorf("%s: 请填写歌词或风格，纯音乐需要风格描述", req.Model)
}
