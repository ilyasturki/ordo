package cli

import (
	"os"
	"testing"

	"github.com/ilyasturki/ordo/internal/config"
)

func TestMain(m *testing.M) {
	if os.Getenv(envRunMain) == "1" {
		if Execute() != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	dir, err := os.MkdirTemp("", "ordo-cli-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv(config.EnvConfigPath, dir+"/config")
	os.Setenv(config.EnvDataPath, dir+"/data")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
