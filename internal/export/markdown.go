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
	noteLineRe = regexp.MustCompile(`^( *)>\s?(.*)$`)
)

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

func CategoryMarkdown(project domain.Project, i int, opts Options) string {
	var sb strings.Builder
	writeCategory(&sb, CategoryHeading(project, i), categoryAt(project, i), opts)
	return sb.String()
}

// categoryAt is the i-th top-level row as a category: a loose task or separator keeps its own row
// under the heading "Untitled".
func categoryAt(project domain.Project, i int) domain.Category {
	c := project.Categories()[i]
	if c.Loose {
		c.Name = "Untitled"
		c.Tasks = project.Tasks[c.Index : c.Index+1+len(c.Tasks)]
	}
	return c
}

// headingSep once split a sub-category's heading from its parent's; a "/" inside a name is
// written `\/`, so it never reads as one.
const headingSep = " / "

func CategoryHeading(project domain.Project, i int) string {
	return domain.EscapeSlashes(categoryAt(project, i).Name)
}

func LineMarkdown(task domain.Task) string {
	if task.IsNote() {
		return "> " + task.Title
	}
	if label := strings.TrimSpace(task.Title); label != "" {
		return "### " + label
	}
	return "---"
}

func writeCategory(sb *strings.Builder, heading string, cat domain.Category, opts Options) {
	fmt.Fprintf(sb, "## %s\n\n", heading)
	depths := domain.Depths(cat.Tasks)
	for i, task := range cat.Tasks {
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
			for _, dline := range strings.Split(opts.text(task.Description), "\n") {
				if dline == "" {
					sb.WriteByte('\n')
					continue
				}
				sb.WriteString(indent + descriptionIndent)
				sb.WriteString(dline)
				sb.WriteByte('\n')
			}
		}
	}
}

func ExportMarkdown(project domain.Project, w io.Writer, opts Options) error {
	if _, err := fmt.Fprintf(w, "# %s\n", project.Name); err != nil {
		return err
	}
	for _, cat := range domain.LegacyShape(project) {
		var sb strings.Builder
		writeCategory(&sb, domain.EscapeSlashes(cat.Name), cat, opts)
		if _, err := fmt.Fprintf(w, "\n%s", sb.String()); err != nil {
			return err
		}
	}
	return nil
}

func ImportMarkdown(r io.Reader, projectName string) (domain.Project, error) {
	scanner := bufio.NewScanner(r)

	var parsedName string
	var categories []categoryData
	var currentCategory *categoryData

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

	for scanner.Scan() {
		line := scanner.Text()

		if m := projectHeaderRe.FindStringSubmatch(line); m != nil {
			flushDescription()
			parsedName = strings.TrimSpace(m[1])
			continue
		}

		if m := categoryHeaderRe.FindStringSubmatch(line); m != nil {
			flushDescription()
			if currentCategory != nil {
				categories = append(categories, *currentCategory)
			}
			currentCategory = &categoryData{name: strings.TrimSpace(m[1])}
			continue
		}

		if m := separatorLabelRe.FindStringSubmatch(line); m != nil && currentCategory != nil {
			flushDescription()
			currentCategory.tasks = append(currentCategory.tasks, taskData{
				kind:  domain.KindSeparator,
				title: strings.TrimSpace(m[1]),
			})
			continue
		}

		if separatorBreakRe.MatchString(line) && currentCategory != nil {
			flushDescription()
			currentCategory.tasks = append(currentCategory.tasks, taskData{kind: domain.KindSeparator})
			continue
		}

		inDescription := func(indent string) bool {
			return currentTask != nil && len(indent) >= len(levelIndent)*currentTask.depth+len(descriptionIndent)
		}

		if m := noteLineRe.FindStringSubmatch(line); m != nil && currentCategory != nil && !inDescription(m[1]) {
			flushDescription()
			if text := strings.TrimSpace(m[2]); text != "" {
				currentCategory.tasks = append(currentCategory.tasks, taskData{
					kind: domain.KindNote, title: text, depth: currentCategory.depthOf(m[1]),
				})
				currentTask = &currentCategory.tasks[len(currentCategory.tasks)-1]
			}
			continue
		}

		if m := taskLineRe.FindStringSubmatch(line); m != nil && currentCategory != nil && !inDescription(m[1]) {
			depth := currentCategory.depthOf(m[1])
			flushDescription()
			marker := m[2]
			title := strings.TrimSpace(m[3])
			var priority string
			if pm := prioritySuffixRe.FindStringSubmatch(title); pm != nil {
				priority = pm[1]
				title = strings.TrimSpace(prioritySuffixRe.ReplaceAllString(title, ""))
			}
			currentCategory.tasks = append(currentCategory.tasks, taskData{
				title:    title,
				status:   markerToStatus(marker),
				priority: priority,
				depth:    depth,
			})
			currentTask = &currentCategory.tasks[len(currentCategory.tasks)-1]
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
	if err := scanner.Err(); err != nil {
		return domain.Project{}, err
	}
	if currentCategory != nil {
		categories = append(categories, *currentCategory)
	}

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
	for _, cd := range categories {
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
			fresh.LegacyParentID = parentID
			legacy = append(legacy, fresh)
			at = len(legacy) - 1
		}
		cat := &legacy[at]
		// The row each depth last held, so a row finds its parent one level up.
		var open []string
		for _, td := range cd.tasks {
			var row domain.Task
			if td.kind != "" {
				line, err := domain.NewLine(td.kind, td.title)
				if err != nil {
					return domain.Project{}, err
				}
				line.Description = td.description
				row = line
			} else {
				task, err := domain.NewTask(td.title)
				if err != nil {
					return domain.Project{}, err
				}
				if err := task.SetStatus(td.status); err != nil {
					return domain.Project{}, err
				}
				if td.priority != "" {
					if err := task.SetPriority(td.priority); err != nil {
						return domain.Project{}, err
					}
				}
				task.Description = td.description
				row = task
			}
			if !row.Nests() {
				open = nil
			} else {
				depth := min(td.depth, len(open))
				if depth > 0 {
					row.ParentID = open[depth-1]
				}
				open = append(open[:depth], row.ID)
			}
			cat.Tasks = append(cat.Tasks, row)
		}
	}
	// An export older than the row tree headed a sub-category "parent / name": it folds into a note.
	project.LegacyCategories = legacy
	domain.NormalizeNesting(&project)

	return project, nil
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
	name  string
	tasks []taskData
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
}
