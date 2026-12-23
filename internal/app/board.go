package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

const (
	boardMinWidth  = 60
	boardTargetCol = 36
	boardMaxCol    = 48
	boardColGap    = 2
	boardMargin    = 2
	boardThinCol   = 18
	boardMinBody   = 3
	// A cell is a header row, a rule row and its body; a band is a row of cells.
	boardHeadRows = 2
	boardCellRows = boardHeadRows + 10
	// The title row and the blank under it, then the blank above the footer row and the footer row.
	boardTopRows = 2
	boardFootRow = 2
)

type BoardState struct {
	On bool
	// bandTop is the first band on screen.
	bandTop int
	// colTop is each column's rows scrolled off the top, by column key.
	colTop map[string]int
	// wantRank is the rank ←/→ started from, kept while the cursor stays where a run of them left it.
	wantRank, wantAt int
	// fit is the last width fit the status line announced.
	fit string
}

type boardColumn struct {
	// head is the row of the top-level row titling the column, -1 for a column of loose rows.
	head int
	key  string
	// rows are the column's positions in order, its header's first for a titled one. A column of
	// loose rows skips the top-level separators, which the board leaves out.
	rows []int
}

func (c boardColumn) first() int { return c.rows[0] }

func (c boardColumn) last() int { return c.rows[len(c.rows)-1] }

// step is the column's position delta rows away from from, bounded by the column.
func (c boardColumn) step(from, delta int) int {
	at, _ := slices.BinarySearch(c.rows, from)
	return c.rows[min(max(at+delta, 0), len(c.rows)-1)]
}

func topRule(t domain.Task) bool { return t.ParentID == "" && t.IsSeparator() }

func (m model) offBoard(p selection.Position) bool {
	return p.Kind != selection.FocusProject && m.boardOn() && topRule(m.project.Tasks[p.Row])
}

type boardCell struct {
	col  int
	w    int
	thin bool
}

type boardGrid struct {
	cols  []boardColumn
	bands [][]boardCell
	colW  int
	// perBand is how many open columns a band holds.
	perBand int
	body    int
	shown   int
}

func boardFit(screen int) (perBand, colW int) {
	avail := screen - 2*boardMargin
	perBand = max(1, (avail+boardColGap)/(boardTargetCol+boardColGap))
	colW = min((avail-boardColGap*(perBand-1))/perBand, boardMaxCol)
	return perBand, colW
}

func (m model) boardOn() bool {
	return m.ui.Board.On && m.ui.Screen.Width >= boardMinWidth &&
		slices.ContainsFunc(m.project.Tasks, func(t domain.Task) bool { return !topRule(t) })
}

// contentWidth is the width a row is laid out in.
func (m model) contentWidth() int {
	if m.boardOn() {
		_, w := boardFit(m.ui.Screen.Width)
		return w
	}
	return m.ui.Screen.Width
}

func (m model) boardColumns() []boardColumn {
	tasks := m.project.Tasks
	var cols []boardColumn
	for i, p := range m.positions() {
		if p.Kind == selection.FocusProject || topRule(tasks[p.Row]) {
			continue
		}
		root := domain.RootIndex(tasks, p.Row)
		head := root
		key := tasks[root].ID
		if !headed(tasks, root) {
			head, key = -1, "loose:"+key
		}
		if n := len(cols); n > 0 && cols[n-1].head == head {
			cols[n-1].rows = append(cols[n-1].rows, i)
			continue
		}
		cols = append(cols, boardColumn{head: head, key: key, rows: []int{i}})
	}
	return cols
}

const looseTitle = "Top-level tasks"

const narrowStatus = "Narrow terminal: "

// columnName is the title of a column; the loose rows have none.
func (m model) columnName(c boardColumn) string {
	if c.head < 0 {
		return looseTitle
	}
	return m.project.Tasks[c.head].Title
}

func (m model) boardGrid() boardGrid {
	g := boardGrid{cols: m.boardColumns()}
	g.perBand, g.colW = boardFit(m.ui.Screen.Width)
	avail := m.ui.Screen.Width - 2*boardMargin
	used := 0
	for i, c := range g.cols {
		cell := boardCell{col: i, w: g.colW}
		if c.head >= 0 && m.ui.Fold.IsFolded(m.project.Tasks[c.head].ID) {
			cell.w, cell.thin = min(boardThinCol, g.colW), true
		}
		if len(g.bands) == 0 || used+boardColGap+cell.w > avail {
			g.bands = append(g.bands, nil)
			used = -boardColGap
		}
		used += boardColGap + cell.w
		g.bands[len(g.bands)-1] = append(g.bands[len(g.bands)-1], cell)
	}
	height := m.ui.Screen.Height - m.bottomBarHeight() - boardTopRows - boardFootRow
	g.shown = max(1, min(len(g.bands), (height+1)/(boardCellRows+1)))
	g.body = max(boardMinBody, (height+1)/g.shown-1-boardHeadRows)
	return g
}

func (g boardGrid) bandOf(col int) int {
	for b, cells := range g.bands {
		if slices.ContainsFunc(cells, func(c boardCell) bool { return c.col == col }) {
			return b
		}
	}
	return 0
}

// cursorColumn is the column holding the cursor; the project row counts as the first.
func (m model) cursorColumn(cols []boardColumn) int {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject {
		return 0
	}
	cur := m.selected()
	for i, c := range cols {
		if cur >= c.first() && cur <= c.last() {
			return i
		}
	}
	return 0
}

func (m model) boardBandTop(g boardGrid) int {
	focus := g.bandOf(m.cursorColumn(g.cols))
	top := min(max(m.ui.Board.bandTop, focus-g.shown+1), focus)
	return min(max(top, 0), max(len(g.bands)-g.shown, 0))
}

type boardBody struct {
	items  []LayoutItem
	starts []int
	total  int
}

func (b boardBody) rangeOf(posIndex int) (int, int, bool) {
	for i, it := range b.items {
		if it.PositionIndex == posIndex {
			return b.starts[i], b.starts[i] + it.Height, true
		}
	}
	return 0, 0, false
}

func boardBodies(layout *Layout, cols []boardColumn) map[int]*boardBody {
	bodies := make(map[int]*boardBody)
	afterRule := make(map[int]bool)
	for _, it := range layout.Items {
		switch it.Kind {
		case LayoutProject, LayoutCategory, LayoutSpacing:
			continue
		}
		col := slices.IndexFunc(cols, func(c boardColumn) bool {
			if it.PositionIndex >= 0 {
				_, ok := slices.BinarySearch(c.rows, it.PositionIndex)
				return ok
			}
			return c.head == it.Row
		})
		if col < 0 {
			continue
		}
		b := bodies[col]
		if b == nil {
			b = &boardBody{}
			bodies[col] = b
		}
		if len(b.items) > 0 && (it.Rule || afterRule[col]) {
			b.add(LayoutItem{Kind: LayoutSpacing, Height: 1, PositionIndex: -1, Row: -1})
		}
		afterRule[col] = it.Rule
		b.add(it)
	}
	return bodies
}

func (b *boardBody) add(it LayoutItem) {
	b.items = append(b.items, it)
	b.starts = append(b.starts, b.total)
	b.total += it.Height
}

// boardTopFor is the first body row that shows [start, end), moving the view as little as it can.
func boardTopFor(top, start, end, total, rows int) int {
	if total <= rows {
		return 0
	}
	for range 2 {
		h := rows
		if top+rows < total {
			h--
		}
		if end > top+h {
			top = end - h
		}
		if start < top {
			top = start
		}
	}
	return min(max(top, 0), total-rows)
}

func (m *model) colTop(id string) int {
	return m.ui.Board.colTop[id]
}

func (m *model) setColTop(id string, top int) {
	if m.ui.Board.colTop == nil {
		m.ui.Board.colTop = make(map[string]int)
	}
	if top <= 0 {
		delete(m.ui.Board.colTop, id)
		return
	}
	m.ui.Board.colTop[id] = top
}

func (m *model) ensureBoardVisible() {
	g := m.boardGrid()
	if len(g.cols) == 0 {
		return
	}
	m.ui.Board.bandTop = m.boardBandTop(g)
	cur := m.cursorColumn(g.cols)
	col := g.cols[cur]
	body := boardBodies(m.buildLayout(), g.cols)[cur]
	id := col.key
	if body == nil {
		m.setColTop(id, 0)
		return
	}
	start, end, ok := body.rangeOf(m.selected())
	if !ok {
		start, end = 0, 0
	}
	if m.selected() == col.first() {
		m.setColTop(id, 0)
		return
	}
	m.setColTop(id, boardTopFor(m.colTop(id), start, end, body.total, g.body))
}

func (m model) renderBoardHeader(col boardColumn, cell boardCell, selected, inRange, isCursor bool) string {
	if col.head < 0 {
		return strings.Repeat(" ", textColumn) + ui.MutedStyle.Render(looseTitle)
	}
	head := m.project.Tasks[col.head]
	if m.editorOpen() && isCursor {
		return firstLine(m.renderEditCategoryLine(0, true))
	}
	header := headerOf(blockAt(m.project.Tasks, col.head), &m.ui.Fold, m.taskRowCut(head), m.deps.CfgManager.Get().ShowCategoryCounts)
	header.filtered = m.ui.Filter.HasOwn(head.ID)
	header.bare = true
	line := renderCategoryLine(header, selected, cell.w, 1, m.ui.Screen.WindowFocused, inRange, isCursor, m.searchQuery(), m.searchMatchStyle(isCursor))
	if selected && m.ui.Screen.Plain {
		line = markSelected(line, textColumn-1)
	}
	return firstLine(line)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

func padCell(line string, w int) string {
	gap := w - ansi.StringWidth(line)
	switch {
	case gap > 0:
		return line + strings.Repeat(" ", gap)
	case gap < 0:
		return ansi.Truncate(line, w, "")
	}
	return line
}

func (m model) boardRule(w int, focus bool, above int) string {
	glyph, style := "─", ui.MutedStyle
	if focus {
		glyph, style = "━", ui.HeaderStyle
	}
	mark := ""
	if above > 0 {
		mark = fmt.Sprintf(" ▲ %d", above)
	}
	return style.Render(strings.Repeat(glyph, max(w-ansi.StringWidth(mark), 0))) + style.Render(mark)
}

// boardCellLines is a cell's header, rule and g.body body rows, each cell wide.
func (m model) boardCellLines(g boardGrid, cell boardCell, bodies map[int]*boardBody, focusCol int) []string {
	col := g.cols[cell.col]
	hdrSelected := col.head >= 0 && m.selected() == col.first()
	inRange := col.head >= 0 && m.isInVisualRange(col.first())
	lines := []string{padCell(m.renderBoardHeader(col, cell, hdrSelected || inRange, inRange, hdrSelected), cell.w)}
	body := bodies[cell.col]
	top := 0
	if body != nil && !cell.thin {
		top = min(m.ui.Board.colTop[col.key], max(body.total-g.body, 0))
	}
	above := 0
	if body != nil && !cell.thin {
		for i := range body.items {
			if body.starts[i] < top {
				above++
			}
		}
	}
	lines = append(lines, padCell(m.boardRule(cell.w, cell.col == focusCol, above), cell.w))
	rows := make([]string, 0, g.body)
	more := 0
	if body != nil && !cell.thin {
		h := g.body
		if top+g.body < body.total {
			h--
		}
		for i, it := range body.items {
			s, e := body.starts[i], body.starts[i]+it.Height
			switch {
			case e <= top:
				continue
			case s >= top+h:
				more++
				continue
			case e > top+h:
				more++
			}
			item := strings.Split(m.renderLayoutItem(it), "\n")
			from := max(top-s, 0)
			to := min(len(item), top+h-s)
			if from < to {
				rows = append(rows, item[from:to]...)
			}
		}
		if more > 0 {
			for len(rows) < h {
				rows = append(rows, "")
			}
			rows = append(rows, ui.MutedStyle.Render(fmt.Sprintf("▼  %d more", more)))
		}
	}
	for len(rows) < g.body {
		rows = append(rows, "")
	}
	for _, r := range rows[:g.body] {
		lines = append(lines, padCell(r, cell.w))
	}
	return lines
}

func (m model) renderBoard() string {
	g := m.boardGrid()
	focusCol := m.cursorColumn(g.cols)
	layout := m.buildLayout()
	bodies := boardBodies(layout, g.cols)
	top := m.boardBandTop(g)
	lines := []string{m.boardTitle(g, focusCol), ""}
	margin := strings.Repeat(" ", boardMargin)
	gap := strings.Repeat(" ", boardColGap)
	for b := top; b < top+g.shown && b < len(g.bands); b++ {
		if b > top {
			lines = append(lines, "")
		}
		cells := make([][]string, len(g.bands[b]))
		for i, cell := range g.bands[b] {
			cells[i] = m.boardCellLines(g, cell, bodies, focusCol)
		}
		for r := range boardHeadRows + g.body {
			parts := make([]string, len(cells))
			for i := range cells {
				parts[i] = cells[i][r]
			}
			lines = append(lines, margin+strings.Join(parts, gap))
		}
	}
	lines = append(lines, "", m.boardFooter(g, top))
	return strings.Join(lines, "\n")
}

func (m model) boardTitle(g boardGrid, focusCol int) string {
	column := ""
	if len(g.cols) > 0 {
		column = m.columnName(g.cols[focusCol])
	}
	return fitHeader(m.statusText(), m.ui.Screen.Width, func(names []string) string {
		line := ui.HeaderStyle.Render("  ■ "+names[1]) + "   " + ui.HeaderStyle.Render("board")
		if len(g.cols) > 0 {
			line += ui.MutedStyle.Render(fmt.Sprintf(" · %s · column %d/%d", names[0], focusCol+1, len(g.cols)))
		}
		if m.ui.Filter.HasProjectFilter() {
			line += " " + ui.FilterTagStyle.Render("[filtered]")
		}
		return withUnsavedMark(line, m.ui.Save.mark())
	}, column, m.project.Name)
}

// shortFitStatus is the shorter wording of a board width message, any other status as it is.
func shortFitStatus(status string) string {
	if rest, ok := strings.CutPrefix(status, narrowStatus); ok {
		return rest
	}
	if rest, ok := strings.CutPrefix(status, "Board needs "); ok {
		return "Needs " + rest
	}
	return status
}

func (m model) boardFooter(g boardGrid, top int) string {
	var left string
	if len(g.bands) > g.shown {
		left = fmt.Sprintf("band %d of %d", top+1, len(g.bands))
		if g.shown > 1 {
			left = fmt.Sprintf("bands %d-%d of %d", top+1, top+g.shown, len(g.bands))
		}
		if names := m.boardBandNames(g, 0, top); names != "" {
			left += "   ▲ " + names
		}
		if names := m.boardBandNames(g, top+g.shown, len(g.bands)); names != "" {
			left += "   ▼ " + names
		}
	}
	right := fmt.Sprintf("%d per band", g.perBand)
	width := m.ui.Screen.Width
	room := width - 2 - ansi.StringWidth(right) - 2
	if ansi.StringWidth(left) > room {
		left = ansi.Truncate(left, max(room, 0), "…")
	}
	gap := max(width-2-ansi.StringWidth(left)-ansi.StringWidth(right), 1)
	return ui.MutedStyle.Render("  " + left + strings.Repeat(" ", gap) + right)
}

func (m model) boardBandNames(g boardGrid, from, to int) string {
	var names []string
	for b := from; b < to && b < len(g.bands); b++ {
		for _, cell := range g.bands[b] {
			names = append(names, m.columnName(g.cols[cell.col]))
		}
	}
	return strings.Join(names, " · ")
}

func (m *model) toggleBoard() {
	if m.ui.Modes.IsVisual() {
		return
	}
	m.ui.Board.On = !m.ui.Board.On
	if m.deps.StateManager != nil {
		_ = m.deps.StateManager.SetBoard(m.project.ID, m.ui.Board.On)
	}
	m.afterBoardChange()
	m.ui.Screen.StatusMsg = m.boardFitStatus(true)
}

// afterBoardChange re-lays the rows out at the new width and brings the cursor into view.
func (m *model) afterBoardChange() {
	m.invalidateLayout()
	m.settleBoardCursor()
	m.ui.Board.wantAt = -1
	m.ensureVisible()
}

func (m *model) loadBoard() {
	m.ui.Board.On = m.deps.StateManager != nil && m.deps.StateManager.GetBoard(m.project.ID)
	m.ui.Board.bandTop = 0
	m.ui.Board.colTop = nil
	m.ui.Board.wantAt = -1
	m.ui.Board.fit = ""
}

// boardFitStatus says why the board shows fewer columns, or the list, at this width; "" when it fits well.
func (m model) boardFitStatus(announce bool) string {
	if !m.ui.Board.On {
		return ""
	}
	if m.ui.Screen.Width >= boardMinWidth && len(m.project.Tasks) > 0 && !m.boardOn() {
		if !announce {
			return ""
		}
		return "Nothing but separators to lay out"
	}
	var fit, msg string
	switch perBand, _ := boardFit(m.ui.Screen.Width); {
	case m.ui.Screen.Width < boardMinWidth:
		fit, msg = "list", fmt.Sprintf("Board needs %d columns", boardMinWidth)
	case perBand < 3:
		fit, msg = fmt.Sprint(perBand), fmt.Sprintf(narrowStatus+"%d %s per band", perBand, plural(perBand, "column", "columns"))
	}
	if !announce && fit == m.ui.Board.fit {
		return ""
	}
	m.ui.Board.fit = fit
	return msg
}

// settleBoardCursor keeps the cursor on a column row: neither the project row nor a top-level
// separator has a place on the board.
func (m *model) settleBoardCursor() {
	if !m.boardOn() || m.ui.Selection.IsEmpty() || m.editorOpen() {
		return
	}
	pos, ok := m.selectedPosition()
	if ok && pos.Kind != selection.FocusProject && !m.offBoard(pos) {
		return
	}
	cols := m.boardColumns()
	if len(cols) == 0 {
		return
	}
	to := cols[0].first()
	if ok && pos.Kind != selection.FocusProject {
		// The nearest column row, the one below on a tie.
		from := m.selected()
		for _, c := range cols {
			for _, row := range c.rows {
				if d, best := abs(row-from), abs(to-from); d < best || d == best && row > to {
					to = row
				}
			}
		}
	}
	m.ui.Selection.MoveTo(to)
	m.ensureVisible()
}

// boardRank is the cursor's row index in its column, the header being 0.
func (m model) boardRank(cols []boardColumn, c int) int {
	at, _ := slices.BinarySearch(cols[c].rows, m.selected())
	return at
}

func (m *model) boardMoveColumn(delta int) {
	if !m.boardOn() || !m.ui.Modes.CanPerformAction(modes.ActionNavigate) || m.ui.Selection.IsEmpty() {
		return
	}
	cols := m.boardColumns()
	if len(cols) == 0 {
		return
	}
	cur := m.cursorColumn(cols)
	m.boardGoTo(cols, cur, min(max(cur+delta, 0), len(cols)-1))
}

// boardGoTo puts the cursor in column to on the rank it had in column from, bounded by the column.
func (m *model) boardGoTo(cols []boardColumn, from, to int) {
	rank := m.boardRank(cols, from)
	if m.ui.Board.wantAt == m.selected() {
		rank = m.ui.Board.wantRank
	}
	if from == to {
		return
	}
	target := cols[to]
	m.ui.Selection.MoveTo(target.step(target.first(), rank))
	m.ui.Board.wantRank, m.ui.Board.wantAt = rank, m.selected()
	m.ensureVisible()
}

func (m *model) boardStep(delta int) {
	cols := m.boardColumns()
	if len(cols) == 0 {
		return
	}
	col := cols[m.cursorColumn(cols)]
	m.ui.Selection.MoveTo(col.step(m.selected(), delta))
	m.ui.Board.wantAt = -1
	m.ensureVisible()
}

func (m *model) boardJump(last bool) {
	cols := m.boardColumns()
	if len(cols) == 0 {
		return
	}
	col := cols[m.cursorColumn(cols)]
	if last {
		m.ui.Selection.MoveTo(col.last())
	} else {
		m.ui.Selection.MoveTo(col.first())
	}
	m.ui.Board.wantAt = -1
	m.ensureVisible()
}

// boardPage moves the cursor a page of rows inside its column.
func (m *model) boardPage(factor float64) {
	g := m.boardGrid()
	step := int(float64(g.body) * factor)
	if factor < 0 {
		step = min(step, -1)
	} else {
		step = max(step, 1)
	}
	m.boardStep(step)
}

// boardBand moves the cursor a band down or up, to the column in the same place of that band.
func (m *model) boardBand(dir int) {
	g := m.boardGrid()
	if len(g.cols) == 0 {
		return
	}
	cur := m.cursorColumn(g.cols)
	band := g.bandOf(cur)
	next := band + dir
	if next < 0 || next >= len(g.bands) {
		return
	}
	slot := slices.IndexFunc(g.bands[band], func(c boardCell) bool { return c.col == cur })
	cells := g.bands[next]
	m.boardGoTo(g.cols, cur, cells[min(slot, len(cells)-1)].col)
}

func (m *model) boardColTop(mode string) {
	g := m.boardGrid()
	if len(g.cols) == 0 {
		return
	}
	cur := m.cursorColumn(g.cols)
	body := boardBodies(m.buildLayout(), g.cols)[cur]
	if body == nil {
		return
	}
	start, end, ok := body.rangeOf(m.selected())
	if !ok {
		return
	}
	var top int
	switch mode {
	case "top":
		top = start
	case "bottom":
		top = end - g.body
	default:
		top = start - max(g.body-(end-start), 0)/2
	}
	m.setColTop(g.cols[cur].key, min(max(top, 0), max(body.total-g.body, 0)))
}

// boardScroll scrolls the cursor's column by the wheel.
func (m *model) boardScroll(delta int) {
	g := m.boardGrid()
	if len(g.cols) == 0 {
		return
	}
	cur := m.cursorColumn(g.cols)
	body := boardBodies(m.buildLayout(), g.cols)[cur]
	if body == nil {
		return
	}
	id := g.cols[cur].key
	m.setColTop(id, min(max(m.colTop(id)+delta, 0), max(body.total-g.body, 0)))
}

// carryRows moves the rows of ids to the end of the neighbouring column, the cursor following the first of them.
func (m *model) carryRows(ids []string, dir int) {
	cols := m.boardColumns()
	if len(cols) == 0 || len(ids) == 0 {
		return
	}
	cur := m.cursorColumn(cols)
	to := cur + dir
	if to < 0 || to >= len(cols) {
		m.ui.Screen.StatusMsg = fmt.Sprintf("No column to the %s", map[bool]string{true: "right", false: "left"}[dir > 0])
		return
	}
	dst := cols[to]
	tasks := m.project.Tasks
	scope, index, name := "", 0, "the top level"
	if dst.head >= 0 {
		head := tasks[dst.head]
		if m.ui.Fold.IsFolded(head.ID) {
			m.ui.Screen.StatusMsg = "Can't carry into a folded column"
			return
		}
		scope, index, name = head.ID, domain.BlockEnd(tasks, dst.head)-dst.head-1, head.Title
	} else {
		last := m.positions()[dst.last()]
		index = domain.BlockEnd(tasks, domain.RootIndex(tasks, last.Row))
	}
	rows := m.movedRows(ids)
	if len(rows) == 0 {
		return
	}
	m.recordHistory()
	moved, err := m.moveRows(ids, scope, index, "")
	if !m.applied(err) {
		return
	}
	m.holdFilteredOut(rowIDsOf(moved))
	m.rebuildPositions()
	m.selectItem(rowFocus(moved[0]), moved[0].ID)
	m.ui.Board.wantAt = -1
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = fmt.Sprintf("Carried %d %s to %s", len(moved), plural(len(moved), "row", "rows"), name)
}

func (m *model) carrySelected(dir int) {
	if !m.boardOn() {
		m.ui.Screen.StatusMsg = "Carrying a row to another column needs the board (B)"
		return
	}
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok || !visualTaskLevel(pos.Kind) {
		m.ui.Screen.StatusMsg = "Put the cursor on a row to carry it"
		return
	}
	if row := m.rowIndex(pos.ID); row >= 0 && headed(m.project.Tasks, row) {
		m.ui.Screen.StatusMsg = "Put the cursor on a row to carry it"
		return
	}
	m.carryRows([]string{pos.ID}, dir)
}

func (m *model) visualCarry(dir int) {
	if !m.boardOn() {
		return
	}
	rows := m.visualTaskRows(m.visualSelectedPositions())
	ids := rowIDsOf(rows)
	m.exitVisualMode()
	for _, id := range ids {
		if row := m.rowIndex(id); row >= 0 && headed(m.project.Tasks, row) {
			m.ui.Screen.StatusMsg = "Select rows to carry them"
			return
		}
	}
	m.carryRows(ids, dir)
}
