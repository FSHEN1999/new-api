package jsplugin

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type studioVideoRule struct {
	qualities              string
	minSeconds, maxSeconds int
	ratios                 string
}

func studioRule(model string) studioVideoRule {
	const wide = "16:9 9:16"
	const normal = wide + " 1:1 3:4 4:3"
	switch model {
	case "1311-seedance-2-5-480p", "ch0107-sd-2.5-480p":
		return studioVideoRule{"480", 4, 30, normal + " 21:9 3:2 2:3"}
	case "1311-seedance-2-5-720p", "ch0107-sd-2.5-720p", "ch0108-sd-2.5-720p", "ch1307-sd-2.5-720p":
		return studioVideoRule{"720", 4, 30, normal + " 21:9 3:2 2:3"}
	case "ch0101-sd-2.0-480p", "ch0112-sd-2.0-480p-fast", "ch0113-sd-2.0-480p-mini", "ch1306-sd-2.0-480p", "ch1309-sd-2.0-480p", "minimax H3":
		return studioVideoRule{"480", 4, 15, normal + " 21:9 3:2 2:3"}
	case "ch0101-sd-2.0-720p":
		return studioVideoRule{"720", 5, 15, normal + " 21:9 3:2 2:3"}
	case "ch0102-sd-2.0-1080p":
		return studioVideoRule{"1080", 4, 15, normal + " 21:9 3:2 2:3"}
	case "ch0102-sd-2.0-720p", "ch0112-sd-2.0-720p-fast", "ch0113-sd-2.0-720p-mini", "ch1306-sd-2.0-720p", "ch1308-sd-2.0-720p", "ch1309-sd-2.0-720p":
		return studioVideoRule{"720", 4, 15, normal + " 21:9 3:2 2:3"}
	case "grok-imagine-video":
		return studioVideoRule{"720 480", 1, 15, normal}
	case "grok-imagine-video-1.5":
		return studioVideoRule{"720 480 1080", 1, 15, normal}
	case "grok-imagine-video-1.5-6s", "grok-imagine-video-6s":
		return studioVideoRule{"720 480", 6, 6, normal}
	case "grok-video-3":
		return studioVideoRule{"720", 6, 10, wide}
	case "grok-video-3.5":
		return studioVideoRule{"720 480", 1, 15, wide}
	case "minimax H3 768 Spica":
		return studioVideoRule{"768", 15, 15, wide}
	case "minimax H3-self":
		return studioVideoRule{"480 768", 1, 15, wide}
	case "minimax-h3-1080P":
		return studioVideoRule{"1080", 4, 15, wide}
	case "minimax-h3-2K":
		return studioVideoRule{"1440", 4, 15, wide}
	case "minimax-h3-4K":
		return studioVideoRule{"2160", 4, 15, wide}
	case "minimax-h3-768P":
		return studioVideoRule{"768", 4, 15, wide}
	case "minimax-h3-chovy", "minimax-H3-super":
		return studioVideoRule{"480 768 1088 1440", 15, 15, wide}
	case "muse-video":
		return studioVideoRule{"720", 1, 15, ""}
	}
	return studioVideoRule{}
}

// Validate the original fields before TaskSubmitReq can drop fractional
// durations. Sora size is a transport size, independent of resolution_name.
func validateStudioVideo(input map[string]any) error {
	model, _ := input["model"].(string)
	rule := studioRule(model)
	if rule.minSeconds == 0 {
		return nil
	}
	var seconds int
	for _, k := range []string{"seconds", "duration"} {
		v, exists := input[k]
		if !exists {
			continue
		}
		n, err := strconv.Atoi(fmt.Sprint(v))
		if err != nil || n < rule.minSeconds || n > rule.maxSeconds || seconds != 0 && n != seconds || model == "grok-video-3" && n != 6 && n != 10 {
			if model == "grok-video-3" {
				return fmt.Errorf("%s 仅支持 6 或 10 秒", model)
			}
			return fmt.Errorf("%s 视频时长必须是 %d–%d 秒的整数，时长字段须一致", model, rule.minSeconds, rule.maxSeconds)
		}
		seconds = n
	}
	var quality string
	for _, k := range []string{"resolution", "resolution_name"} {
		v, exists := input[k]
		if !exists {
			continue
		}
		q := strings.ToLower(fmt.Sprint(v))
		if model == "minimax H3-self" {
			q = strings.TrimSuffix(strings.TrimSuffix(q, "横"), "竖")
		}
		switch q {
		case "2k":
			q = "1440"
		case "4k":
			q = "2160"
		default:
			q = strings.TrimSuffix(q, "p")
		}
		if model == "muse-video" || !slices.Contains(strings.Fields(rule.qualities), q) || quality != "" && q != quality {
			return fmt.Errorf("%s 不支持该分辨率，请检查清晰度参数", model)
		}
		quality = q
	}
	var ratio string
	for _, k := range []string{"aspect_ratio", "ratio"} {
		v, exists := input[k]
		if !exists {
			continue
		}
		r := fmt.Sprint(v)
		if !slices.Contains(strings.Fields(rule.ratios), r) || ratio != "" && r != ratio {
			return fmt.Errorf("%s 不支持该画幅或画幅参数冲突", model)
		}
		ratio = r
	}
	return nil
}
