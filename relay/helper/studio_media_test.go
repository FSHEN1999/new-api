package helper

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/stretchr/testify/require"
)

func TestStudioImageLimits(t *testing.T) {
	for _, size := range []string{"2160x3840", "3840x3840", "512x512", "3856x2160", "3840x960", "1025x1024"} {
		require.Error(t, validateStudioImage("seedream-5.5-b", size, "medium"), size)
	}
	require.NoError(t, validateStudioImage("seedream-5.5-b", "1152x2048", "medium"))
	require.NoError(t, validateStudioImage("seedream-5.5", "2160x3840", "medium"))
	require.Error(t, validateStudioImage("gpt-image-2", "1024x1024", "invalid"))
	require.NoError(t, validateStudioImage("other-model", "512x512", "custom"))
}
func TestStudioAudioContent(t *testing.T) {
	for _, model := range []string{"doubao-seed-audio-1-5-261128", "doubao-seed-audio-1-5-cankaosheng", "suno-v4.5", "suno-v6", "minimax-music-2.5", "minimax-music-2.5+"} {
		for _, text := range []string{" ", "{}", `{"style":" ","prompt":" ","lyrics":"ignored","instrumental":true}`} {
			req := &dto.GeneralOpenAIRequest{Model: model, Messages: []dto.Message{{Role: "user", Content: text}}}
			require.Error(t, validateStudioAudio(req), model)
		}
	}
}
