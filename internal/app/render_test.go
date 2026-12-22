package app

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
)

func TestTheNoColorMarkerStaysInsideTheSelectionBand(t *testing.T) {
	assert.Equal(t, "\x1b[7m[x]>title\x1b[0m", markSelected("\x1b[7m[x] title\x1b[0m", 3))
	assert.Equal(t, "▼━━>v1\nrest", markSelected("▼━━ v1\nrest", 3))
	assert.Equal(t, "   >\nrest", markSelected("\nrest", 3), "an empty line is padded up to the column")
}

func TestAColorTerminalDrawsNoCursorMarker(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	assert.True(t, m.ui.Screen.Plain)
	next, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	assert.False(t, next.(model).ui.Screen.Plain)
}
