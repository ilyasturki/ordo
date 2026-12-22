package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Hint is a single key→action pair shown in a footer hint line (dialog
// footer or the bottom shortcut bar).
type Hint struct {
	Key   string
	Label string
	// Active draws the hint in the filter color, for a mode that is on.
	Active bool
}

const hintSeparator = "  ·  "

const barSeparator = "  "

// RenderHints styles each hint with a bold key and faint label, joined by a
// faint separator. Used for dialog footer rows where the full line always
// fits the dialog width — no truncation.
func RenderHints(hints []Hint) string {
	if len(hints) == 0 {
		return ""
	}
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = formatHint(h)
	}
	return strings.Join(parts, ShortcutSepStyle.Render(hintSeparator))
}

// RenderHintsToWidth is RenderHints capped to width: trailing hints are
// dropped until the plain line fits. If even the first hint overflows, it's
// hard-truncated. Used by the bottom shortcut bar which lives outside any
// dialog and must fit the full terminal width.
func RenderHintsToWidth(hints []Hint, width int) string {
	return hintsToWidth(hints, width, hintSeparator)
}

// RenderBarToWidth is the bottom shortcut bar: RenderHintsToWidth without the dots.
func RenderBarToWidth(hints []Hint, width int) string {
	return hintsToWidth(hints, width, barSeparator)
}

func hintsToWidth(hints []Hint, width int, separator string) string {
	if len(hints) == 0 {
		return ""
	}
	sep := ShortcutSepStyle.Render(separator)
	keep, tail := hints, []Hint(nil)
	// The way out is the last hint to go.
	if last := len(hints) - 1; strings.Contains(hints[last].Key, "esc") {
		keep, tail = hints[:last], hints[last:]
	}
	for n := len(keep); n >= 0; n-- {
		shown := append(keep[:n:n], tail...)
		styled := make([]string, len(shown))
		plain := make([]string, len(shown))
		for i, h := range shown {
			styled[i] = formatHint(h)
			plain[i] = h.Key + " " + h.Label
		}
		if len(shown) > 0 && (width <= 0 || ansi.StringWidth(strings.Join(plain, separator)) <= width) {
			return strings.Join(styled, sep)
		}
	}
	return ansi.Truncate(formatHint(append(tail, hints...)[0]), width, "")
}

func formatHint(h Hint) string {
	if h.Active {
		return FilterTagStyle.Render(h.Key + " " + h.Label)
	}
	return ShortcutKeyStyle.Render(h.Key) + " " + ShortcutLabelStyle.Render(h.Label)
}
