package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

// pickerScrollOff keeps a small margin of context rows between the cursor and
// the top/bottom edges of the scrolled window, like vim's scrolloff. It's
// clamped to the window size, so it disengages near the list ends.
const pickerScrollOff = 1

func (m *model) openProjectPicker() {
	projects, err := m.deps.Store.ProjectSummaries()
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error loading projects: %v", err)
		if len(projects) == 0 {
			return
		}
	}

	projects = orderSummaries(m.withOpenEdits(projects))

	currentIdx := 0
	for i, p := range projects {
		if p.ID == m.project.ID {
			currentIdx = i
			break
		}
	}

	m.ui.Picker = ProjectPickerState{
		projects:     projects,
		selected:     currentIdx,
		onNew:        len(projects) == 0,
		scrollOffset: 0,
	}
	m.ui.Picker.ensureVisible(m.pickerVisibleCount())
	m.ui.Modes.ToProjectPicker()
}

// withOpenEdits dates the open project from its edits still waiting to save, which the file doesn't show yet.
func (m model) withOpenEdits(projects []data.ProjectSummary) []data.ProjectSummary {
	if m.deps.Store == nil {
		return projects
	}
	i := slices.IndexFunc(projects, func(p data.ProjectSummary) bool { return p.ID == m.project.ID })
	if n, _ := m.deps.Store.Unsaved(m.project.ID); i < 0 || n == 0 {
		return projects
	}
	projects = slices.Clone(projects)
	projects[i].UpdatedAt = domain.NowTimestamp()
	return projects
}

// orderProjects is RankProjects with each group gathered where its first project stands.
func orderProjects(projects []domain.Project) []domain.Project {
	return groupProjects(RankProjects(projects))
}

func orderSummaries(projects []data.ProjectSummary) []data.ProjectSummary {
	return groupProjects(rankBy(projects, summaryKey))
}

// RankProjects is the order the phone, the web and the picker's workspace lists share: pinned
// first, then the last change (updated_at) newest first, then the name.
func RankProjects(projects []domain.Project) []domain.Project {
	return rankBy(projects, func(p domain.Project) rankKey {
		return rankKey{p.ID, p.Name, p.Group, p.UpdatedAt, p.Pinned}
	})
}

type rankKey struct {
	id, name, group, updatedAt string
	pinned                     bool
}

func summaryKey(p data.ProjectSummary) rankKey {
	return rankKey{p.ID, p.Name, p.Group, p.UpdatedAt, p.Pinned}
}

func rankBy[T any](projects []T, key func(T) rankKey) []T {
	ranked := slices.Clone(projects)
	slices.SortStableFunc(ranked, func(a, b T) int {
		ka, kb := key(a), key(b)
		return cmp.Or(
			-cmp.Compare(pinRank(ka.pinned), pinRank(kb.pinned)),
			parseUpdated(kb.updatedAt).Compare(parseUpdated(ka.updatedAt)),
			cmp.Compare(strings.ToLower(ka.name), strings.ToLower(kb.name)),
			cmp.Compare(ka.id, kb.id),
		)
	})
	return ranked
}

func pinRank(pinned bool) int {
	if pinned {
		return 1
	}
	return 0
}

func parseUpdated(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func (m model) handleProjectPickerKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	if m.ui.Picker.isAdding {
		return m.handlePickerAddKey(msg)
	}
	if m.ui.Picker.grouping {
		return m.handlePickerGroupKey(msg)
	}
	if m.ui.Picker.choosingGroup {
		return m.handleGroupChoiceKey(msg)
	}
	if m.ui.Picker.filtering {
		return m.handlePickerFilterKey(msg)
	}
	visible := m.pickerVisibleCount()
	if m.ui.Picker.moving() && slices.Contains([]string{"a", "l", "d", "m", "p"}, msg.String()) {
		return m, nil
	}
	switch msg.String() {
	case "p":
		m.togglePickedPin()
	case "/":
		if len(m.ui.Picker.projects) > 0 {
			m.ui.Picker.startFiltering()
		}
	case "a":
		m.ui.Picker.startAdding()
	case "j", "down":
		m.ui.Picker.moveSelection(1, visible)
	case "k", "up":
		m.ui.Picker.moveSelection(-1, visible)
	case "ctrl+d":
		m.ui.Picker.moveSelection(halfPage(visible), visible)
	case "ctrl+u":
		m.ui.Picker.moveSelection(-halfPage(visible), visible)
	case "ctrl+f", "pgdown":
		m.ui.Picker.moveSelection(visible, visible)
	case "ctrl+b", "pgup":
		m.ui.Picker.moveSelection(-visible, visible)
	case "g", "home":
		m.ui.Picker.jumpToFirst(visible)
	case "G", "end":
		m.ui.Picker.jumpToLast(visible)
	case "enter":
		if m.ui.Picker.isOnNewProject() {
			m.ui.Picker.startAdding()
		} else {
			m.selectProject()
		}
	case "l":
		if m.onLinkedRow() {
			m.unlinkDir()
		} else {
			m.linkSelectedProject()
		}
	case "d":
		m.initiateProjectDelete()
	case "m":
		m.startGroupChoice()
	case "esc", "q":
		if m.project.ID == "" {
			return m, tea.Quit
		}
		m.ui.Screen.StatusMsg = ""
		m.ui.Picker.reset()
		m.ui.Modes.ToNormal()
	}
	return m, nil
}

func (m *model) linkSelectedProject() {
	if m.ui.Picker.isOnNewProject() {
		return
	}
	project := m.ui.Picker.projects[m.ui.Picker.selected]
	if err := m.deps.StateManager.SetProjectForDir(project.ID); err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error linking directory: %v", err)
		return
	}
	m.ui.KeepDirUnlinked = false
	m.openPickedProject(fmt.Sprintf("Linked this directory to %s", project.Name))
}

func (m *model) onLinkedRow() bool {
	if m.ui.Picker.isOnNewProject() || m.ui.Picker.selected >= len(m.ui.Picker.projects) {
		return false
	}
	linked := m.linkedProjectID()
	return linked != "" && m.ui.Picker.projects[m.ui.Picker.selected].ID == linked
}

func (m model) linkedProjectID() string {
	if m.deps.StateManager == nil {
		return ""
	}
	return m.deps.StateManager.GetProjectForDir()
}

func (m *model) unlinkDir() {
	project := m.ui.Picker.projects[m.ui.Picker.selected]
	if _, err := m.deps.StateManager.UnlinkDir(); err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error unlinking directory: %v", err)
		return
	}
	m.ui.KeepDirUnlinked = true
	m.ui.Screen.StatusMsg = fmt.Sprintf("Unlinked this directory from %s", project.Name)
}

// linkDirIfUnset links the directory to a project it opens only while it has no
// link, and not at all after an unlink this session.
func (m *model) linkDirIfUnset(projectID string) {
	if !m.ui.KeepDirUnlinked {
		linkDirIfUnset(m.deps.StateManager, projectID)
	}
}

func (m *model) initiateProjectDelete() {
	if m.ui.Picker.isOnNewProject() {
		return
	}
	if len(m.ui.Picker.projects) <= 1 {
		m.ui.Screen.StatusMsg = "Cannot delete the only project"
		return
	}
	selectedProject := m.ui.Picker.projects[m.ui.Picker.selected]
	m.ui.ConfirmDelete = ConfirmDeleteState{
		Kind:      ConfirmDeleteProject,
		ProjectID: selectedProject.ID,
	}
	m.ui.Modes.ToConfirmDelete()
}

func (m *model) confirmDeleteProject() {
	deleteID := m.ui.ConfirmDelete.ProjectID
	if deleteID == "" {
		return
	}

	var deletedProjectName string
	for _, p := range m.ui.Picker.projects {
		if p.ID == deleteID {
			deletedProjectName = p.Name
			break
		}
	}

	if err := m.deps.Store.DeleteProject(deleteID); err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error deleting project: %v", err)
		m.ui.ConfirmDelete.reset()
		m.ui.Modes.ToProjectPicker()
		return
	}

	if m.linkedProjectID() == deleteID {
		_, _ = m.deps.StateManager.UnlinkDir()
	}
	_ = m.deps.StateManager.DeleteLastOpened(deleteID)
	_ = m.deps.StateManager.DeleteCursor(deleteID)
	_ = m.deps.StateManager.SetBoard(deleteID, false)
	m.forgetPendingCursor(deleteID)

	if m.project.ID == deleteID {
		projects, err := m.deps.Store.ListProjects()
		if err != nil {
			m.ui.Screen.StatusMsg = fmt.Sprintf("Error loading projects: %v", err)
			m.ui.ConfirmDelete.reset()
			m.ui.Modes.ToProjectPicker()
			return
		}
		if len(projects) > 0 {
			next, err := m.deps.Store.LoadProjectByID(projects[0].ID)
			if err != nil {
				m.ui.Screen.StatusMsg = fmt.Sprintf("Error loading project: %v", err)
				m.ui.ConfirmDelete.reset()
				m.ui.Modes.ToProjectPicker()
				return
			}
			m.project = next
			m.checkSaves()
			m.linkDirIfUnset(m.project.ID)
			m.ui.Filter = loadFilterState(m.deps.StateManager, m.project)
			m.ui.Fold = loadFoldState(m.deps.StateManager, m.project)
			m.loadBoard()
			m.ui.History.Reset()
			m.rebuildPositions()
			m.applyStoredCursor()
			// Reset first: centering is a no-op on an empty project, which would
			// otherwise inherit the deleted project's scroll offset.
			m.ui.Screen.TopRow = 0
			m.centerOnSelected()
		}
	}

	projects, err := m.deps.Store.ProjectSummaries()
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error reloading projects: %v", err)
	}
	if err == nil || len(projects) > 0 {
		projects = orderSummaries(m.withOpenEdits(projects))
		m.ui.Picker.projects = projects
		if m.ui.Picker.selected >= len(projects) {
			m.ui.Picker.selected = len(projects) - 1
		}
		if m.ui.Picker.selected < 0 {
			m.ui.Picker.selected = 0
		}
		m.ui.Picker.ensureVisible(m.pickerVisibleCount())
	}

	m.ui.Screen.StatusMsg = fmt.Sprintf("Deleted project: %s", deletedProjectName)
	m.ui.ConfirmDelete.reset()
	m.ui.Modes.ToProjectPicker()
}

func (m model) handlePickerAddKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.createProjectFromPicker()
		return m, nil
	case "esc":
		m.ui.Picker.cancelAdding()
		return m, nil
	}
	var cmd tea.Cmd
	m.ui.Picker.input, cmd = m.ui.Picker.input.Update(msg)
	sanitizeInput(&m.ui.Picker.input)
	return m, cmd
}

// handlePickerFilterKey drives the type-to-filter sub-mode. Delete (d) isn't
// handled here — its key is filter text — so that action stays operating on the
// full, unfiltered list.
func (m model) handlePickerFilterKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	visible := m.pickerVisibleCount()
	switch msg.String() {
	case "esc":
		m.ui.Picker.cancelFiltering(visible)
		return m, nil
	case "enter":
		if len(m.ui.Picker.projects) > 0 {
			m.selectProject()
		}
		return m, nil
	case "down", "ctrl+n":
		m.ui.Picker.moveWithinProjects(1, visible)
		return m, nil
	case "up", "ctrl+p":
		m.ui.Picker.moveWithinProjects(-1, visible)
		return m, nil
	}
	return m, m.updatePickerFilter(msg)
}

func (m *model) updatePickerFilter(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.ui.Picker.filter, cmd = m.ui.Picker.filter.Update(msg)
	sanitizeInput(&m.ui.Picker.filter)
	m.ui.Picker.query = m.ui.Picker.filter.Value()
	m.ui.Picker.applyFilter(m.pickerVisibleCount())
	return cmd
}

func (m *model) createProjectFromPicker() {
	name := strings.TrimSpace(m.ui.Picker.input.Value())
	if name == "" {
		m.ui.Picker.cancelAdding()
		return
	}
	if m.holdsUnsaved() {
		m.confirmLeave(ConfirmLeaveState{Kind: leaveCreate})
		return
	}
	m.createPickedProject(name)
}

func (m *model) createPickedProject(name string) {
	project, err := m.deps.Store.CreateProject(name)
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error: %v", err)
		return
	}

	m.linkDirIfUnset(project.ID)

	// The project we are leaving keeps its cursor for the next time it is opened.
	m.saveCursorState()

	m.project = project
	m.checkSaves()
	m.ui.Filter = NewFilterState()
	m.ui.Fold = NewFoldState()
	m.loadBoard()
	m.ui.History.Reset()
	m.rebuildPositions()
	m.ui.Selection.SetSelected(findFirstTaskIndex(m.ui.Selection.Positions()))
	m.ui.Screen.TopRow = 0

	m.ensureVisible()
	m.ui.Screen.StatusMsg = fmt.Sprintf("Created project: %s", project.Name)
	m.ui.Picker.reset()
	m.ui.Modes.ToNormal()
}

func (m *model) selectProject() {
	if m.ui.Picker.moving() {
		m.chooseMoveProject()
		return
	}
	m.openPickedProject("")
}

func (m *model) openPickedProject(status string) {
	if m.ui.Picker.selected < 0 || m.ui.Picker.selected >= len(m.ui.Picker.projects) {
		m.ui.Picker.reset()
		m.ui.Modes.ToNormal()
		return
	}

	selectedProject := m.ui.Picker.projects[m.ui.Picker.selected]
	if selectedProject.ID == m.project.ID {
		m.ui.Screen.StatusMsg = status
		m.ui.Picker.reset()
		m.ui.Modes.ToNormal()
		return
	}
	if m.holdsUnsaved() {
		m.confirmLeave(ConfirmLeaveState{Kind: leaveSwitch, status: status})
		return
	}
	m.switchToPicked(status)
}

func (m *model) switchToPicked(status string) {
	selectedProject := m.ui.Picker.projects[m.ui.Picker.selected]
	project, err := m.deps.Store.LoadProject(selectedProject.ID)
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error loading project: %v", err)
		m.ui.Picker.reset()
		m.ui.Modes.ToNormal()
		return
	}

	// Switching to an existing project is a transient, session-only view change:
	// only establish a directory link when none exists yet, never override one.
	// The link is changed deliberately via `l` here or `project link`/`add`.
	m.linkDirIfUnset(project.ID)

	// Hand the outgoing project its cursor back before adopting the incoming
	// project's, so switching away and back returns to the same row.
	m.saveCursorState()

	m.project = project
	m.checkSaves()
	m.ui.Filter = loadFilterState(m.deps.StateManager, project)
	m.ui.Fold = loadFoldState(m.deps.StateManager, project)
	m.loadBoard()
	m.ui.History.Reset()
	m.rebuildPositions()
	m.applyStoredCursor()
	// Reset first: centering is a no-op on an empty project, which would
	// otherwise inherit the previous project's scroll offset.
	m.ui.Screen.TopRow = 0
	// Center rather than ensureVisible — reopening a project carries no
	// information about where the view sat, so a restored row deep in the list
	// would otherwise arrive pinned to the bottom edge.
	m.centerOnSelected()

	m.ui.Screen.StatusMsg = cmp.Or(status, fmt.Sprintf("Switched to: %s", project.Name))
	m.ui.Picker.reset()
	m.ui.Modes.ToNormal()
}

// halfPage is the slot delta for a half-page jump, never less than one row.
func halfPage(visible int) int {
	if visible < 2 {
		return 1
	}
	return visible / 2
}

// moveSelection moves the cursor by delta over the flattened list (New Project
// then projects), so j/k and paging cross the New Project boundary uniformly.
func (p *ProjectPickerState) moveSelection(delta, visible int) {
	p.setVirtual(p.virtualIndex() + delta)
	p.ensureVisible(visible)
}

// moveWithinProjects steps the cursor over the projects only, never the pinned
// New Project row — used while filtering, where that row is hidden.
func (p *ProjectPickerState) moveWithinProjects(delta, visible int) {
	if len(p.projects) == 0 {
		return
	}
	p.onNew = false
	p.selected = max(0, min(p.selected+delta, len(p.projects)-1))
	p.ensureVisible(visible)
}

// applyFilter recomputes the displayed projects from the snapshot in allProjects
// and the current query (smartcase substring match on name), resetting the
// cursor to the first match. An empty query restores the full list.
func (p *ProjectPickerState) applyFilter(visible int) {
	if p.query == "" {
		p.projects = p.allProjects
	} else {
		filtered := make([]data.ProjectSummary, 0, len(p.allProjects))
		for _, pr := range p.allProjects {
			if ui.Contains(pr.Name, p.query) {
				filtered = append(filtered, pr)
			}
		}
		p.projects = filtered
	}
	p.onNew = false
	p.selected = max(0, slices.IndexFunc(p.projects, func(pr data.ProjectSummary) bool {
		return strings.EqualFold(pr.Name, p.query)
	}))
	p.scrollOffset = 0
	p.ensureVisible(visible)
}

// jumpToFirst/jumpToLast target the first/last project (not the pinned New
// Project row, which is reached by arrowing up past the top), mirroring g/G on
// the main list.
func (p *ProjectPickerState) jumpToFirst(visible int) {
	p.setVirtual(1)
	p.ensureVisible(visible)
}

func (p *ProjectPickerState) jumpToLast(visible int) {
	p.setVirtual(len(p.projects))
	p.ensureVisible(visible)
}

// ensureVisible scrolls the projects window so the selected project stays
// visible, keeping a pickerScrollOff margin of context rows from the edges
// where the list is long enough to allow it. New Project is pinned outside the
// window, so selecting it leaves the scroll position untouched (just clamped).
func (p *ProjectPickerState) ensureVisible(visible int) {
	if visible < 1 {
		visible = 1
	}
	rows := pickerRows(p.projects)
	n := len(rows)

	if !p.onNew {
		scrollOff := pickerScrollOff
		if maxOff := (visible - 1) / 2; scrollOff > maxOff {
			scrollOff = maxOff
		}

		row := max(slices.IndexFunc(rows, func(r pickerRow) bool { return r.project == p.selected }), 0)
		top := row
		if top > 0 && rows[top-1].project < 0 {
			top--
		}
		if top < p.scrollOffset+scrollOff {
			p.scrollOffset = top - scrollOff
		}
		if row > p.scrollOffset+visible-1-scrollOff {
			p.scrollOffset = row - visible + 1 + scrollOff
		}
	}

	maxOffset := n - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if p.scrollOffset > maxOffset {
		p.scrollOffset = maxOffset
	}
	if p.scrollOffset < 0 {
		p.scrollOffset = 0
	}
}
