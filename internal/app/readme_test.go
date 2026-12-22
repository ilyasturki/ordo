package app

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/config"
)

func TestReadmeTaskCommandsStart(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	require.NoError(t, err)
	blocks := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindAllSubmatch(readme, -1)
	require.NotEmpty(t, blocks)
	for _, block := range blocks {
		var cfg config.Config
		require.NoError(t, json.Unmarshal(block[1], &cfg))
		require.NotEmpty(t, cfg.TaskCommands)
		_, err := bindTaskCommands(cfg.TaskCommands)
		assert.NoError(t, err)
	}
}
