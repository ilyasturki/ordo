package app

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/operations"
	"github.com/ilyasturki/ordo/internal/ui"
)

type clashChoice int

const (
	clashRenameThis clashChoice = iota
	clashShiftUp
	clashShiftDown
	clashStepUp
	clashStepDown
	clashRenameOther
	clashMerge
)

type clashOption struct {
	key    string
	choice clashChoice
	label  string
}

func (m model) clashNames() (operations.Clash, bool) {
	src, _, ok := m.mergeOffer()
	if !ok {
		return operations.Clash{}, false
	}
	p := m.project
	clash := operations.CategoryClash(&p, operations.Op{Action: "category.rename", Cat: p.Categories[src].ID, Title: m.ui.Edit.input.Value()})
	if clash == nil {
		return operations.Clash{}, false
	}
	return *clash, true
}

func (m model) clashOptions() []clashOption {
	names, ok := m.clashNames()
	if !ok {
		return nil
	}
	_, dst, _ := m.mergeOffer()
	taken := truncateText(m.project.Categories[dst].Name, 30)
	which := "this one"
	if m.ui.Edit.isAdding {
		which = "the new one"
	}
	var options []clashOption
	if len(names.ShiftUp) > 0 {
		options = append(options, clashOption{"U", clashShiftUp, "Shift up: " + describeRenames(names.ShiftUp)})
	}
	if len(names.ShiftDown) > 0 {
		options = append(options, clashOption{"D", clashShiftDown, "Shift down: " + describeRenames(names.ShiftDown)})
	}
	if names.Up != "" {
		options = append(options, clashOption{"u", clashStepUp, fmt.Sprintf("Up to “%s”", truncateText(names.Up, 30))})
	}
	if names.Down != "" {
		options = append(options, clashOption{"d", clashStepDown, fmt.Sprintf("Down to “%s”", truncateText(names.Down, 30))})
	}
	options = append(options, clashOption{"t", clashRenameThis, fmt.Sprintf("Name %s “%s”", which, truncateText(names.This, 30))})
	if len(names.ShiftUp) == 0 && len(names.ShiftDown) == 0 {
		options = append(options, clashOption{"o", clashRenameOther, fmt.Sprintf("Rename the other to “%s”", truncateText(names.Other, 30))})
	}
	return append(options, clashOption{"m", clashMerge, fmt.Sprintf("Merge into “%s”", taken)})
}

// describeRenames reads a cascade in words, the edited category's own rename last: "4 → 5, then 3 → 4".
func describeRenames(rs []operations.Rename) string {
	steps := make([]string, 0, len(rs))
	for i, r := range rs {
		from, to := changing(r.From, r.To)
		step := truncateText(from, 14) + " → " + truncateText(to, 14)
		if i == len(rs)-1 && i > 0 {
			step = "then " + step
		}
		steps = append(steps, step)
	}
	return strings.Join(steps, ", ")
}

// changing is from and to without the text they share around the number that differs.
func changing(from, to string) (string, string) {
	a, b := []rune(from), []rune(to)
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	for i > 0 && unicode.IsDigit(a[i-1]) {
		i--
	}
	a, b = a[i:], b[i:]
	j := 0
	for j < len(a) && j < len(b) && a[len(a)-1-j] == b[len(b)-1-j] {
		j++
	}
	for j > 0 && unicode.IsDigit(a[len(a)-j]) {
		j--
	}
	return string(a[:len(a)-j]), string(b[:len(b)-j])
}

func (m model) clashChoice() (ui.Choice, []clashOption) {
	_, dst, ok := m.mergeOffer()
	if !ok {
		return ui.Choice{}, nil
	}
	options := m.clashOptions()
	c := ui.Choice{
		Title:    fmt.Sprintf("“%s” is taken", truncateText(m.project.Categories[dst].Name, 30)),
		Selected: m.ui.Edit.clashPick,
	}
	for _, o := range options {
		c.Options = append(c.Options, ui.ChoiceOption{Label: o.label, Key: o.key})
	}
	if c.Selected < len(options) && options[c.Selected].choice == clashMerge {
		c.Note = m.mergeLines()
	}
	return c, options
}

func (m *model) handleClashKey(key string) {
	if key == "n" {
		key = "esc"
	}
	c, options := m.clashChoice()
	act, i := c.Handle(key)
	m.ui.Edit.clashPick = c.Selected
	switch act {
	case ui.ChoiceCancelled:
		m.ui.Edit.clash = ""
	case ui.ChoicePicked:
		m.resolveClash(options[i].choice)
	}
}

func (m *model) resolveClash(choice clashChoice) {
	if choice == clashMerge {
		m.mergeEditedCategory()
		return
	}
	src, dst, ok := m.mergeOffer()
	names, named := m.clashNames()
	if !ok || !named {
		m.cancelEditing()
		return
	}
	edited, taken := m.project.Categories[src], m.project.Categories[dst]
	typed := strings.TrimSpace(m.ui.Edit.input.Value())
	if !m.ui.Edit.isAdding {
		m.recordHistory()
	}
	var err error
	switch choice {
	case clashShiftUp, clashShiftDown:
		steps := names.ShiftUp
		if choice == clashShiftDown {
			steps = names.ShiftDown
		}
		for _, r := range steps {
			if _, err = operations.RenameCategory(&m.project, r.Cat, r.To); err != nil {
				break
			}
		}
		m.ui.Screen.StatusMsg = fmt.Sprintf("Renamed %d categories", len(steps))
	case clashRenameOther:
		if _, err = operations.RenameCategory(&m.project, taken.ID, names.Other); err == nil {
			_, err = operations.RenameCategory(&m.project, edited.ID, typed)
		}
		m.ui.Screen.StatusMsg = fmt.Sprintf("Renamed %q to %q", taken.Name, names.Other)
	case clashStepUp:
		_, err = operations.RenameCategory(&m.project, edited.ID, names.Up)
	case clashStepDown:
		_, err = operations.RenameCategory(&m.project, edited.ID, names.Down)
	default:
		_, err = operations.RenameCategory(&m.project, edited.ID, names.This)
	}
	if err != nil {
		if !m.ui.Edit.isAdding {
			m.discardLastHistory()
		}
		m.ui.Screen.StatusMsg = fmt.Sprintf("Rename failed: %v", err)
		m.ui.Edit.clash = ""
		return
	}
	m.storeTaskUpdate()
	m.ui.Modes.ToNormal()
	m.ui.Edit.reset()
	m.rebuildPositions()
	m.selectItem(selection.FocusCategory, edited.ID)
}

func (m model) clashChooserView() string {
	c, _ := m.clashChoice()
	if c.Title == "" {
		return ""
	}
	return m.choiceView(c)
}
