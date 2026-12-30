package jsplugin

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestStudioVideoBounds(t *testing.T) {
	for _, fields := range []map[string]any{
		{"model": "ch0101-sd-2.0-720p", "duration": 4},
		{"model": "1311-seedance-2-5-480p", "duration": 4.5},
		{"model": "grok-video-3", "seconds": "7"},
		{"model": "minimax H3", "resolution": "720p"},
		{"model": "minimax H3", "seconds": "4", "duration": 5},
		{"model": "grok-imagine-video-6s", "seconds": "5"},
		{"model": "minimax-h3-4K", "resolution_name": "2k"},
		{"model": "muse-video", "resolution": "1080p"},
	} {
		require.Error(t, validateStudioVideo(fields), fields)
	}
	require.NoError(t, validateStudioVideo(map[string]any{"model": "other-model", "resolution": "unknown"}))
}
