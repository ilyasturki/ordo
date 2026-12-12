package app

import (
	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

type DescriptionEditState struct {
	textarea      areaField
	categoryIndex int
	taskIndex     int
	original      string
	creating      bool // true when the task had no description before this edit
	paths         pathSuggest
	// menu is set after ctrl+o, which waits for the format key.
	menu bool
}

// A cut moves the live rows its IDs name, not the snapshots.
type ClipboardState struct {
	IsCut bool

	Tasks       []domain.Task
	TaskIDs     []string
	Categories  []domain.Category
	CategoryIDs []string

	// While the system clipboard still holds Text, p pastes the copy itself.
	Text string
	// False when Text never reached the clipboard (a delete, a failed write).
	Written bool
	// A copy left by pasting a cut: the rows kept their IDs.
	Moved bool
	// The project a cut was made in: a paste in another one moves the rows out of its file.
	Source, SourceName string
}

func (c ClipboardState) empty() bool {
	return len(c.Tasks) == 0 && len(c.Categories) == 0
}

type VisualState struct {
	Active           bool
	Kind             selection.FocusKind
	AnchorCategoryID string
	AnchorTaskID     string
	// AnchorOnDescription pins the anchor to the task's description row rather
	// than the task row itself — both carry the same task ID, so the ID pair
	// alone cannot tell them apart when re-resolving the anchor.
	AnchorOnDescription bool
}

// TagClipboard holds a copied tag for the "tag painter": gt grabs the focused
// task's tag, p (or p in visual mode) applies it elsewhere. Set distinguishes
// "nothing copied yet" from a copied empty tag (which pastes as a clear).
type TagClipboard struct {
	Set   bool
	Color string
}

type Screen struct {
	Width  int
	Height int
	// TopRow counts the layout's rows, not its items: an edited title wraps to
	// as many rows as it takes, so an item can outgrow the screen.
	TopRow             int
	StatusMsg          string
	PendingKey         rune
	WindowFocused      bool
	ExpandDescriptions bool
	// DescriptionFullPage is the description editor drawn over the whole screen instead of a dialog; it lasts the session.
	DescriptionFullPage bool
	HelpExpanded        bool
	// ExpandedTaskID is shown in full by `ze` until the cursor leaves it.
	ExpandedTaskID string
	// LineCapStep indexes lineCapSteps, for this session only.
	LineCapStep int
	// WheelAccum accumulates mouse-wheel events between scroll steps. Trackpads
	// and hi-res wheels emit several events per physical notch, so we only move
	// a line once wheelScrollDivisor events pile up (see wheelTick). Sign tracks
	// direction; a reversal resets it.
	WheelAccum int
	// PendingCenter defers centering the restored cursor until the first
	// WindowSizeMsg. Height is still 0 when Run restores it, and centering
	// against a zero height pins the row to the top — the very thing centering
	// exists to avoid. Cleared once consumed, so later resizes go back to
	// ensureVisible rather than yanking the view out from under the user.
	PendingCenter bool
}

// InfoState holds a read-only dialog's scroll position: the info dialog shows fields in
// full that the list clamps, so its body can outgrow the screen.
type InfoState struct {
	ScrollOffset int
}

type HelpState struct {
	Focused      int
	ScrollOffset int
	// Filtering is true while the `/` incremental filter is active; Filter holds
	// its query. The filter narrows the shortcut list, matching each row against
	// both its key and its label.
	Filtering bool
	Filter    lineField
}

type UIState struct {
	Selection     *selection.Manager
	Modes         *modes.Machine
	Screen        Screen
	Edit          EditState
	Picker        ProjectPickerState
	ConfirmDelete ConfirmDeleteState
	ConfirmLeave  ConfirmLeaveState
	Conflict      ConflictState
	Save          SaveState
	Options       OptionsState
	Filter        FilterState
	Fold          FoldState
	Board         BoardState
	// Unfolded is the fold the last J/K opened to move in; the opposite J/K right after closes it again.
	Unfolded     *autoUnfold
	ExternalEdit ExternalEditState
	URLPicker    components.URLPickerState
	YankPicker   components.YankPickerState
	Help         HelpState
	Info         InfoState
	Changelog    InfoState
	Clipboard    ClipboardState
	// Writes of Clipboard.Text not yet answered: until they land, p trusts the copy unread.
	ClipboardWrites int
	LastWrite       clipboardWrite
	// Blurs counts focus losses and child programs run, so a write answered after one never counts as fresh.
	Blurs int
	// FocusReported: a terminal that never reports focus can't vouch that no other app copied since.
	FocusReported bool
	TagClip       TagClipboard
	// TagCopiedLast records whether the most recent copy gesture was a tag copy
	// (gt) rather than a task/category cut or copy. It routes the normal-mode `p`:
	// true → paint the copied tag, false → paste the clipboard task/category.
	TagCopiedLast   bool
	Visual          VisualState
	DescriptionEdit DescriptionEditState
	TagEdit         TagEditState
	TaskCommand     TaskCommandState
	PasteChooser    PasteChooserState
	MovePicker      MovePickerState
	History         HistoryState
	Search          SearchState
	Cursor          cursorTracker
	// KeepDirUnlinked: the picker unlinked the directory, so opening a project no longer links it.
	KeepDirUnlinked bool
	layout          layoutCache
}

// projectSaver persists project snapshots asynchronously so mutations never
// block the event loop on fsync. Satisfied by *data.Saver; nil in tests, where
// storeTaskUpdate falls back to a synchronous save.
type projectSaver interface {
	Enqueue(domain.Project)
	Results() <-chan error
	Drain()
}

// cursorSaver records the focused row off the event loop, coalescing bursts of
// movement into one write. Satisfied by *data.CursorSaver; nil in tests, where
// trackCursor becomes a no-op.
type cursorSaver interface {
	Set(projectID string, cursor data.Cursor)
	Drop(projectID string)
}

// cursorTracker remembers what was last handed to the cursor saver, so the many
// events that leave the cursor where it was cost nothing. The project ID is part
// of it: the same row means a different thing after a project switch.
type cursorTracker struct {
	projectID string
	cursor    data.Cursor
}

// layoutCache memoizes the built Layout so navigation and scroll math don't
// rewalk every task each frame (buildLayout runs on every render and on every
// ensureVisible). A nil layout means "no cached value"; invalidated on any
// content or structural change. Keyed on width plus everything else that sizes
// a row without touching the project.
type layoutCache struct {
	width      int
	limits     rowLimits
	editPos    int
	editHeight int
	cut        string
	layout     *Layout
}

type Dependencies struct {
	Store        data.ProjectRepository
	Attachments  *attachments.Store
	CfgManager   config.Reader
	StateManager data.StateRepository
	Saver        projectSaver
	CursorSaver  cursorSaver
	// Already checked against the built-in keys.
	TaskCommands       []taskCommand
	helpSections       []helpSection
	helpReferenceLines []helpLine
}

func (d *Dependencies) setTaskCommands(cmds []taskCommand) {
	d.TaskCommands = cmds
	d.helpSections = buildHelpSections(cmds)
	d.helpReferenceLines = referenceLines(d.helpSections)
}

func NewUIState(sel *selection.Manager, modeMachine *modes.Machine) *UIState {
	return &UIState{
		Selection: sel,
		Modes:     modeMachine,
		Screen:    Screen{WindowFocused: true},
		Filter:    NewFilterState(),
		Fold:      NewFoldState(),
		History:   NewHistoryState(),
	}
}

func NewDependencies(store data.ProjectRepository, cfgManager config.Reader, stateManager data.StateRepository) *Dependencies {
	return &Dependencies{
		Store:        store,
		CfgManager:   cfgManager,
		StateManager: stateManager,
	}
}
