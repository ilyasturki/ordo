package app

import (
	"image/color"
	"math"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

func contrastOnWhite(c color.Color) float64 {
	linear := func(v uint32) float64 {
		s := float64(v) / 0xffff
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return 1.05 / (0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b) + 0.05)
}

func TestTheFilteredTagReadsOnALightGround(t *testing.T) {
	m := newTestModel(t, domain.Project{ID: "p", Name: "P"})
	dark := ui.FilterTagStyle.GetForeground()
	t.Cleanup(func() { ui.SetLightGround(false) })

	m.Update(tea.BackgroundColorMsg{Color: color.White})

	assert.GreaterOrEqual(t, contrastOnWhite(ui.FilterTagStyle.GetForeground()), 4.5)

	m.Update(tea.BackgroundColorMsg{Color: color.Black})

	assert.Equal(t, dark, ui.FilterTagStyle.GetForeground())
}
