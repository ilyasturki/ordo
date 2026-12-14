package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
)

func TestBoardFitPacksThreeColumnsAt120AndFiveAt200(t *testing.T) {
	for _, tc := range []struct{ width, perBand, colW int }{
		{120, 3, 37},
		{200, 5, 37},
		{80, 2, 37},
		{60, 1, 48},
	} {
		perBand, colW := boardFit(tc.width)
		assert.Equal(t, tc.perBand, perBand, "columns per band at %d", tc.width)
		assert.Equal(t, tc.colW, colW, "column width at %d", tc.width)
	}
}

func TestBoardTopForMovesTheViewOnlyAsFarAsNeeded(t *testing.T) {
	assert.Equal(t, 0, boardTopFor(0, 2, 3, 5, 10), "a short column never scrolls")
	assert.Equal(t, 0, boardTopFor(0, 4, 5, 30, 10), "a row in view leaves the view alone")
	assert.Equal(t, 6, boardTopFor(0, 14, 15, 30, 10), "the last body row is the more marker, so the row lands above it")
	assert.Equal(t, 3, boardTopFor(8, 3, 4, 30, 10), "a row above the view brings it up to that row")
	assert.Equal(t, 20, boardTopFor(20, 29, 30, 30, 10), "at the end the view stays on the full last page")
}

func TestBoardChoiceIsRememberedPerProject(t *testing.T) {
	m := newTestModel(t, sampleProject())
	stub := withStubStateManager(m)
	m.ui.Screen.Width = 120

	m, _ = pressKeys(m, "B")
	require.True(t, m.boardOn())
	assert.True(t, stub.boards["p1"])

	m.ui.Board = BoardState{}
	m.loadBoard()
	assert.True(t, m.ui.Board.On, "reopening the project brings the board back")

	m, _ = pressKeys(m, "B")
	assert.False(t, m.boardOn())
	assert.False(t, stub.boards["p1"])
}

func TestBoardGivesWayToTheListUnder60Columns(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Screen.Width = 59

	m, _ = pressKeys(m, "B")

	assert.True(t, m.ui.Board.On, "the choice stays")
	assert.False(t, m.boardOn(), "but the list is what shows")
	assert.Equal(t, 59, m.contentWidth())
	assert.Equal(t, "Board needs 60 columns", m.ui.Screen.StatusMsg)
}

func TestShiftArrowsNeedTheBoardToCarry(t *testing.T) {
	m := newTestModel(t, sampleProject())
	m.ui.Selection.MoveTo(2)

	m, _ = pressKeys(m, "shift+right")

	assert.Equal(t, "Carrying a row to another column needs the board (B)", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories()[0]))
}

func TestCarryRefusesAFoldedColumnAndTheEnds(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Screen.Width = 120
	m, _ = pressKeys(m, "B", "j", "}", "tab", "{", "j")

	m, _ = pressKeys(m, "shift+right")
	assert.Equal(t, "Can't carry into a folded column", m.ui.Screen.StatusMsg)

	m, _ = pressKeys(m, "shift+left")
	assert.Equal(t, "No column to the left", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories()[0]))
}

func TestHelpListsTheBoardKeys(t *testing.T) {
	var keys []string
	for _, s := range builtinHelpSections {
		for _, e := range s.entries {
			keys = append(keys, e.keys)
		}
	}
	assert.Contains(t, keys, "B")
	assert.Contains(t, keys, "h / l  or  ← / →")
	assert.Contains(t, keys, "L / H  or  ⇧→ / ⇧←")
}

func TestTheBoardShortcutBarOffersTheListBackAndTheCarry(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Screen.Width = 120

	assert.Contains(t, ansi.Strip(m.renderShortcutBar()), "B board")
	m, _ = pressKeys(m, "B")
	assert.Contains(t, ansi.Strip(m.renderShortcutBar()), "? help  ·  B list  ·  h/l column  ·  H/L carry")
}

func TestBoardWidthMessageFitsBesideTheMoreAboveRow(t *testing.T) {
	m := newTestModel(t, longProject())
	withStubStateManager(m)
	m.ui.Screen.Width, m.ui.Screen.Height = 50, 12
	selectRow(t, m, selection.FocusTask, "t35")
	m.ensureVisible()
	require.Positive(t, m.ui.Screen.TopRow)

	m, _ = pressKeys(m, "B")

	assert.Contains(t, ansi.Strip(m.View().Content), "↑ more above"+strings.Repeat(" ", 14)+"Board needs 60 columns")
}
