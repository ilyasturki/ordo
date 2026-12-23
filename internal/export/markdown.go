package export

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

var (
	projectHeaderRe  = regexp.MustCompile(`^#\s+(.+)$`)
	categoryHeaderRe = regexp.MustCompile(`^##\s+(.+)$`)
	// A row sits two spaces deeper than its parent, a description four deeper than its row, so the
	// two never mix.
	taskLineRe       = regexp.MustCompile(`^( *)-\s+\[([ x\-~])\]\s+(.+)$`)
	prioritySuffixRe = regexp.MustCompile(`\s+\((critical|high|medium|low|trivial)\)\s*$`)
	// A labeled separator is a level-3 heading (### label); a bare one is a
	// thematic break (--- or longer). Neither collides with the project (#) or
	// category (##) headers, which both require whitespace after their hashes.
	separatorLabelRe = regexp.MustCompile(`^###\s+(.+)$`)
	separatorBreakRe = regexp.MustCompile(`^-{3,}\s*$`)
	// A note is a blockquote at a row's indent, so a description's quote stays in the description.
	noteLineRe  = regexp.MustCompile(`^( *)>\s?(.*)$`)
	headerKeyRe = regexp.MustCompile(`^[\p{L}\p{N}_][^:]*:(\s|$)`)
	// A rule that is no separator ends a category: the rows under it sit at the top level.
	topLevelRe = regexp.MustCompile(`^\*{3,}\s*$`)
)

// pinnedMark, on the line above a heading or a top-level row, pins it without showing once rendered.
const pinnedMark = "<!-- pinned -->"

// descriptionMark opens a category's description under its heading: without it, its indented lines
// could not be told from a hand-written file's indented rows.
const descriptionMark = "<!-- description -->"

func statusToMarker(status string) string {
	switch status {
	case domain.StatusCompleted:
		return "x"
	case domain.StatusCancelled:
		return "-"
	case domain.StatusInProgress:
		return "~"
	default:
		return " "
	}
}

func markerToStatus(marker string) string {
	switch marker {
	case "x":
		return domain.StatusCompleted
	case "-":
		return domain.StatusCancelled
	case "~":
		return domain.StatusInProgress
	default:
		return domain.StatusTodo
	}
}

const (
	descriptionIndent = "    "
	levelIndent       = "  "
)

type Options struct {
	// Rewrite maps each task's title and description on the way out; nil keeps them.
	Rewrite func(string) string
}

func (o Options) text(s string) string {
	if o.Rewrite == nil {
		return s
	}
	return o.Rewrite(s)
}

// CategoryMarkdown is the i-th top-level row as markdown: a note under its "##" heading, a task or
// a separator with the rows under it and no heading.
func CategoryMarkdown(project domain.Project, i int, opts Options) string {
	var sb strings.Builder
	c := project.Categories()[i]
	if c.Loose {
		writeRows(&sb, project.Tasks[c.Index:c.Index+1+len(c.Tasks)], opts)
	} else {
		writeCategory(&sb, domain.EscapeSlashes(c.Name), "", c, opts)
	}
	return sb.String()
}

// headingSep once split a sub-category's heading from its parent's; a "/" inside a name is
// written `\/`, so it never reads as one.
const headingSep = " / "

func LineMarkdown(task domain.Task) string {
	if task.IsNote() {
		return "> " + task.Title
	}
	if label := strings.TrimSpace(task.Title); label != "" {
		return "### " + label
	}
	return "---"
}

func writeCategory(sb *strings.Builder, heading, description string, cat domain.Category, opts Options) {
	fmt.Fprintf(sb, "## %s\n\n", heading)
	if description != "" {
		sb.WriteString(descriptionMark + "\n")
		writeDescription(sb, "", opts.text(description))
		sb.WriteByte('\n')
	}
	writeRows(sb, cat.Tasks, opts)
}

func writeDescription(sb *strings.Builder, indent, description string) {
	for _, line := range strings.Split(description, "\n") {
		if line != "" {
			sb.WriteString(indent + descriptionIndent + line)
		}
		sb.WriteByte('\n')
	}
}

func writeRows(sb *strings.Builder, tasks []domain.Task, opts Options) {
	depths := domain.Depths(tasks)
	for i, task := range tasks {
		if task.Pinned && task.ParentID == "" {
			sb.WriteString(pinnedMark + "\n")
		}
		indent := strings.Repeat(levelIndent, depths[i])
		if task.IsTask() {
			line := fmt.Sprintf("%s- [%s] %s", indent, statusToMarker(task.Status), opts.text(task.Title))
			if priority := domain.CanonicalPriority(task.Priority); priority != domain.PriorityMedium {
				line += fmt.Sprintf(" (%s)", priority)
			}
			sb.WriteString(line)
		} else {
			sb.WriteString(indent + LineMarkdown(task))
		}
		sb.WriteByte('\n')
		if task.Description != "" && !task.IsSeparator() {
			writeDescription(sb, indent, opts.text(task.Description))
		}
	}
}

func ExportMarkdown(project domain.Project, w io.Writer, opts Options) error {
	if _, err := fmt.Fprintf(w, "# %s\n", project.Name); err != nil {
		return err
	}
	var sb strings.Builder
	afterCategory, inRows := false, false
	for _, c := range project.Categories() {
		head := project.Tasks[c.Index]
		if !c.Loose {
			sb.WriteByte('\n')
			if c.Pinned {
				sb.WriteString(pinnedMark + "\n")
			}
			writeCategory(&sb, domain.EscapeSlashes(c.Name), head.Description, c, opts)
			afterCategory, inRows = true, false
			continue
		}
		if !inRows {
			if afterCategory {
				sb.WriteString("\n***\n")
			}
			sb.WriteByte('\n')
			inRows = true
		}
		// A "---" right under a line of text would read as a heading.
		if head.IsSeparator() && strings.TrimSpace(head.Title) == "" && !strings.HasSuffix(sb.String(), "\n\n") {
			sb.WriteByte('\n')
		}
		writeRows(&sb, project.Tasks[c.Index:c.Index+1+len(c.Tasks)], opts)
	}
	_, err := io.WriteString(w, sb.String())
	return err
}

func ImportMarkdown(r io.Reader, projectName string) (domain.Project, error) {
	scanner := bufio.NewScanner(r)

	var parsedName string
	var sections []categoryData
	// What comes before the first heading is at the top level.
	section := categoryData{top: true}
	pin := false
	open := func(next categoryData) {
		sections = append(sections, section)
		section = next
	}
	add := func(td taskData) {
		td.pinned, pin = pin && section.top && td.depth == 0, false
		section.tasks = append(section.tasks, td)
	}

	// Blank lines between description chunks are buffered so trailing blanks
	// (which aren't part of the description) don't accidentally extend it.
	var currentTask *taskData
	var descBuf []string
	var pendingBlanks int

	flushDescription := func() {
		if currentTask == nil {
			return
		}
		if len(descBuf) > 0 {
			currentTask.description = strings.Join(descBuf, "\n")
		}
		currentTask = nil
		descBuf = nil
		pendingBlanks = 0
	}

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return domain.Project{}, err
	}

	for _, line := range skipFrontMatter(lines) {
		if line == descriptionMark && !section.top && len(section.tasks) == 0 {
			flushDescription()
			currentTask = &section.head
			continue
		}

		if line == pinnedMark {
			flushDescription()
			pin = true
			continue
		}

		if topLevelRe.MatchString(line) {
			flushDescription()
			open(categoryData{top: true})
			continue
		}

		if m := projectHeaderRe.FindStringSubmatch(line); m != nil {
			flushDescription()
			parsedName = strings.TrimSpace(m[1])
			continue
		}

		if m := categoryHeaderRe.FindStringSubmatch(line); m != nil {
			flushDescription()
			open(categoryData{name: strings.TrimSpace(m[1]), pinned: pin})
			pin = false
			continue
		}

		if m := separatorLabelRe.FindStringSubmatch(line); m != nil {
			flushDescription()
			add(taskData{
				kind:  domain.KindSeparator,
				title: strings.TrimSpace(m[1]),
			})
			continue
		}

		if separatorBreakRe.MatchString(line) {
			flushDescription()
			add(taskData{kind: domain.KindSeparator})
			continue
		}

		inDescription := func(indent string) bool {
			return currentTask != nil && len(indent) >= len(levelIndent)*currentTask.depth+len(descriptionIndent)
		}

		if m := noteLineRe.FindStringSubmatch(line); m != nil && !inDescription(m[1]) {
			depth := section.depthOf(m[1])
			flushDescription()
			// A quote at the top level is prose, not a category without a heading.
			if text := strings.TrimSpace(m[2]); text != "" && !(section.top && depth == 0) {
				add(taskData{kind: domain.KindNote, title: text, depth: depth})
				currentTask = &section.tasks[len(section.tasks)-1]
			}
			continue
		}

		if m := taskLineRe.FindStringSubmatch(line); m != nil && !inDescription(m[1]) {
			depth := section.depthOf(m[1])
			flushDescription()
			marker := m[2]
			title := strings.TrimSpace(m[3])
			var priority string
			if pm := prioritySuffixRe.FindStringSubmatch(title); pm != nil {
				priority = pm[1]
				title = strings.TrimSpace(prioritySuffixRe.ReplaceAllString(title, ""))
			}
			add(taskData{
				title:    title,
				status:   markerToStatus(marker),
				priority: priority,
				depth:    depth,
			})
			currentTask = &section.tasks[len(section.tasks)-1]
			continue
		}

		if currentTask != nil {
			if strings.TrimSpace(line) == "" {
				pendingBlanks++
				continue
			}
			if strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") {
				for i := 0; i < pendingBlanks; i++ {
					descBuf = append(descBuf, "")
				}
				pendingBlanks = 0
				descBuf = append(descBuf, dedentDescription(line, currentTask.depth))
				continue
			}
			flushDescription()
		}
	}
	flushDescription()
	sections = append(sections, section)

	name := projectName
	if name == "" {
		name = parsedName
	}
	if name == "" {
		name = "Imported Project"
	}

	project, err := domain.NewProject(name)
	if err != nil {
		return domain.Project{}, err
	}

	var legacy []domain.Category
	descriptions := map[string]string{}
	// Top-level rows, each run kept with the ID of the category it was written above.
	type run struct {
		rows  []domain.Task
		above string
	}
	var runs []run
	waiting := 0
	for _, cd := range sections {
		rows, err := cd.rows()
		if err != nil {
			return domain.Project{}, err
		}
		if cd.top {
			if len(rows) > 0 {
				runs = append(runs, run{rows: rows})
			}
			continue
		}
		// A repeated heading continues the category it names.
		parentID, name := headingParent(legacy, cd.name)
		at := slices.IndexFunc(legacy, func(c domain.Category) bool {
			return c.LegacyParentID == parentID && domain.NormalizeName(c.Name) == domain.NormalizeName(name)
		})
		if at < 0 {
			fresh, err := domain.NewCategory(name)
			if err != nil {
				return domain.Project{}, err
			}
			fresh.LegacyParentID, fresh.Pinned = parentID, cd.pinned
			legacy = append(legacy, fresh)
			at = len(legacy) - 1
			if parentID == "" {
				for ; waiting < len(runs); waiting++ {
					runs[waiting].above = fresh.ID
				}
			}
		}
		legacy[at].Tasks = append(legacy[at].Tasks, rows...)
		if d := cd.head.description; d != "" {
			id := legacy[at].ID
			descriptions[id] = strings.TrimPrefix(descriptions[id]+"\n"+d, "\n")
		}
	}
	// An export older than the row tree headed a sub-category "parent / name": it folds into a note.
	project.LegacyCategories = legacy
	domain.NormalizeNesting(&project)
	for i, row := range project.Tasks {
		if d, ok := descriptions[row.ID]; ok {
			project.Tasks[i].Description = d
		}
	}
	for _, r := range runs {
		at := slices.IndexFunc(project.Tasks, func(t domain.Task) bool { return t.ID == r.above })
		if at < 0 {
			at = len(project.Tasks)
		}
		project.Tasks = slices.Insert(project.Tasks, at, r.rows...)
	}
	project.SettlePinned()

	return project, nil
}

// skipFrontMatter drops a leading "---" block of metadata; any other "---" is a separator, its rows kept.
func skipFrontMatter(lines []string) []string {
	rule := func(line string) bool { return strings.TrimRight(line, " ") == "---" }
	if len(lines) > 0 && rule(lines[0]) {
		if end := slices.IndexFunc(lines[1:], rule); end >= 0 && isMetadata(lines[1:end+1]) {
			return lines[end+2:]
		}
	}
	return lines
}

func isMetadata(block []string) bool {
	keyed := false
	for _, line := range block {
		switch {
		case headerKeyRe.MatchString(line):
			keyed = true
		case strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##"):
		// A list or a wrapped value under a key; "- [ ]" is a task.
		case keyed && !taskLineRe.MatchString(line) && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "- ")):
		default:
			return false
		}
	}
	return true
}

// rows builds the section's rows, each under the row one level up.
func (c categoryData) rows() ([]domain.Task, error) {
	rows := make([]domain.Task, 0, len(c.tasks))
	// The row each depth last held, so a row finds its parent one level up.
	var open []string
	for _, td := range c.tasks {
		var row domain.Task
		if td.kind != "" {
			line, err := domain.NewLine(td.kind, td.title)
			if err != nil {
				return nil, err
			}
			line.Description = td.description
			row = line
		} else {
			task, err := domain.NewTask(td.title)
			if err != nil {
				return nil, err
			}
			if err := task.SetStatus(td.status); err != nil {
				return nil, err
			}
			if td.priority != "" {
				if err := task.SetPriority(td.priority); err != nil {
					return nil, err
				}
			}
			task.Description = td.description
			row = task
		}
		row.Pinned = td.pinned
		if !row.Nests() {
			open = nil
		} else {
			depth := min(td.depth, len(open))
			if depth > 0 {
				row.ParentID = open[depth-1]
			}
			open = append(open[:depth], row.ID)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func headingParent(cats []domain.Category, heading string) (parentID, name string) {
	for i := 0; i < len(heading); i++ {
		if strings.HasPrefix(heading[i:], `\/`) {
			i++
			continue
		}
		if !strings.HasPrefix(heading[i:], headingSep) {
			continue
		}
		parent, child := domain.UnescapeSlashes(heading[:i]), domain.UnescapeSlashes(heading[i+len(headingSep):])
		p := slices.IndexFunc(cats, func(c domain.Category) bool {
			return c.LegacyParentID == "" && domain.NormalizeName(c.Name) == domain.NormalizeName(parent)
		})
		if p >= 0 && child != "" {
			return cats[p].ID, child
		}
	}
	return "", domain.UnescapeSlashes(heading)
}

func dedentDescription(line string, depth int) string {
	if rest, ok := strings.CutPrefix(line, strings.Repeat(levelIndent, depth)+descriptionIndent); ok {
		return rest
	}
	return strings.TrimLeft(line, " \t")
}

type categoryData struct {
	name        string
	top, pinned bool
	tasks       []taskData
	// head holds the category's own description.
	head taskData
}

// depthOf reads a row's level off its indent: at most one deeper than the row above, none below a separator.
func (c *categoryData) depthOf(indent string) int {
	if len(indent) == 0 || len(c.tasks) == 0 {
		return 0
	}
	last := c.tasks[len(c.tasks)-1]
	if last.kind == domain.KindSeparator {
		return 0
	}
	return min(max(1, len(indent)/len(levelIndent)), last.depth+1)
}

type taskData struct {
	title       string
	status      string
	priority    string
	description string
	kind        string
	depth       int
	pinned      bool
}
