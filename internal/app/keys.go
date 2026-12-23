package app

import (
	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

type bindingAction func(*model) tea.Cmd

type keyBinding struct {
	keys    []string
	prefix  rune
	display string
	desc    string
	section string
	action  bindingAction
}

// The help reference groups the bindings by section and lists them in the
// order they are declared below, so keep each section's bindings together.
const (
	sectionNavigation = "Navigation"
	sectionTasks      = "Tasks"
	sectionOrganise   = "Organize"
	sectionClipboard  = "Copy & paste"
	sectionApp        = "App"
)

func void(fn func(*model)) bindingAction {
	return func(m *model) tea.Cmd {
		fn(m)
		return nil
	}
}

var normalBindings = []keyBinding{
	{keys: []string{"up", "k"}, display: "j / k", desc: "move up / down", section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.stepCursor(-1); return nil }},
	{keys: []string{"down", "j"}, section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.stepCursor(1); return nil }},
	{keys: []string{"ctrl+d"}, display: "ctrl+d / ctrl+u", desc: "half page down / up (board: a band)", section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.moveSelectionByPage(0.5); return nil }},
	{keys: []string{"ctrl+u"}, section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.moveSelectionByPage(-0.5); return nil }},
	{keys: []string{"ctrl+f"}, display: "ctrl+f / ctrl+b", desc: "full page down / up", section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.moveSelectionByPage(1.0); return nil }},
	{keys: []string{"ctrl+b"}, section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.moveSelectionByPage(-1.0); return nil }},
	{keys: []string{"g"}, prefix: 'g', display: "gg", desc: "first item", section: sectionNavigation,
		action: void((*model).jumpToFirst)},
	{keys: []string{"G"}, desc: "last item", section: sectionNavigation,
		action: void((*model).jumpToLast)},
	{keys: []string{"}"}, display: "} / {", desc: "next / previous top-level row", section: sectionNavigation,
		action: void((*model).jumpToNextCategory)},
	{keys: []string{"{"}, section: sectionNavigation,
		action: void((*model).jumpToPrevCategory)},
	{keys: []string{"B"}, desc: "show the project as a board / as a list", section: sectionNavigation,
		action: void((*model).toggleBoard)},
	{keys: []string{"left"}, display: "← / →", desc: "board: previous / next column", section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.boardMoveColumn(-1); return nil }},
	{keys: []string{"right"}, section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.boardMoveColumn(1); return nil }},
	{keys: []string{"tab"}, display: "tab / za", desc: "fold / unfold", section: sectionNavigation,
		action: void((*model).toggleFold)},
	{keys: []string{"a"}, prefix: 'z', section: sectionNavigation,
		action: void((*model).toggleFold)},
	{keys: []string{"c"}, prefix: 'z', display: "zc", desc: "fold every top-level row", section: sectionNavigation,
		action: void((*model).foldAll)},
	{keys: []string{"o"}, prefix: 'z', display: "zo", desc: "unfold everything", section: sectionNavigation,
		action: void((*model).unfoldAll)},
	{keys: []string{"z"}, prefix: 'z', display: "zz", desc: "center on screen", section: sectionNavigation,
		action: void((*model).centerOnSelected)},
	{keys: []string{"t"}, prefix: 'z', display: "zt", desc: "scroll to top", section: sectionNavigation,
		action: void((*model).topOnSelected)},
	{keys: []string{"b"}, prefix: 'z', display: "zb", desc: "scroll to bottom", section: sectionNavigation,
		action: void((*model).bottomOnSelected)},
	{keys: []string{"d"}, prefix: 'z', display: "zd", desc: "show / hide descriptions", section: sectionNavigation,
		action: void((*model).toggleExpandDescriptions)},
	{keys: []string{"e"}, prefix: 'z', display: "ze", desc: "expand row in full", section: sectionNavigation,
		action: void((*model).toggleExpandRow)},
	{keys: []string{"+"}, prefix: 'z', display: "z+ / z-", desc: "more / fewer rows for long text", section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.stepLineCap(1); return nil }},
	{keys: []string{"-"}, prefix: 'z', section: sectionNavigation,
		action: func(m *model) tea.Cmd { m.stepLineCap(-1); return nil }},
	{keys: []string{"j"}, prefix: 'g', display: "gj", desc: "jump to a top-level note", section: sectionNavigation,
		action: void((*model).openJumpPicker)},
	{keys: []string{"/"}, desc: "search", section: sectionNavigation,
		action: func(m *model) tea.Cmd { return m.startSearch() }},
	{keys: []string{"n"}, display: "n / N", desc: "next / previous match", section: sectionNavigation,
		action: void((*model).searchNext)},
	{keys: []string{"N"}, section: sectionNavigation,
		action: void((*model).searchPrev)},

	{keys: []string{"a"}, desc: "add task", section: sectionTasks,
		action: void((*model).startAddingTask)},
	{keys: []string{"A"}, desc: "add a top-level note: above from a title, else below", section: sectionTasks,
		action: void((*model).startAddingCategory)},
	{keys: []string{"-", "o"}, display: "- / o", desc: "add note", section: sectionTasks,
		action: void((*model).startAddingNote)},
	{keys: []string{"A"}, prefix: 'g', display: "gA", desc: "add a note, enter types rows inside it", section: sectionTasks,
		action: void((*model).startAddingHeading)},
	{keys: []string{"_"}, desc: "add a separator: above from a title, else below", section: sectionTasks,
		action: void((*model).startAddingSeparator)},
	{keys: []string{"c"}, desc: "turn a task into a note, or back", section: sectionTasks,
		action: void((*model).convertSelected)},
	{keys: []string{"enter"}, desc: "edit", section: sectionTasks,
		action: func(m *model) tea.Cmd {
			if m.toggleHiddenTasks() {
				return nil
			}
			if pos, ok := m.selectedPosition(); ok && pos.Kind == selection.FocusDescription {
				return m.startDescriptionInlineEdit(pos.Row)
			}
			m.startEditing()
			return nil
		}},
	// Many terminals (kitty, ghostty, …) transmit Shift+Enter as the bytes
	// ESC+CR, which Bubble Tea decodes as "alt+enter"; others that speak the
	// Kitty protocol send a genuine "shift+enter". Bind both so the physical
	// Shift+Enter reaches this action regardless of terminal encoding.
	{keys: []string{"shift+enter", "alt+enter"}, display: "shift+enter", desc: "edit description", section: sectionTasks,
		action: func(m *model) tea.Cmd { return m.editOrFocusDescription() }},
	{keys: []string{"s"}, prefix: 'g', display: "gs", desc: "swap title and description", section: sectionTasks,
		action: void((*model).swapTitleAndDescription)},
	{keys: []string{"e"}, desc: "edit in your $EDITOR", section: sectionTasks,
		action: func(m *model) tea.Cmd { return m.startExternalEdit() }},
	{keys: []string{"space"}, display: "space / ⇧space", desc: "cycle status forward / back", section: sectionTasks,
		action: void((*model).toggleSelectedTask)},
	{keys: []string{"shift+space"}, section: sectionTasks,
		action: void((*model).toggleSelectedTaskReverse)},
	{keys: []string{"l", "ctrl+a"}, display: "h / l", desc: "priority down / up (ctrl+x / ctrl+a too)", section: sectionTasks,
		action: void((*model).increasePriority)},
	{keys: []string{"h", "ctrl+x"}, section: sectionTasks,
		action: void((*model).decreasePriority)},
	{keys: []string{"t"}, display: "t / T", desc: "free tag, then cycle / pick tag", section: sectionTasks,
		action: void((*model).cycleTag)},
	{keys: []string{"T"}, section: sectionTasks,
		action: void((*model).startTagEdit)},
	{keys: []string{"d"}, desc: "delete", section: sectionTasks,
		action: void((*model).deleteSelected)},

	{keys: []string{"J"}, display: "J / K", desc: "move item down / up, opening a fold", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.moveSelectedRow(+1); return nil }},
	{keys: []string{"K"}, section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.moveSelectedRow(-1); return nil }},
	{keys: []string{">"}, display: "> / <", desc: "nest under the row above / un-nest", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.nestSelected(true); return nil }},
	{keys: []string{"<"}, section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.nestSelected(false); return nil }},
	{keys: []string{"L"}, display: "L / H  or  ⇧→ / ⇧←", desc: "list: nest / un-nest like > / <; board: carry the row to the next / previous column", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.nestOrCarrySelected(true); return nil }},
	{keys: []string{"H"}, section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.nestOrCarrySelected(false); return nil }},
	{keys: []string{"shift+left"}, section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.carrySelected(-1); return nil }},
	{keys: []string{"shift+right"}, section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.carrySelected(1); return nil }},
	{keys: []string{"m"}, desc: "move under a row or to the top level", section: sectionOrganise,
		action: void((*model).startMove)},
	{keys: []string{"M"}, desc: "move to another project", section: sectionOrganise,
		action: void((*model).startMoveAway)},
	{keys: []string{"+"}, prefix: 'g', display: "g+ / g-", desc: "version patch +1 / -1", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.bumpSelected(domain.PatchPart, 1); return nil }},
	{keys: []string{"-"}, prefix: 'g', section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.bumpSelected(domain.PatchPart, -1); return nil }},
	{keys: []string{"m"}, prefix: 'g', display: "gm / gM", desc: "version minor / major +1", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.bumpSelected(domain.MinorPart, 1); return nil }},
	{keys: []string{"M"}, prefix: 'g', section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.bumpSelected(domain.MajorPart, 1); return nil }},
	{keys: []string{"n"}, prefix: 'g', display: "gn", desc: "add the next version's note", section: sectionOrganise,
		action: void((*model).startNextVersion)},
	{keys: []string{"p"}, prefix: 'g', display: "gp", desc: "pin / unpin a top-level row", section: sectionOrganise,
		action: void((*model).togglePin)},
	{keys: []string{"S"}, desc: "reverse the top-level order", section: sectionOrganise,
		action: void((*model).reverseCategories)},
	{keys: []string{"v"}, desc: "select several rows", section: sectionOrganise,
		action: void((*model).enterVisualMode)},
	{keys: []string{"f"}, desc: "filter tasks", section: sectionOrganise,
		action: func(m *model) tea.Cmd { m.ui.Modes.ToFilter(); return nil }},
	{keys: []string{"F"}, desc: "turn the filter off / on, keeping it", section: sectionOrganise,
		action: void((*model).toggleFilterOff)},
	{keys: []string{"f"}, prefix: 'g', display: "gf", desc: "filter this note alone", section: sectionOrganise,
		action: void((*model).openOwnFilter)},

	{keys: []string{"y"}, display: "y / Y", desc: "copy / copy as markdown", section: sectionClipboard,
		action: func(m *model) tea.Cmd { return m.copySelected() }},
	{keys: []string{"Y"}, section: sectionClipboard,
		action: func(m *model) tea.Cmd { return m.copyCategoryContent() }},
	{keys: []string{"x"}, desc: "cut (p moves it, esc cancels)", section: sectionClipboard,
		action: func(m *model) tea.Cmd { return m.cutSelectedTask() }},
	{keys: []string{"p"}, desc: "paste (an image attaches to the row)", section: sectionClipboard,
		action: func(m *model) tea.Cmd { return m.paste() }},
	{keys: []string{"y"}, prefix: 'g', display: "gy", desc: "copy id, url, path…", section: sectionClipboard,
		action: func(m *model) tea.Cmd { return m.yankPartForSelected() }},
	{keys: []string{"t"}, prefix: 'g', display: "gt", desc: "copy tag (p paints it elsewhere)", section: sectionClipboard,
		action: void((*model).copyTagFromSelected)},

	{keys: []string{"ctrl+p"}, desc: "switch project", section: sectionApp,
		action: void((*model).openProjectPicker)},
	{keys: []string{"i"}, prefix: 'g', display: "gi", desc: "item details", section: sectionApp,
		action: func(m *model) tea.Cmd { m.ui.Info.ScrollOffset = 0; m.ui.Modes.ToInfo(); return nil }},
	{keys: []string{"x"}, prefix: 'g', display: "gx", desc: "open a link or image", section: sectionApp,
		action: func(m *model) tea.Cmd { return m.openLinksForSelected() }},
	{keys: []string{"c"}, prefix: 'g', display: "gc", desc: "changelog", section: sectionApp,
		action: func(m *model) tea.Cmd { m.ui.Changelog.ScrollOffset = 0; m.ui.Modes.ToChangelog(); return nil }},
	{keys: []string{"u"}, desc: "undo", section: sectionApp,
		action: void((*model).undo)},
	{keys: []string{"ctrl+r"}, desc: "redo", section: sectionApp,
		action: void((*model).redo)},
	{keys: []string{"r"}, desc: "reload from disk, keeping unsaved edits", section: sectionApp,
		action: void((*model).reloadProject)},
	{keys: []string{","}, desc: "options", section: sectionApp,
		action: func(m *model) tea.Cmd {
			m.ui.Modes.ToOptions()
			m.ui.Options = OptionsState{selectedOption: 0}
			return nil
		}},
	{keys: []string{"?"}, desc: "this help", section: sectionApp,
		action: func(m *model) tea.Cmd {
			m.ui.Modes.ToggleHelp()
			if m.ui.Modes.IsHelp() {
				m.ui.Help = HelpState{}
			}
			return nil
		}},
	{keys: []string{"q"}, desc: "quit, asking first if edits weren't saved", section: sectionApp,
		action: func(m *model) tea.Cmd { return m.quit() }},
}

var chordPrefixes = func() map[rune]struct{} {
	set := make(map[rune]struct{})
	for _, b := range normalBindings {
		if b.prefix != 0 {
			set[b.prefix] = struct{}{}
		}
	}
	return set
}()

func matchBinding(prefix rune, key string) *keyBinding {
	for i := range normalBindings {
		b := &normalBindings[i]
		if b.prefix != prefix {
			continue
		}
		for _, k := range b.keys {
			if k == key {
				return b
			}
		}
	}
	return nil
}

func (m *model) dispatchNormalKey(key string) tea.Cmd {
	// Esc undoes one thing per press, innermost first: a pending chord, then an
	// active search highlight (the vim `:nohlsearch` gesture), then a peek at
	// what the filter hides, then a pending cut. The cut goes last so that
	// cutting, searching or peeking for the destination and pressing esc only
	// drops that — the cut survives, and another esc clears it. Only a cut is
	// dropped, never a plain copy: nothing on screen marks a copy, so clearing it
	// would be invisible.
	if key == "esc" {
		switch {
		case m.ui.Screen.PendingKey != 0:
			m.ui.Screen.PendingKey = 0
		case m.ui.Search.query != "":
			m.clearSearch()
		case m.ui.Filter.peek != "":
			m.hidePeek()
		case m.ui.Clipboard.IsCut:
			m.ui.Clipboard = ClipboardState{}
			m.ui.Screen.StatusMsg = "Cut cancelled"
		}
		return nil
	}
	if m.ui.Screen.PendingKey != 0 {
		if b := matchBinding(m.ui.Screen.PendingKey, key); b != nil {
			m.ui.Screen.PendingKey = 0
			return b.action(m)
		}
		if c := m.matchTaskCommand(m.ui.Screen.PendingKey, key); c != nil {
			m.ui.Screen.PendingKey = 0
			return m.startTaskCommand(*c)
		}
		m.ui.Screen.PendingKey = 0
	}

	runes := []rune(key)
	if len(runes) == 1 {
		if _, isChord := chordPrefixes[runes[0]]; isChord {
			if matchBinding(0, key) == nil {
				m.ui.Screen.PendingKey = runes[0]
				return nil
			}
		}
	}

	if b := matchBinding(0, key); b != nil {
		return b.action(m)
	}
	if c := m.matchTaskCommand(0, key); c != nil {
		return m.startTaskCommand(*c)
	}
	return nil
}
