package app

import (
	"fmt"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

type confirmPick int

const (
	confirmCancel confirmPick = iota
	confirmDelete
	confirmKeepChildren
)

var (
	deleteOption = ui.ChoiceOption{Label: "Delete", Key: "d", Aliases: []string{"y"}, Danger: true}
	cancelOption = ui.ChoiceOption{Label: "Cancel", Key: "c", Aliases: []string{"n"}}
)

func (m model) confirmDeleteChoice() (ui.Choice, []confirmPick) {
	c := ui.Choice{Selected: m.ui.ConfirmDelete.Pick, Options: []ui.ChoiceOption{deleteOption, cancelOption}}
	picks := []confirmPick{confirmDelete, confirmCancel}
	switch m.ui.ConfirmDelete.Kind {
	case ConfirmDeleteProject:
		// A project delete can't be undone, and d opened it: a doubled d must not delete.
		c.Options[0].Key = ""
		c.Title = m.confirmDeleteProjectTitle()
	case ConfirmDeleteVisualRange:
		c.Title = m.confirmDeleteVisualRangeTitle()
	default:
		var keep string
		c.Title, keep = m.confirmDeleteSelectionTitle()
		if keep != "" {
			c.Options = []ui.ChoiceOption{deleteOption, {Label: keep, Key: "s"}, cancelOption}
			picks = []confirmPick{confirmDelete, confirmKeepChildren, confirmCancel}
		}
	}
	return c, picks
}

func (m model) confirmDeleteView() string {
	c, _ := m.confirmDeleteChoice()
	if c.Title == "" {
		return ""
	}
	return m.choiceView(c)
}

func (m model) confirmDeleteSelectionTitle() (title, keep string) {
	position, ok := m.selectedPosition()
	if !ok || position.Kind == selection.FocusProject {
		return "", ""
	}
	children := m.deletedChildren(position)
	task := m.project.Tasks[position.Row]
	if children > 0 {
		kind := "task"
		if task.IsNote() {
			kind = "note"
		}
		return fmt.Sprintf("Delete %s %q and the %d row%s under it?", kind, truncateText(task.Title, 30), children, plural(children, "", "s")), "Keep its rows"
	}
	return fmt.Sprintf("Delete task %q?", truncateText(task.Title, 30)), ""
}

func (m model) confirmDeleteVisualRangeTitle() string {
	return "Delete " + rowCount(len(m.ui.ConfirmDelete.TaskIDs)) + "?"
}

// mergeLines tell what merging the edited note into the one whose name it took does.
func (m model) mergeLines() []string {
	srcRow, dstRow, ok := m.mergeOffer()
	if !ok {
		return nil
	}
	tasks := m.project.Tasks
	target := truncateText(tasks[dstRow].Title, 30)
	srcName := truncateText(tasks[srcRow].Title, 30)
	count := len(domain.Subtree(tasks, srcRow))
	moved := "Its " + rowCount(count) + " move"
	switch {
	case m.ui.Edit.isAdding:
		return []string{fmt.Sprintf("The new note is dropped and the cursor moves to %q.", target)}
	case count == 0:
		return []string{fmt.Sprintf("%q is empty, so it is deleted.", srcName)}
	}
	return []string{
		fmt.Sprintf("%s to the end of %q under a %q separator,", moved, target, srcName),
		"then the note is deleted. u undoes it.",
	}
}

func (m model) confirmDeleteProjectTitle() string {
	var projectName string
	for _, p := range m.ui.Picker.projects {
		if p.ID == m.ui.ConfirmDelete.ProjectID {
			projectName = p.Name
			break
		}
	}
	return fmt.Sprintf("Delete project %q?", truncateText(projectName, 30))
}
