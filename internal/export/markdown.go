package export

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

var (
	projectHeaderRe  = regexp.MustCompile(`^#\s+(.+)$`)
	categoryHeaderRe = regexp.MustCompile(`^##\s+(.+)$`)
	taskLineRe       = regexp.MustCompile(`^-\s+\[([ x\-~])\]\s+(.+)$`)
	// 1-3 spaces, less than a description's 4, so subtask and description lines never mix.
	subtaskLineRe    = regexp.MustCompile(`^ {1,3}-\s+\[([ x\-~])\]\s+(.+)$`)
	prioritySuffixRe = regexp.MustCompile(`\s+\((critical|high|medium|low|trivial)\)\s*$`)
	// A labeled separator is a level-3 heading (### label); a bare one is a
	// thematic break (--- or longer). Neither collides with the project (#) or
	// category (##) headers, which both require whitespace after their hashes.
	separatorLabelRe = regexp.MustCompile(`^###\s+(.+)$`)
	separatorBreakRe = regexp.MustCompile(`^-{3,}\s*$`)
	// A note is a blockquote, unindented so a description's quote stays in the description.
	noteLineRe = regexp.MustCompile(`^>\s?(.*)$`)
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
	subtaskIndent     = "  "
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
	for c := i; c < domain.BlockEnd(project.Categories, i); c++ {
		if c > i {
			sb.WriteByte('\n')
		}
		writeCategory(&sb, CategoryHeading(project, c), project.Categories[c], opts)
	}
	return sb.String()
}

// headingSep splits a heading's path; a "/" inside a name is written `\/`, so it never reads as one.
const headingSep = " " + domain.CategoryPathSep + " "

func CategoryHeading(project domain.Project, i int) string {
	heading := escapeSlashes(project.Categories[i].Name)
	if parent := domain.ParentIndex(project.Categories, i); parent >= 0 {
		heading = escapeSlashes(project.Categories[parent].Name) + headingSep + heading
	}
	return heading
}

func escapeSlashes(name string) string {
	return strings.ReplaceAll(name, "/", `\/`)
}

func unescapeSlashes(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, `\/`, "/"))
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
	for _, task := range cat.Tasks {
		indent := ""
		if task.ParentID != "" {
			indent = subtaskIndent
		}
		if task.IsTask() {
			line := fmt.Sprintf("%s- [%s] %s", indent, statusToMarker(task.Status), opts.text(task.Title))
			if priority := domain.CanonicalPriority(task.Priority); priority != domain.PriorityMedium {
				line += fmt.Sprintf(" (%s)", priority)
			}
			sb.WriteString(line)
		} else {
			sb.WriteString(LineMarkdown(task))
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
	for i := 0; i < len(project.Categories); i = domain.BlockEnd(project.Categories, i) {
		if _, err := fmt.Fprintf(w, "\n%s", CategoryMarkdown(project, i, opts)); err != nil {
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

		if m := noteLineRe.FindStringSubmatch(line); m != nil && currentCategory != nil {
			flushDescription()
			if text := strings.TrimSpace(m[1]); text != "" {
				currentCategory.tasks = append(currentCategory.tasks, taskData{kind: domain.KindNote, title: text})
				currentTask = &currentCategory.tasks[len(currentCategory.tasks)-1]
			}
			continue
		}

		m := taskLineRe.FindStringSubmatch(line)
		sub := false
		if m == nil && currentCategory != nil {
			m = subtaskLineRe.FindStringSubmatch(line)
			sub = currentCategory.hasParent()
		}
		if m != nil && currentCategory != nil {
			flushDescription()
			marker := m[1]
			title := strings.TrimSpace(m[2])
			var priority string
			if pm := prioritySuffixRe.FindStringSubmatch(title); pm != nil {
				priority = pm[1]
				title = strings.TrimSpace(prioritySuffixRe.ReplaceAllString(title, ""))
			}
			currentCategory.tasks = append(currentCategory.tasks, taskData{
				title:    title,
				status:   markerToStatus(marker),
				priority: priority,
				subtask:  sub,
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
				descBuf = append(descBuf, dedentDescription(line, currentTask.subtask))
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

	for _, cd := range categories {
		// A repeated heading continues the category it names.
		parentID, name := headingParent(project, cd.name)
		var cat *domain.Category
		if i := domain.CategoryNameConflict(project.Categories, parentID, name, -1); i >= 0 {
			cat = &project.Categories[i]
		} else {
			fresh, err := project.AddCategoryUnder(parentID, name)
			if err != nil {
				return domain.Project{}, err
			}
			cat = fresh
		}
		parentTask := ""
		for _, td := range cd.tasks {
			if td.kind != "" {
				line, err := domain.NewLine(td.kind, td.title)
				if err != nil {
					return domain.Project{}, err
				}
				line.Description = td.description
				cat.Tasks = append(cat.Tasks, line)
				parentTask = ""
				continue
			}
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
			if td.subtask && parentTask != "" {
				task.ParentID = parentTask
			} else {
				parentTask = task.ID
			}
			cat.Tasks = append(cat.Tasks, task)
		}
	}

	return project, nil
}

func headingParent(project domain.Project, heading string) (parentID, name string) {
	for i := 0; i < len(heading); i++ {
		if strings.HasPrefix(heading[i:], `\/`) {
			i++
			continue
		}
		if !strings.HasPrefix(heading[i:], headingSep) {
			continue
		}
		parent, child := unescapeSlashes(heading[:i]), unescapeSlashes(heading[i+len(headingSep):])
		if p := domain.CategoryNameConflict(project.Categories, "", parent, -1); p >= 0 && child != "" {
			return project.Categories[p].ID, child
		}
	}
	return "", unescapeSlashes(heading)
}

func dedentDescription(line string, subtask bool) string {
	indent := descriptionIndent
	if subtask {
		indent = subtaskIndent + descriptionIndent
	}
	if rest, ok := strings.CutPrefix(line, indent); ok {
		return rest
	}
	return strings.TrimLeft(line, " \t")
}

type categoryData struct {
	name  string
	tasks []taskData
}

func (c *categoryData) hasParent() bool {
	return len(c.tasks) > 0 && c.tasks[len(c.tasks)-1].kind == ""
}

type taskData struct {
	title       string
	status      string
	priority    string
	description string
	kind        string
	subtask     bool
}
