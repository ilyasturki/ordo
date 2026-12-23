package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectPin_PinsUnpinsAndMarksTheList(t *testing.T) {
	dir := initDefault(t)
	stamp := loadDefault(t, dir).UpdatedAt
	_, err := runCLI(t, dir, "project", "add", "Ferry")
	require.NoError(t, err)

	out, err := runCLI(t, dir, "project", "pin", "Default")
	require.NoError(t, err)
	assert.Contains(t, out, "Pinned “Default”")
	got := loadDefault(t, dir)
	assert.True(t, got.Pinned)
	assert.Equal(t, stamp, got.UpdatedAt, "a pin moves no project in the recency order")

	out, err = runCLI(t, dir, "project", "list")
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	require.Len(t, lines, 3)
	assert.Equal(t, []string{"PIN", "NAME", "GROUP", "OPEN"}, strings.Fields(lines[0]))
	var marked []string
	for _, l := range lines[1:] {
		if strings.HasPrefix(l, "*") {
			marked = strings.Fields(l)
		}
	}
	assert.Equal(t, []string{"*", "Default", "0"}, marked)

	out, err = runCLI(t, dir, "projects", "--json")
	require.NoError(t, err)
	var list ProjectsOutput
	require.NoError(t, json.Unmarshal([]byte(out), &list))
	pinned := map[string]bool{}
	for _, p := range list.Projects {
		pinned[p.Name] = p.Pinned
	}
	assert.Equal(t, map[string]bool{"Default": true, "Ferry": false}, pinned)

	out, err = runCLI(t, dir, "project", "show", "Default")
	require.NoError(t, err)
	assert.Contains(t, out, "Pinned:     yes\n")

	_, err = runCLI(t, dir, "project", "unpin", "Default")
	require.NoError(t, err)
	assert.False(t, loadDefault(t, dir).Pinned)
	out, err = runCLI(t, dir, "project", "list")
	require.NoError(t, err)
	assert.NotContains(t, out, "PIN")
}
