package components

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Modal struct {
	width  int
	height int
}

func NewModal(width, height int) *Modal {
	return &Modal{
		width:  width,
		height: height,
	}
}

func (m *Modal) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Modal) Render(background, overlay string) string {
	if m.width <= 0 || m.height <= 0 {
		return overlay
	}
	bgPlaced := lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, background)
	return placeOverlay(bgPlaced, overlay, m.width, m.height)
}

func (m *Modal) RenderAt(background, overlay string, top int) string {
	if m.width <= 0 || m.height <= 0 {
		return overlay
	}
	bgPlaced := lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, background)
	x := max(0, (m.width-lipgloss.Width(overlay))/2)
	return OverlayAt(clearCutRows(bgPlaced, overlay, x, top), overlay, x, top)
}

// clearCutRows blanks each row a dialog would cut, so no stub of one shows beside it.
// A row whose text ends before the dialog's left edge stays.
func clearCutRows(bg, fg string, x, y int) string {
	lines := strings.Split(bg, "\n")
	for i := y; i < min(y+strings.Count(fg, "\n")+1, len(lines)); i++ {
		text := ansi.StringWidth(strings.TrimRight(ansi.Strip(lines[i]), " "))
		if text >= x {
			text = 0
		}
		lines[i] = ansi.Truncate(lines[i], text, "")
	}
	return strings.Join(lines, "\n")
}

func placeOverlay(bg, fg string, width, height int) string {
	fgW := lipgloss.Width(fg)
	fgH := strings.Count(fg, "\n") + 1
	x, y := max(0, (width-fgW)/2), max(0, (height-fgH)/2)
	return OverlayAt(clearCutRows(bg, fg, x, y), fg, x, y)
}

func OverlayAt(bg, fg string, startX, startY int) string {
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")
	fgW := lipgloss.Width(fg)
	for i, fgLine := range fgLines {
		y := startY + i
		if y >= len(bgLines) {
			break
		}
		left := ansi.Truncate(bgLines[y], startX, "")
		if w := ansi.StringWidth(left); w < startX {
			left += strings.Repeat(" ", startX-w)
		}
		right := ansi.TruncateLeft(bgLines[y], startX+fgW, "")
		bgLines[y] = left + fgLine + right
	}
	return strings.Join(bgLines, "\n")
}
