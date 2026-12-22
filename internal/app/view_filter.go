package app

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

var filterSubHints = []ui.Hint{
	{Key: "space", Label: "toggle"},
	{Key: "esc", Label: "back"},
	{Key: "f", Label: "close"},
}

func (m model) filterView() string {
	switch m.ui.Filter.View() {
	case FilterViewStatus:
		return m.filterStatusView()
	case FilterViewPriority:
		return m.filterPriorityView()
	case FilterViewCategory:
		return m.filterCategoryView()
	case FilterViewSection:
		return m.filterSectionView()
	case FilterViewTag:
		return m.filterTagView()
	default:
		return m.filterHubView()
	}
}

// filterOwnCategory is the category whose own filter the hub offers: the cursor's, else the first.
func (m model) filterOwnCategory() (domain.Category, bool) {
	cards := filterCards(m.project.Tasks)
	if len(cards) == 0 {
		return domain.Category{}, false
	}
	if id := m.cursorBlockID(); id != "" {
		if ci, err := m.project.FindCategoryByID(id); err == nil && slices.Contains(cards, m.project.CategoryAt(ci).Index) {
			return m.project.CategoryAt(ci), true
		}
	}
	ci, _ := m.project.FindCategoryByID(m.project.Tasks[cards[0]].ID)
	return m.project.CategoryAt(ci), true
}

// filterTitle names the dialog, and the category whose own filter it edits.
func (m model) filterTitle(part string) string {
	title := "Filter"
	if scope := m.ui.Filter.Scope(); scope != "" {
		if ci, err := m.project.FindCategoryByID(scope); err == nil {
			title += " · only in " + m.project.CategoryAt(ci).Name
		}
	}
	if part != "" {
		title += " · " + part
	}
	return ui.DialogTitleStyle.Render(title)
}

func (m model) filterHubView() string {
	f := &m.ui.Filter
	title := ui.DialogTitleStyle.Render("Filter Tasks")
	if f.Scope() != "" {
		title = m.filterTitle("")
	}
	if f.IsOff() && f.HasValues() {
		title += ui.MutedStyle.Render(" · off, a change turns it on")
	}
	lines := []string{title, ""}
	selected := f.HubSelected()
	row := func(kind int, label string, count int) {
		marker := "  "
		if kind == selected {
			marker = "> "
		}
		summary := ui.MutedStyle.Render("[—]")
		if count > 0 {
			summary = fmt.Sprintf("[%d active]", count)
		}
		line := fmt.Sprintf("%s%-14s %s", marker, label, summary)
		if kind == selected {
			line = ui.SelectedStyle.Render(line)
		}
		lines = append(lines, line)
	}
	for _, kind := range f.hubRows() {
		switch kind {
		case FilterHubStatus:
			row(kind, "Status", f.StatusCount())
		case FilterHubPriority:
			row(kind, "Priority", f.PriorityCount())
		case FilterHubCategory:
			row(kind, "Top-level note", f.CategoryCount())
		case FilterHubSection:
			row(kind, "Section", f.SectionCount())
		case FilterHubTag:
			row(kind, "Tag", f.TagCount())
		case FilterHubOwn:
			lines = append(lines, "", m.filterOwnLine(kind == selected))
		case FilterHubClearAll:
			lines = append(lines, m.filterClearLine(kind == selected))
		}
	}
	if f.Scope() != "" {
		lines = slices.Insert(lines, len(lines)-1, "")
	}
	hints := []ui.Hint{{Key: "enter", Label: "open"}, {Key: "q/esc/f", Label: "close"}}
	if f.Scope() != "" {
		hints = []ui.Hint{{Key: "enter", Label: "open"}, {Key: "esc", Label: "back"}, {Key: "f", Label: "close"}}
	}
	lines = append(lines, "", ui.RenderHints(hints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

// filterOwnLine offers the filter that applies to one category only, the cursor's.
func (m model) filterOwnLine(selected bool) string {
	cat, ok := m.filterOwnCategory()
	if !ok {
		return "  " + ui.MutedStyle.Render("Only in a card (none)")
	}
	summary := ui.MutedStyle.Render("[—]")
	if n := m.ui.Filter.OwnCount(cat.ID); n > 0 {
		summary = fmt.Sprintf("[%d active]", n)
	}
	label := "Only in " + truncateText(cat.Name, 24)
	if selected {
		return ui.SelectedStyle.Render("> " + label + " " + ansi.Strip(summary))
	}
	return "  " + label + " " + summary
}

func (m model) filterClearLine(selected bool) string {
	label, has := "Clear all filters", m.ui.Filter.HasValues()
	if scope := m.ui.Filter.Scope(); scope != "" {
		label, has = "Clear this top-level note's filter", m.ui.Filter.OwnCount(scope) > 0
	}
	switch {
	case selected:
		return ui.SelectedStyle.Render("> " + label)
	case !has:
		return "  " + ui.MutedStyle.Render(label)
	default:
		return "  " + label
	}
}

func (m model) filterStatusView() string {
	lines := []string{m.filterTitle("Status"), ""}
	for i, status := range filterStatuses {
		selected := i == m.ui.Filter.Selected()
		lines = append(lines, renderCheckboxLine(
			m.filterStatusLabel(status, selected),
			m.ui.Filter.IsStatusEnabled(status),
			selected,
		))
	}
	lines = append(lines, "", ui.RenderHints(filterSubHints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

func (m model) filterPriorityView() string {
	lines := []string{m.filterTitle("Priority"), ""}
	for i, p := range filterPriorities {
		selected := i == m.ui.Filter.Selected()
		lines = append(lines, renderCheckboxLine(
			m.filterPriorityLabel(p, selected),
			m.ui.Filter.IsPriorityEnabled(p),
			selected,
		))
	}
	lines = append(lines, "", ui.RenderHints(filterSubHints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

func (m model) filterCategoryView() string {
	lines := []string{ui.DialogTitleStyle.Render("Filter · Top-level note"), ""}
	cards := filterCards(m.project.Tasks)
	if len(cards) == 0 {
		lines = append(lines, ui.MutedStyle.Render("  (no titled rows)"))
	} else {
		for i, row := range cards {
			head := m.project.Tasks[row]
			label := head.Title
			lines = append(lines, renderCheckboxLine(
				label,
				m.ui.Filter.IsCategoryEnabled(head.ID),
				i == m.ui.Filter.Selected(),
			))
		}
	}
	lines = append(lines, "", ui.RenderHints(filterSubHints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

func (m model) filterSectionView() string {
	lines := []string{m.filterTitle("Section"), ""}
	refs := filterSections(m.project.Tasks)
	if len(refs) == 0 {
		lines = append(lines, ui.MutedStyle.Render("  (no separators)"))
	}
	for i, ref := range refs {
		sep := m.project.Tasks[ref]
		root := m.project.Tasks[domain.RootIndex(m.project.Tasks, ref)]
		selected := i == m.ui.Filter.Selected()
		label := strings.TrimSpace(sep.Title)
		if label == "" {
			label = ui.MutedStyle.Render("unnamed")
		}
		place := " · " + root.Title
		if !selected {
			place = ui.MutedStyle.Render(place)
		}
		lines = append(lines, renderCheckboxLine(label+place, m.ui.Filter.IsSectionEnabled(sep.ID), selected))
	}
	lines = append(lines, "", ui.RenderHints(filterSubHints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

func (m model) filterTagView() string {
	lines := []string{m.filterTitle("Tag"), ""}
	for i, color := range filterTagColors {
		lines = append(lines, renderCheckboxLine(
			formatTagFilterLabel(color),
			m.ui.Filter.IsTagEnabled(color),
			i == m.ui.Filter.Selected(),
		))
	}
	lines = append(lines, "", ui.RenderHints(filterSubHints))
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

// filterStatusLabel leads with the mark a row draws for status; a selected row keeps it unstyled, as the list does.
func (m model) filterStatusLabel(status string, selected bool) string {
	label := formatStatusLabel(status)
	style := ui.StatusStyle(status)
	if selected {
		style = lipgloss.NewStyle()
	}
	if m.deps.CfgManager.Get().StatusDisplay != config.StatusDisplayIcons {
		return style.Render(label)
	}
	return style.Render(statusIcon(status)) + " " + label
}

func (m model) filterPriorityLabel(priority string, selected bool) string {
	icon := ui.PriorityIcon(priority)
	if icon == "" {
		icon = " "
	} else if !selected {
		icon = ui.PriorityIconStyle(priority, m.deps.CfgManager.Get().PriorityColor).Render(icon)
	}
	return icon + " " + formatPriorityLabel(priority)
}

// formatTagFilterLabel renders a tag filter row: a colored dot plus the color
// name, or a plain "untagged" for the empty bucket.
func formatTagFilterLabel(color string) string {
	if color == "" {
		return "untagged"
	}
	style, _ := ui.TagDotStyle(color, false)
	return style.Render(ui.TagGlyph) + " " + tagColorName(color)
}

func renderCheckboxLine(label string, enabled, selected bool) string {
	marker := "  "
	if selected {
		marker = "> "
	}
	checkbox := "[ ]"
	if enabled {
		checkbox = "[x]"
	}
	line := fmt.Sprintf("%s%s %s", marker, checkbox, label)
	if selected {
		line = ui.SelectedStyle.Render(line)
	}
	return line
}
