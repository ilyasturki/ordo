package app

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/ui"
)

const (
	// Narrowest column the sheet splits into; the key column takes up to 14 of it.
	helpMinColumn = 36
	helpMaxKeyCol = 14
	// Under this a column can't hold a header and an entry.
	helpMinHeight = 4
)

type helpEntry struct {
	keys         string
	desc         string
	bindingIndex int
	// command is set instead of bindingIndex for a configured task command.
	command *taskCommand
	// false for a shortcut Enter must not fire: one that only exists inside
	// editing or visual mode, or `?` itself.
	runnable bool
}

type helpSection struct {
	title   string
	entries []helpEntry
}

// Reference only: pressing Enter on one of these would fire it in the wrong
// context, so every entry stays unrunnable.
var helpModeSections = []helpSection{
	{
		title: "While editing text",
		entries: []helpEntry{
			{keys: "enter", desc: "save"},
			{keys: "esc", desc: "save too; u takes it back"},
			{keys: "esc", desc: "in search, a filter or a prompt: cancel"},
			{keys: "← / →", desc: "move the cursor"},
			{keys: "ctrl+a / ctrl+e", desc: "start / end of line"},
			{keys: "alt+< / alt+>", desc: "start / end of the text"},
			{keys: "ctrl+← / ctrl+→", desc: "move by word"},
			{keys: "ctrl+w / alt+d", desc: "kill word back / forward"},
			{keys: "ctrl+k / ctrl+u", desc: "kill to end / start"},
			{keys: "ctrl+y", desc: "yank what the last kills took"},
			{keys: "ctrl+_ / ctrl+/", desc: "undo the last change"},
			{keys: "ctrl+t / alt+t", desc: "swap characters / words"},
			{keys: "alt+u / alt+l / alt+c", desc: "upper / lower / capitalize word"},
			{keys: "ctrl+d / ctrl+u", desc: "in the help filter: page down / up"},
			{keys: "ctrl+v", desc: "paste (several lines ask how)"},
			{keys: "ctrl+v / drop", desc: "insert an image in a description"},
			{keys: "ctrl+g", desc: "edit a title or description in $EDITOR"},
			{keys: "shift+enter", desc: "in a title: what follows goes to the description"},
			{keys: "shift+enter", desc: "in a description: new line, a list or checkbox goes on"},
			{keys: "tab / shift+tab", desc: "in a description list: indent / outdent the item"},
			{keys: "alt+x", desc: "in a description: tick or untick the checkbox"},
			{keys: "ctrl+o", desc: "then b bold, i italic, c code, k link, 1-3 heading, - list"},
			{keys: "* _ ` [ (", desc: "over a selection: wrap it; [ ( ` close themselves"},
			{keys: "ctrl+l", desc: "in a description: dialog or whole page"},
			{keys: "tab", desc: "complete the path picked in the list"},
			{keys: "↑ / ↓, ctrl+p / ctrl+n", desc: "pick in the path list"},
			{keys: "esc", desc: "close the path list, a second esc saves"},
		},
	},
	{
		title: "In visual mode (v)",
		entries: []helpEntry{
			{keys: "j / k", desc: "extend the selection"},
			{keys: "J / K", desc: "move the selection down / up"},
			{keys: "> / <", desc: "nest / un-nest the selection one level"},
			{keys: "L / H", desc: "list: nest / un-nest like > / <; board: carry the selection under the next / previous column's row (the untitled column is the top level)"},
			{keys: "h / l", desc: "priority down / up on every selected task (ctrl+x / ctrl+a too)"},
			{keys: "g / G", desc: "jump to the top / bottom (the version bump g+ / g- is not here)"},
			{keys: "o", desc: "swap which end moves"},
			{keys: "space", desc: "cycle status of every row"},
			{keys: "c", desc: "turn the tasks into notes, or the notes into tasks"},
			{keys: "y / Y", desc: "copy / copy as markdown"},
			{keys: "x", desc: "cut (p moves it, esc cancels)"},
			{keys: "d", desc: "delete (asks first)"},
			{keys: "m / M", desc: "move the selection under a row or to the top level / to another project"},
			{keys: "esc", desc: "leave visual mode"},
		},
	},
	{
		title: "While a filter is on (f)",
		entries: []helpEntry{
			{keys: "F", desc: "turn it off, every task showing, and back on"},
			{keys: "enter / space", desc: "on \"N hidden by the filter\" or \"┄┄ Done · N hidden\": show them, then hide them again"},
			{keys: "esc", desc: "hide what that row shows"},
			{keys: "j / k", desc: "leave an edited row or a shown top-level row to hide it"},
		},
	},
	{
		title: "In a dialog",
		entries: []helpEntry{
			{keys: "↑ / ↓, j / k", desc: "move"},
			{keys: "enter", desc: "pick the highlighted row"},
			{keys: "letter / digit", desc: "pick the row it underlines or heads"},
			{keys: "esc / q", desc: "cancel"},
			{keys: "y / n", desc: "confirm / cancel a question"},
			{keys: "s", desc: "on a delete: keep the rows under it"},
			{keys: "m", desc: "in the project picker: choose the project's group"},
			{keys: "p", desc: "in the project picker: pin the project to the top, or unpin it"},
		},
	},
}

// What the glyphs on a row mean: a legend, not shortcuts.
var helpMarksSection = helpSection{
	title: "Row marks",
	entries: []helpEntry{
		{keys: "[ ] [/] [x] [-]", desc: "todo / in progress / completed / cancelled"},
		{keys: "⇈ ▲ ▼ ⇊", desc: "priority critical / high / low / trivial"},
		{keys: "●", desc: "tag dot, green, blue, magenta or cyan: a batch"},
		{keys: "¶", desc: "has a description, hidden: its first line follows"},
		{keys: "▣ / ▣2", desc: "one image / two images attached"},
		{keys: "▾ 1/3  ▸ 1/3", desc: "tasks under it finished, rows open / folded"},
		{keys: "☑ 1/3  ☐ 0/4", desc: "checkboxes ticked in its description"},
		{keys: "✂", desc: "cut, p puts it back"},
		{keys: "┄┄┄", desc: "separator"},
		{keys: "┄┄ · 2 hidden", desc: "separator whose rows the filter hides, J/K step over it"},
		{keys: " -  text", desc: "note"},
		{keys: "▼━━ / ▶", desc: "top-level row holding rows, open / folded"},
		{keys: "↑", desc: "pinned top-level row, first among the top level"},
		{keys: "(filtered out)", desc: "hidden by the filter, shown until the cursor leaves"},
		{keys: ">", desc: "the selected row, on a terminal without colour (NO_COLOR)"},
	},
}

var builtinHelpSections = buildHelpSections(nil)

// Sections come out in declaration order, so the groups in normalBindings are
// the one source of truth for how the reference reads.
func buildHelpSections(commands []taskCommand) []helpSection {
	var out []helpSection
	for i, b := range normalBindings {
		if b.desc == "" {
			continue
		}
		if len(out) == 0 || out[len(out)-1].title != b.section {
			out = append(out, helpSection{title: b.section})
		}
		display := b.display
		if display == "" {
			display = strings.Join(b.keys, " / ")
		}
		last := &out[len(out)-1]
		last.entries = append(last.entries, helpEntry{
			keys:         display,
			desc:         b.desc,
			bindingIndex: i,
			// Running `?` from the dialog would only reopen the dialog.
			runnable: !slices.Contains(b.keys, "?"),
		})
	}
	if len(commands) > 0 {
		section := helpSection{title: sectionCommands}
		for i := range commands {
			section.entries = append(section.entries, helpEntry{
				keys:     commands[i].Key,
				desc:     commands[i].Label,
				command:  &commands[i],
				runnable: true,
			})
		}
		out = append(out, section)
	}
	return append(append(out, helpModeSections...), helpMarksSection)
}

func (m model) helpSections() []helpSection {
	if m.deps.helpSections == nil {
		return builtinHelpSections
	}
	return m.deps.helpSections
}

func (m model) helpShortcutCount() int {
	n := 0
	for _, s := range m.helpSections() {
		if s.title != helpMarksSection.title {
			n += len(s.entries)
		}
	}
	return n
}

// The sheet's wording where the full one would not fit a column; search matches both.
var helpShortDescs = map[string]string{
	"add a top-level note: above from a title, else below": "add top note by cursor",
	"priority down / up (ctrl+x / ctrl+a too)":             "priority ↓/↑ (ctrl+x/a)",

	"priority down / up on every selected task (ctrl+x / ctrl+a too)": "priority down / up, all",

	"half page down / up (board: a band)":     "half page (board: a band)",
	"next / previous top-level row":           "next / prev top-level row",
	"show the project as a board / as a list": "board view / list view",
	"board: previous / next column":           "board: prev / next column",
	"add a note, enter types rows inside it":  "add note, enter adds inside",
	"turn a task into a note, or back":        "task ↔ note",
	"swap title and description":              "swap title/description",
	"cycle status forward / back":             "cycle status fwd / back",
	"free tag, then cycle / pick tag":         "tag: free, cycle / pick",
	"move item down / up, opening a fold":     "move down / up, opens fold",
	"nest under the row above / un-nest":      "nest under above / un-nest",
	"list: nest / un-nest like > / <; board: carry the row to the next / previous column": "nest; board: move column",
	"move under a row or to the top level":                                                "move under a row / to top",
	"pin / unpin a top-level row":                                                         "pin / unpin top-level row",
	"reverse the top-level order":                                                         "reverse top-level order",
	"turn the filter off / on, keeping it":                                                "filter off / on, kept",
	"filter this top-level row alone":                                                     "filter this row alone",
	"paste (an image attaches to the row)":                                                "paste (image: onto row)",
	"copy tag (p paints it elsewhere)":                                                    "copy tag (p paints it)",
	"reload from disk, keeping unsaved edits":                                             "reload, keep unsaved edits",
	"quit, asking first if edits weren't saved":                                           "quit (asks if unsaved)",
	"save too; u takes it back":                                                           "save too; u undoes",
	"in search, a filter or a prompt: cancel":                                             "search/prompt: cancel",
	"start / end of the text":                                                             "start / end of text",
	"kill word back / forward":                                                            "kill word back / fwd",
	"yank what the last kills took":                                                       "yank the last kills",
	"upper / lower / capitalize word":                                                     "upper/lower/cap word",
	"in the help filter: page down / up":                                                  "help filter: page",
	"paste (several lines ask how)":                                                       "paste (lines: asks how)",
	"insert an image in a description":                                                    "description: image",
	"edit a title or description in $EDITOR":                                              "edit text in $EDITOR",
	"in a title: what follows goes to the description":                                    "title: rest → description",
	"in a description: new line, a list or checkbox goes on":                              "desc.: new line, list on",
	"in a description list: indent / outdent the item":                                    "desc. list: in/outdent",
	"in a description: tick or untick the checkbox":                                       "desc.: (un)tick checkbox",
	"over a selection: wrap it; [ ( ` close themselves":                                   "wrap selection, auto-close",
	"in a description: dialog or whole page":                                              "desc.: dialog / full page",
	"complete the path picked in the list":                                                "complete picked path",
	"pick in the path list":                                                               "pick a path",
	"close the path list, a second esc saves":                                             "close paths, again: save",
	"move the selection down / up":                                                        "move selection down / up",
	"nest / un-nest the selection one level":                                              "nest / un-nest selection",
	"list: nest / un-nest like > / <; board: carry the selection under the next / previous column's row (the untitled column is the top level)": "nest; board: move column",

	"jump to the top / bottom (the version bump g+ / g- is not here)":                          "top / bottom (no g+/g-)",
	"turn the tasks into notes, or the notes into tasks":                                       "tasks ↔ notes",
	"move the selection under a row or to the top level / to another project":                  "move under row / project",
	"turn it off, every task showing, and back on":                                             "filter off / on",
	"on \"N hidden by the filter\" or \"┄┄ Done · N hidden\": show them, then hide them again": "on a “N hidden” row: peek",
	"leave an edited row or a shown top-level row to hide it":                                  "move off a row to hide it",
	"pick the highlighted row":                                                                 "pick highlighted row",
	"pick the row it underlines or heads":                                                      "pick the marked row",
	"confirm / cancel a question":                                                              "answer yes / no",
	"on a delete: keep the rows under it":                                                      "delete: keep rows under",
	"in the project picker: choose the project's group":                                        "projects: set group",
	"in the project picker: pin the project to the top, or unpin it":                           "projects: pin / unpin",
	"tag dot, green, blue, magenta or cyan: a batch":                                           "tag dot: a batch",
	"has a description, hidden: its first line follows":                                        "hidden description",
	"one image / two images attached":                                                          "1 / 2 images attached",
	"tasks under it finished, rows open / folded":                                              "subtasks finished",
	"checkboxes ticked in its description":                                                     "boxes ticked",
	"separator whose rows the filter hides, J/K step over it":                                  "filtered-out separator",
	"top-level row holding rows, open / folded":                                                "header open / folded",
	"pinned top-level row, first among the top level":                                          "pinned top-level row",
	"hidden by the filter, shown until the cursor leaves":                                      "hidden once you leave",
	"the selected row, on a terminal without colour (NO_COLOR)":                                "cursor, without colour",
}

var helpKeyNotation = map[string]string{
	"L / H  or  ⇧→ / ⇧←":     "L/H ⇧→/⇧←",
	"ctrl+d / ctrl+u":        "ctrl+d/u",
	"ctrl+f / ctrl+b":        "ctrl+f/b",
	"ctrl+a / ctrl+e":        "ctrl+a/e",
	"alt+< / alt+>":          "alt+</>",
	"ctrl+← / ctrl+→":        "ctrl+←/→",
	"ctrl+w / alt+d":         "ctrl+w alt+d",
	"ctrl+k / ctrl+u":        "ctrl+k/u",
	"ctrl+_ / ctrl+/":        "ctrl+_ ctrl+/",
	"ctrl+t / alt+t":         "ctrl+t alt+t",
	"alt+u / alt+l / alt+c":  "alt+u/l/c",
	"↑ / ↓, ctrl+p / ctrl+n": "↑↓ ctrl+p/n",
	"↑ / ↓, j / k":           "↑↓ j/k",
}

var helpShortTitles = map[string]string{
	"Copy & paste":             "Copy",
	"Task commands":            "Commands",
	"While editing text":       "Editing",
	"In visual mode (v)":       "Visual",
	"While a filter is on (f)": "Filter",
	"In a dialog":              "Dialog",
	"Row marks":                "Marks",
}

func (e helpEntry) shownKeys() string {
	if e.command != nil {
		return e.keys
	}
	keys := strings.ReplaceAll(e.keys, "shift+", "⇧")
	if short, ok := helpKeyNotation[keys]; ok {
		return short
	}
	// A legend row lists glyphs, spaced as they are drawn.
	if strings.HasPrefix(keys, "[ ]") || strings.HasPrefix(keys, "☑") {
		return keys
	}
	return strings.ReplaceAll(keys, " / ", "/")
}

func (e helpEntry) shownDesc() string {
	if short, ok := helpShortDescs[e.desc]; ok && e.command == nil {
		return short
	}
	return e.desc
}

func (e helpEntry) matches(query string) bool {
	return ui.Contains(e.keys+" "+e.desc, query) || ui.Contains(e.shownKeys()+" "+e.shownDesc(), query)
}

// helpLine is one row of a column: a section title, a slice of an entry, or a gap.
type helpLine struct {
	title     string
	continued bool
	// entry indexes helpSheet.entries, -1 on a title or a gap.
	entry int
	// more marks an entry's second and later rows, which never open a column.
	more   bool
	keys   string
	keyCol int
	desc   string
}

type helpSheet struct {
	entries []helpEntry
	// pages holds its columns, each a list of rows.
	pages  [][][]helpLine
	pageOf []int
	cols   int
	width  int
	gutter int
	height int
}

func (m model) helpSheet() helpSheet {
	screen := m.ui.Screen.Width
	sheet, columns := m.packHelp(max(screen/(helpMinColumn+2), 1))
	cols := sheet.cols
	// A sheet that leaves columns empty widens the ones it fills.
	if len(columns) < cols {
		sheet, columns = m.packHelp(len(columns))
		cols = sheet.cols
	}

	sheet.pageOf = make([]int, len(sheet.entries))
	for page := range slices.Chunk(columns, cols) {
		for _, col := range page {
			for _, l := range col {
				if l.entry >= 0 {
					sheet.pageOf[l.entry] = len(sheet.pages)
				}
			}
		}
		sheet.pages = append(sheet.pages, page)
	}
	return sheet
}

// packHelp flows the sections into columns for a page of cols of them.
func (m model) packHelp(cols int) (helpSheet, [][]helpLine) {
	gutter := 3
	if cols > 2 {
		gutter = 2
	}
	width := max((m.ui.Screen.Width-2-gutter*(cols-1))/cols, 10)
	sheet := helpSheet{cols: cols, width: width, gutter: gutter}

	// Title, tabs, blank and footer frame the columns; several pages add a rule.
	sheet.height = max(m.ui.Screen.Height-4, helpMinHeight)
	columns := sheet.pack(m.helpSections())
	if len(columns) > cols {
		sheet.height = max(sheet.height-1, helpMinHeight)
		sheet.entries = nil
		columns = sheet.pack(m.helpSections())
	}
	return sheet, columns
}

// pack flows the sections down columns of s.height rows, splitting one that doesn't fit
// between two entries and repeating its title.
func (s *helpSheet) pack(sections []helpSection) [][]helpLine {
	columns := [][]helpLine{nil}
	for _, section := range sections {
		rows := s.sectionRows(section)
		title := helpLine{title: section.title, entry: -1}
		for len(rows) > 0 {
			col := &columns[len(columns)-1]
			gap := min(len(*col), 1)
			room := s.height - len(*col) - gap - 1
			n := max(min(room, len(rows)), 0)
			for n > 0 && n < len(rows) && rows[n].more {
				n--
			}
			whole := n == len(rows)
			if !whole && n < min(3, len(rows)) {
				if len(*col) > 0 {
					columns = append(columns, nil)
					continue
				}
				// An entry taller than the column is cut.
				n = max(min(room, len(rows)), 1)
			}
			if gap > 0 {
				*col = append(*col, helpLine{entry: -1})
			}
			*col = append(append(*col, title), rows[:n]...)
			rows = rows[n:]
			title.continued = true
			if len(rows) > 0 {
				columns = append(columns, nil)
			}
		}
	}
	return columns
}

func (s *helpSheet) sectionRows(section helpSection) []helpLine {
	keyCol := 0
	for _, e := range section.entries {
		keyCol = max(keyCol, ansi.StringWidth(e.shownKeys())+1)
	}
	keyCol = min(keyCol, helpMaxKeyCol, s.width/2)

	var rows []helpLine
	for _, e := range section.entries {
		index := len(s.entries)
		s.entries = append(s.entries, e)
		keys := e.shownKeys()
		desc := wrapWords(e.shownDesc(), s.width-keyCol)
		// Keys too long for their column take a row of their own.
		if ansi.StringWidth(keys) >= keyCol {
			for _, part := range wrapWords(keys, s.width) {
				rows = append(rows, helpLine{entry: index, more: len(rows) > 0 && rows[len(rows)-1].entry == index, keys: part, keyCol: s.width})
			}
			keys = ""
		}
		for _, line := range desc {
			more := len(rows) > 0 && rows[len(rows)-1].entry == index
			rows = append(rows, helpLine{entry: index, more: more, keys: keys, keyCol: keyCol, desc: line})
			keys = ""
		}
	}
	return rows
}

// wrapWords breaks on spaces alone: ansi.Wrap also breaks at a hyphen and can overrun the width there.
func wrapWords(text string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Split(text, " ") {
		if line != "" && ansi.StringWidth(line)+1+ansi.StringWidth(word) <= width {
			line += " " + word
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
		for ansi.StringWidth(word) > width {
			head := ansi.Truncate(word, width, "")
			lines = append(lines, head)
			word = word[len(head):]
		}
		line = word
	}
	return append(lines, line)
}

func (m model) helpQuery() string {
	if !m.ui.Help.Searching || strings.TrimSpace(m.ui.Help.Query.Value()) == "" {
		return ""
	}
	return m.ui.Help.Query.Value()
}

func (s helpSheet) matches(query string) []int {
	var out []int
	if query == "" {
		return nil
	}
	for i, e := range s.entries {
		if e.matches(query) {
			out = append(out, i)
		}
	}
	return out
}

// shown is the page on screen and the current match on it, -1 for none. The current
// match decides the page, so a resize never loses it.
func (m model) helpShown(s helpSheet) (page, current int) {
	current = m.ui.Help.Focused
	if m.helpQuery() == "" || current < 0 || current >= len(s.entries) || !s.entries[current].matches(m.helpQuery()) {
		return min(max(m.ui.Help.Page, 0), len(s.pages)-1), -1
	}
	return s.pageOf[current], current
}

func (m *model) turnHelpPage(delta int) {
	sheet := m.helpSheet()
	page, _ := m.helpShown(sheet)
	page = (page + delta + len(sheet.pages)) % len(sheet.pages)
	m.ui.Help.Page, m.ui.Help.Focused = page, -1
	for _, i := range sheet.matches(m.helpQuery()) {
		if sheet.pageOf[i] == page {
			m.ui.Help.Focused = i
			break
		}
	}
}

// stepHelpMatch moves to the next or previous match, across pages and around the ends.
func (m *model) stepHelpMatch(delta int) {
	sheet := m.helpSheet()
	found := sheet.matches(m.helpQuery())
	if len(found) == 0 {
		return
	}
	page, current := m.helpShown(sheet)
	at := slices.Index(found, current)
	if at < 0 {
		// The first match on or after this page, or the last one before it.
		at = slices.IndexFunc(found, func(i int) bool { return sheet.pageOf[i] >= page })
		if at < 0 {
			at = len(found)
		}
		if delta > 0 {
			at--
		}
	}
	m.ui.Help.Focused = found[(at+delta+len(found))%len(found)]
}

// resetHelpMatch points at the first match of a new query, keeping the page when there is none.
func (m *model) resetHelpMatch() {
	sheet := m.helpSheet()
	if found := sheet.matches(m.helpQuery()); len(found) > 0 {
		m.ui.Help.Focused, m.ui.Help.Page = found[0], sheet.pageOf[found[0]]
		return
	}
	m.ui.Help.Focused = -1
}

func (m model) helpView() string {
	sheet := m.helpSheet()
	query := m.helpQuery()
	found := sheet.matches(query)
	page, current := m.helpShown(sheet)
	screen := m.ui.Screen.Width

	rows := []string{m.helpTitleRow(len(found)), helpTabs(sheet, page, query, screen)}
	if len(sheet.pages) > 1 {
		rows = append(rows, ui.MutedStyle.Render(" "+strings.Repeat("─", max(screen-2, 0))))
	}
	for y := range sheet.height {
		row := " "
		for x := range sheet.cols {
			var line helpLine
			if x < len(sheet.pages[page]) && y < len(sheet.pages[page][x]) {
				line = sheet.pages[page][x][y]
			} else {
				line.entry = -1
			}
			if x > 0 {
				row += strings.Repeat(" ", sheet.gutter)
			}
			row += m.renderHelpLine(sheet, line, query, current)
		}
		rows = append(rows, strings.TrimRight(row, " "))
	}
	rows = append(rows, "", " "+m.helpFooter(sheet, len(found), current))

	rows = rows[:min(len(rows), m.ui.Screen.Height)]
	for i := range rows {
		rows[i] = ansi.Truncate(rows[i], screen, "")
	}
	return strings.Join(rows, "\n")
}

func (m model) renderHelpLine(sheet helpSheet, l helpLine, query string, current int) string {
	if l.title != "" {
		title := l.title
		if l.continued {
			title += ", continued"
		}
		return ui.PadTo(ui.HeaderStyle.Render(ansi.Truncate(title, sheet.width, ui.Ellipsis)), sheet.width)
	}
	if l.entry < 0 {
		return strings.Repeat(" ", sheet.width)
	}

	base := lipgloss.NewStyle()
	key := ui.DialogKey(base, false)
	match := ui.SearchMatchStyle
	focused := l.entry == current
	switch {
	case focused:
		base = ui.GetSelectedStyle(m.ui.Screen.WindowFocused)
		key, match = base, ui.SearchCurrentMatchStyle
	case query != "" && !sheet.entries[l.entry].matches(query):
		base, key = ui.MutedStyle, ui.MutedStyle
	}

	text := ui.HighlightMatches(l.keys, query, key, match) +
		base.Render(strings.Repeat(" ", max(min(l.keyCol, sheet.width)-ansi.StringWidth(l.keys), 0))) +
		ui.HighlightMatches(l.desc, query, base, match)
	if focused {
		return ui.PadToStyle(text, sheet.width, base)
	}
	return ui.PadTo(text, sheet.width)
}

// The title, the query and the count share the first row.
func (m model) helpTitleRow(found int) string {
	screen := m.ui.Screen.Width
	right := fmt.Sprintf("%d shortcuts ", m.helpShortcutCount())
	if m.helpQuery() != "" {
		right = fmt.Sprintf("%d found ", found)
	}
	room := screen - ansi.StringWidth(right) - 2

	left := ui.DialogTitleStyle.Render(" Shortcuts") + "   "
	if m.ui.Help.Searching {
		input := m.ui.Help.Query
		split := splitAtCursor(input.Value(), input.Position())
		head := "/ " + split.left
		// A query too long for the row scrolls, its cursor kept in sight.
		if over := ansi.StringWidth(left+head) + 1 - room; over > 0 {
			head = ansi.TruncateLeft(head, over+1, ui.Ellipsis)
		}
		left += head + ui.GetCursorStyle(m.ui.Screen.WindowFocused).Render(split.cursorCh) + split.right
	} else {
		placeholder := "/ type to search"
		if ansi.StringWidth(left+placeholder) > room {
			placeholder = "/ search"
		}
		left += ui.MutedStyle.Render(placeholder)
	}
	return ui.SplitRow(ansi.Truncate(left, max(room, 0), ""), ui.MutedStyle.Render(right), screen)
}

// helpTabs names each page after every section on it and counts its matches. A row too
// narrow for that cuts the other pages' names short, the current page's never.
func helpTabs(sheet helpSheet, current int, query string, screen int) string {
	if len(sheet.pages) < 2 {
		return ""
	}
	names := make([][]string, len(sheet.pages))
	counts := make([]int, len(sheet.pages))
	lead := make([]string, len(sheet.pages)) // the section with most rows on the page
	most := 0
	for p, page := range sheet.pages {
		rows := map[string]int{}
		for _, col := range page {
			name := ""
			for _, l := range col {
				switch {
				case l.title != "":
					name = l.title
					if short, ok := helpShortTitles[name]; ok {
						name = short
					}
					if !slices.Contains(names[p], name) {
						names[p] = append(names[p], name)
					}
				case l.entry >= 0:
					rows[name]++
					if rows[name] > rows[lead[p]] {
						lead[p] = name
					}
				}
			}
		}
		most = max(most, len(names[p]))
	}
	for _, i := range sheet.matches(query) {
		counts[sheet.pageOf[i]]++
	}

	selected := lipgloss.NewStyle().Bold(true).Reverse(true)
	for limit := most; limit > 0; limit-- {
		row := " "
		for p := range sheet.pages {
			style := lipgloss.NewStyle()
			switch {
			case p == current:
				style = selected
			case query != "" && counts[p] == 0:
				style = ui.MutedStyle
			}
			if p > 0 {
				row += " "
			}
			shown := names[p]
			// A name cut short still says what most of the page is.
			if p != current && len(shown) > limit {
				rest := slices.DeleteFunc(slices.Clone(shown), func(n string) bool { return n == lead[p] })
				shown = append(append([]string{lead[p]}, rest[:limit-1]...), ui.Ellipsis)
			}
			row += style.Render(" " + strings.Join(shown, ", ") + " ")
			if counts[p] > 0 {
				row += ui.SearchMatchStyle.Render(fmt.Sprintf(" %d ", counts[p]))
			}
		}
		// Room for the counts a search will add, so typing keeps the labels.
		spare := 0
		if query == "" {
			spare = 3 * len(sheet.pages)
		}
		if ansi.StringWidth(row)+spare <= screen {
			return row
		}
	}

	var on []string
	for p, n := range counts {
		if n > 0 {
			on = append(on, fmt.Sprint(p+1))
		}
	}
	page := " " + selected.Render(fmt.Sprintf(" page %d/%d ", current+1, len(sheet.pages)))
	// matched lists the pages with a match, whole numbers only, in the columns left.
	matched := func(room int) string {
		for n := len(on); n > 0; n-- {
			text := "   matches on " + strings.Join(on[:n], ", ")
			if n < len(on) {
				text += ", " + ui.Ellipsis
			}
			if ansi.StringWidth(text) <= room {
				return ui.MutedStyle.Render(text)
			}
		}
		return ""
	}
	room := screen - ansi.StringWidth(page)
	if row := " " + strings.Join(names[current], ", "); ansi.StringWidth(page+row) <= screen {
		return page + row + matched(room-ansi.StringWidth(row))
	}
	if tail := matched(room); tail != "" {
		return page + tail
	}
	return page + " " + ansi.Truncate(strings.Join(names[current], ", "), max(room-1, 0), ui.Ellipsis)
}

// helpHints offers only what works now: found is the matches, current the one enter would run, -1 for none.
func (m model) helpHints(pages int, narrow bool, found int, current int, runnable bool) []ui.Hint {
	var hints []ui.Hint
	if pages > 1 {
		label := "next page"
		if narrow {
			label = "page"
		}
		hints = append(hints, ui.Hint{Key: "tab", Label: label})
	}
	// A single match the cursor is already on leaves nowhere to step.
	if found > 1 || found == 1 && current < 0 {
		label := "next match"
		if narrow {
			label = "match"
		}
		hints = append(hints, ui.Hint{Key: "↑/↓", Label: label})
	}
	if current >= 0 && runnable {
		hints = append(hints, ui.Hint{Key: "enter", Label: "run"})
	}
	if m.ui.Help.Searching {
		return append(hints, ui.Hint{Key: "esc", Label: "clear"})
	}
	key := "type or /"
	if narrow {
		key = "/"
	}
	return append(hints, ui.Hint{Key: key, Label: "search"}, ui.Hint{Key: "esc", Label: "close"})
}

func (m model) helpFooter(sheet helpSheet, found int, current int) string {
	room := m.ui.Screen.Width - 1
	runnable := current >= 0 && sheet.entries[current].runnable
	full := m.helpHints(len(sheet.pages), false, found, current, runnable)
	if ansi.StringWidth(ui.RenderHints(full)) <= room {
		return ui.RenderHints(full)
	}
	return ui.RenderHintsToWidth(m.helpHints(len(sheet.pages), true, found, current, runnable), room)
}
