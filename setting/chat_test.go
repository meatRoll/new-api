package setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatPresetsRetireBuiltInWebKeyImports(t *testing.T) {
	original := Chats
	t.Cleanup(func() { Chats = original })

	assert.NotContains(t, Chats2JsonString(), "aiaw.app")
	assert.NotContains(t, Chats2JsonString(), "chat-preview.lobehub.com")

	require.NoError(t, UpdateChatsByJsonString(`[
		{"Local client":"cherrystudio://providers/api-keys?v=1&data={cherryConfig}"},
		{"Lobe Chat 官方示例":"https://chat-preview.lobehub.com/?settings={\"keyVaults\":{\"openai\":{\"apiKey\":\"{key}\",\"baseURL\":\"{address}/v1\"}}}"},
		{"Custom web preset":"https://custom.example.test/?key={key}"},
		{"Renamed AI as Workspace":" https://aiaw.app/set-provider?provider={\"type\":\"openai\",\"settings\":{\"apiKey\":\"{key}\",\"baseURL\":\"{address}/v1\",\"compatibility\":\"strict\"}} "},
		{"AI as Workspace home page":"https://aiaw.app/"}
	]`))
	assert.Equal(t, []map[string]string{
		{"Local client": "cherrystudio://providers/api-keys?v=1&data={cherryConfig}"},
		{"Custom web preset": "https://custom.example.test/?key={key}"},
		{"AI as Workspace home page": "https://aiaw.app/"},
	}, Chats)
}
