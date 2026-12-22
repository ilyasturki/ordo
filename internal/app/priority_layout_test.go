package app

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

// The priority icons must be single-cell: an ambiguous-width glyph (the ⏫/⏬ emoji)
// would make the rows a title wraps to disagree with what the terminal draws.
func TestPriorityIconsAreOneCell(t *testing.T) {
	for _, priority := range []string{domain.PriorityCritical, domain.PriorityHigh, domain.PriorityLow, domain.PriorityTrivial} {
		assert.Equal(t, 1, ansi.StringWidth(ui.PriorityIcon(priority)), priority)
	}
}
