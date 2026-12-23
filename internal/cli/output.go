package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/viper"

	"github.com/ilyasturki/ordo/internal/app"
	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/domain"
)

type OutputFormat int

const (
	FormatHuman OutputFormat = iota
	FormatJSON
)

func getOutputFormat() OutputFormat {
	if viper.GetBool("json") {
		return FormatJSON
	}
	return FormatHuman
}

func isQuiet() bool {
	return viper.GetBool("quiet")
}

func isLong() bool {
	return viper.GetBool("long")
}

type ProjectListItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Group     string `json:"group,omitempty"`
	Pinned    bool   `json:"pinned,omitempty"`
	CreatedAt string `json:"created_at"`
	Open      int    `json:"open"`
}

type ProjectsOutput struct {
	Projects []ProjectListItem `json:"projects"`
}

func writeProjects(w io.Writer, projects []domain.Project) error {
	if getOutputFormat() == FormatJSON {
		output := ProjectsOutput{
			Projects: make([]ProjectListItem, 0, len(projects)),
		}
		for _, p := range projects {
			output.Projects = append(output.Projects, ProjectListItem{
				ID:        p.ID,
				Name:      p.Name,
				Group:     p.Group,
				Pinned:    p.Pinned,
				CreatedAt: p.CreatedAt,
				Open:      openCount(p.Tasks),
			})
		}
		return writeJSON(w, output)
	}

	if len(projects) == 0 {
		if !isQuiet() {
			fmt.Fprintln(w, "No projects found.")
		}
		return nil
	}

	grouped := slices.ContainsFunc(projects, func(p domain.Project) bool { return p.Group != "" })
	pins := slices.ContainsFunc(projects, func(p domain.Project) bool { return p.Pinned })
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	groups := grouped || pins || isLong()
	head := "NAME"
	if groups {
		head += "\tGROUP"
	}
	head += "\tOPEN"
	if pins {
		head = "PIN\t" + head
	}
	if isLong() {
		head += "\tID\tCREATED"
	}
	fmt.Fprintln(tw, head)
	for _, p := range projects {
		line := p.Name
		if groups {
			line += "\t" + p.Group
		}
		line += "\t" + strconv.Itoa(openCount(p.Tasks))
		if pins {
			line = pinMark(p) + "\t" + line
		}
		if isLong() {
			line += "\t" + p.ID + "\t" + app.FormatDate(p.CreatedAt)
		}
		fmt.Fprintln(tw, line)
	}
	return tw.Flush()
}

func pinMark(p domain.Project) string {
	if p.Pinned {
		return "*"
	}
	return ""
}

// Path repeats Name: it held "parent/name" while categories nested.
type CategoryListItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	OpenCount int    `json:"open_count"`
	TaskCount int    `json:"task_count"`
	NoteCount int    `json:"note_count"`
}

type CategoriesOutput struct {
	Categories []CategoryListItem `json:"categories"`
}

func writeCategories(w io.Writer, project domain.Project) error {
	categories := slices.DeleteFunc(project.Categories(), func(c domain.Category) bool { return c.Loose })
	if getOutputFormat() == FormatJSON {
		output := CategoriesOutput{
			Categories: make([]CategoryListItem, 0, len(categories)),
		}
		for _, c := range categories {
			output.Categories = append(output.Categories, CategoryListItem{
				ID:        c.ID,
				Name:      c.Name,
				Path:      c.Name,
				OpenCount: openCount(c.Tasks),
				TaskCount: c.TaskCount(),
				NoteCount: noteCount(c),
			})
		}
		return writeJSON(w, output)
	}

	if len(categories) == 0 {
		if !isQuiet() {
			fmt.Fprintln(w, "No categories found.")
		}
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if isLong() {
		fmt.Fprintln(tw, "NAME\tID\tSTATUS\tOPEN\tTASKS\tNOTES")
	} else {
		fmt.Fprintln(tw, "NAME\tSTATUS\tOPEN\tTASKS\tNOTES")
	}
	for _, c := range categories {
		name := c.Name
		status := formatAggregateStatus(c.AggregateStatus())
		open, tasks, notes := openCount(c.Tasks), c.TaskCount(), noteCount(c)
		if isLong() {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%d\t%d\n", name, shortID(project, c.ID), status, open, tasks, notes)
		} else {
			fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\n", name, status, open, tasks, notes)
		}
	}
	return tw.Flush()
}

// openCount is the tasks still to do, counted as the project picker does.
func openCount(rows []domain.Task) int {
	n := 0
	for _, t := range rows {
		if t.Kind == "" && t.Status != domain.StatusCompleted && t.Status != domain.StatusCancelled {
			n++
		}
	}
	return n
}

// TopRow is one top-level row of a project: a category, a task or a separator.
type TopRow struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Status string `json:"status,omitempty"`
	Pinned bool   `json:"pinned,omitempty"`
	Open   *int   `json:"open,omitempty"`
	Tasks  *int   `json:"tasks,omitempty"`
}

func writeTopRows(w io.Writer, project domain.Project) error {
	rows := []TopRow{}
	for _, c := range project.Categories() {
		t := project.Tasks[c.Index]
		row := TopRow{ID: t.ID, Kind: rowNoun(t), Title: t.Title, Status: t.Status, Pinned: t.Pinned}
		if !c.Loose {
			open, total := openCount(c.Tasks), c.TaskCount()
			row.Status, row.Open, row.Tasks = c.AggregateStatus(), &open, &total
		}
		rows = append(rows, row)
	}
	if getOutputFormat() == FormatJSON {
		return writeJSON(w, struct {
			Rows []TopRow `json:"rows"`
		}{rows})
	}
	if len(rows) == 0 {
		if !isQuiet() {
			fmt.Fprintln(w, "No rows found.")
		}
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tKIND\tNAME\tSTATUS\tOPEN")
	for _, r := range rows {
		open := "-"
		if r.Open != nil {
			open = strconv.Itoa(*r.Open)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", shortID(project, r.ID), r.Kind, clip(r.Title), formatAggregateStatus(r.Status), open)
	}
	return tw.Flush()
}

func taskCount(rows []domain.Task) int {
	c := domain.Category{Tasks: rows}
	return c.TaskCount()
}

func noteCount(c domain.Category) int {
	n := 0
	for _, t := range c.Tasks {
		if t.IsNote() {
			n++
		}
	}
	return n
}

func formatAggregateStatus(status string) string {
	if status == "" {
		return "-"
	}
	return status
}

type TaskListItem struct {
	ID       string `json:"id"`
	ParentID string `json:"parent_id,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Title    string `json:"title"`
	Status   string `json:"status,omitempty"`
	Priority string `json:"priority,omitempty"`
	Category string `json:"category"`
	TagColor string `json:"tag_color,omitempty"`
	Depth    int    `json:"-"`
	// Context marks a row printed only because a filtered row sits under it.
	Context bool `json:"-"`
}

func priorityName(priority string) string {
	if priority == domain.PriorityMedium {
		return domain.LegacyPriorityMedium
	}
	return priority
}

func rowPriority(t domain.Task) string {
	if !t.IsTask() {
		return ""
	}
	return priorityName(t.Priority)
}

func listTitle(t TaskListItem) string {
	title := t.Title
	if t.Kind == domain.KindSeparator {
		title = strings.TrimSpace("── " + title)
	}
	if t.Depth > 0 {
		return strings.Repeat("  ", t.Depth-1) + "↳ " + title
	}
	return title
}

func listStatus(t TaskListItem) string {
	if t.Kind != "" {
		return t.Kind
	}
	return t.Status
}

type TasksOutput struct {
	Tasks []TaskListItem `json:"tasks"`
}

func writeTaskList(w io.Writer, project domain.Project, tasks []TaskListItem, full bool) error {
	if getOutputFormat() == FormatJSON {
		output := TasksOutput{Tasks: make([]TaskListItem, 0, len(tasks))}
		for _, t := range tasks {
			if !t.Context {
				output.Tasks = append(output.Tasks, t)
			}
		}
		return writeJSON(w, output)
	}

	if len(tasks) == 0 {
		if !isQuiet() {
			fmt.Fprintf(w, "No tasks found%s.\n", inProject(project))
		}
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if !full {
		tasks = slices.Clone(tasks)
		for i := range tasks {
			tasks[i].Title, tasks[i].Category = clip(tasks[i].Title), clip(tasks[i].Category)
		}
	}
	writeRows(tw, project, tasks, "")
	return tw.Flush()
}

func writeRows(tw io.Writer, project domain.Project, tasks []TaskListItem, indent string) {
	id := func(s string) string {
		if isLong() {
			return s + "\t"
		}
		return ""
	}
	fmt.Fprintf(tw, "%s%sCATEGORY\tSTATUS\tPRIORITY\tTITLE\n", indent, id("ID"))
	for _, t := range tasks {
		category := t.Category
		if category == "" {
			category = "(top level)"
		}
		fmt.Fprintf(tw, "%s%s%s\t%s\t%s\t%s\n", indent, id(shortID(project, t.ID)), category, listStatus(t), t.Priority, listTitle(t))
	}
}

type TaskDetailOutput struct {
	Task TaskDetail `json:"task"`
}

type TaskDetail struct {
	ID             string      `json:"id"`
	ParentID       string      `json:"parent_id,omitempty"`
	Kind           string      `json:"kind,omitempty"`
	Title          string      `json:"title"`
	Status         string      `json:"status,omitempty"`
	Priority       string      `json:"priority,omitempty"`
	Category       string      `json:"category"`
	TagColor       string      `json:"tag_color,omitempty"`
	CreatedAt      string      `json:"created_at"`
	UpdatedAt      string      `json:"updated_at"`
	CompletionDate string      `json:"completion_date,omitempty"`
	Description    string      `json:"description,omitempty"`
	Images         []TaskImage `json:"images,omitempty"`
	Under          []RowUnder  `json:"under,omitempty"`
	Project        string      `json:"project"`
}

type RowUnder struct {
	ID       string `json:"id"`
	ParentID string `json:"parent_id"`
	Kind     string `json:"kind,omitempty"`
	Title    string `json:"title"`
	Status   string `json:"status,omitempty"`
}

type TaskImage struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Missing bool   `json:"missing,omitempty"`
}

func taskImages(store *attachments.Store, task domain.Task) []TaskImage {
	var images []TaskImage
	for _, ref := range attachments.Refs(task.Title + "\n" + task.Description) {
		path, ok := store.Path(ref.Target)
		if !ok || slices.ContainsFunc(images, func(i TaskImage) bool { return i.Path == path }) {
			continue
		}
		images = append(images, TaskImage{Name: ref.Name, Path: path, Missing: store.Missing(ref.Target)})
	}
	return images
}

func taskDetail(project domain.Project, catIdx, taskIdx int, store *attachments.Store) TaskDetail {
	cat := project.Categories()[catIdx]
	task := project.Tasks[cat.Index]
	parent, category := "", cat.Name
	if taskIdx >= 0 {
		task = cat.Tasks[taskIdx]
		parent = rowParent(cat, task)
		if cat.Loose {
			category = ""
		}
	} else {
		category = ""
	}
	return TaskDetail{
		ID:             task.ID,
		ParentID:       parent,
		Kind:           task.Kind,
		Title:          task.Title,
		Status:         task.Status,
		Priority:       rowPriority(task),
		Category:       category,
		TagColor:       task.TagColor,
		CreatedAt:      task.CreatedAt,
		UpdatedAt:      task.UpdatedAt,
		CompletionDate: task.CompletionDate,
		Description:    task.Description,
		Images:         taskImages(store, task),
		Project:        project.Name,
	}
}

func writeTaskDetail(w io.Writer, project domain.Project, catIdx, taskIdx int, store *attachments.Store) error {
	cat := project.Categories()[catIdx]
	task := project.Tasks[cat.Index]
	rows := domain.Category{Tasks: project.Tasks}
	progress := func() (int, int) { return rows.ChildProgress(cat.Index) }
	if taskIdx >= 0 {
		task = cat.Tasks[taskIdx]
		progress = func() (int, int) { return cat.ChildProgress(taskIdx) }
	}
	detail := taskDetail(project, catIdx, taskIdx, store)
	// A category's rows are `category show`'s to list.
	if at := cat.Index + 1 + taskIdx; taskIdx >= 0 || !task.IsNote() {
		for _, t := range project.Tasks[at+1 : domain.BlockEnd(project.Tasks, at)] {
			detail.Under = append(detail.Under, RowUnder{ID: t.ID, ParentID: t.ParentID, Kind: t.Kind, Title: t.Title, Status: t.Status})
		}
	}

	if getOutputFormat() == FormatJSON {
		output := TaskDetailOutput{Task: detail}
		return writeJSON(w, output)
	}

	fmt.Fprintf(w, "Title:    %s\n", detail.Title)
	fmt.Fprintf(w, "ID:       %s\n", detail.ID)
	if taskIdx >= 0 {
		if detail.Category != "" {
			fmt.Fprintf(w, "Category: %s\n", detail.Category)
		}
		if parent := domain.ParentIndex(cat.Tasks, taskIdx); parent >= 0 {
			fmt.Fprintf(w, "Parent:   %s\n", cat.Tasks[parent].Title)
		}
	}
	if done, total := progress(); total > 0 {
		fmt.Fprintf(w, "Subtasks: %d of %d done\n", done, total)
	}
	if task.IsTask() {
		fmt.Fprintf(w, "Status:   %s\n", detail.Status)
		fmt.Fprintf(w, "Priority: %s\n", detail.Priority)
	} else {
		fmt.Fprintf(w, "Kind:     %s\n", detail.Kind)
	}
	if detail.TagColor != "" {
		fmt.Fprintf(w, "Tag:      %s\n", detail.TagColor)
	}
	fmt.Fprintf(w, "Created:  %s\n", detail.CreatedAt)
	fmt.Fprintf(w, "Updated:  %s\n", detail.UpdatedAt)
	if detail.CompletionDate != "" {
		fmt.Fprintf(w, "Completed: %s\n", detail.CompletionDate)
	}
	if detail.Description != "" {
		fmt.Fprintf(w, "\n%s\n", store.Absolute(detail.Description))
	}
	if len(detail.Under) > 0 {
		fmt.Fprintln(w, "\nUnder it:")
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, row := range detail.Under {
			fmt.Fprintf(tw, "  %s\t%s\t%s\n", shortID(project, row.ID), cmp.Or(row.Status, row.Kind), row.Title)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(detail.Images) > 0 {
		fmt.Fprintln(w, "\nImages:")
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, img := range detail.Images {
			path := img.Path
			if img.Missing {
				path += " (missing)"
			}
			fmt.Fprintf(tw, "  %s\t%s\n", img.Name, path)
		}
		return tw.Flush()
	}
	return nil
}

type ProjectDetailOutput struct {
	Project ProjectDetail `json:"project"`
}

type ProjectDetail struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Group         string   `json:"group,omitempty"`
	Pinned        bool     `json:"pinned,omitempty"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
	CategoryCount int      `json:"category_count"`
	TaskCount     int      `json:"task_count"`
	OpenCount     int      `json:"open_count"`
	NoteCount     int      `json:"note_count"`
	Categories    []string `json:"categories"`
}

func writeProjectDetail(w io.Writer, project domain.Project) error {
	notes := 0
	categories := make([]string, 0, len(project.Categories()))
	for _, c := range project.Categories() {
		notes += noteCount(c)
		if !c.Loose {
			categories = append(categories, c.Name)
		}
	}

	detail := ProjectDetail{
		ID:            project.ID,
		Name:          project.Name,
		Group:         project.Group,
		Pinned:        project.Pinned,
		CreatedAt:     project.CreatedAt,
		UpdatedAt:     project.UpdatedAt,
		CategoryCount: len(categories),
		TaskCount:     taskCount(project.Tasks),
		OpenCount:     openCount(project.Tasks),
		NoteCount:     notes,
		Categories:    categories,
	}

	if getOutputFormat() == FormatJSON {
		output := ProjectDetailOutput{Project: detail}
		return writeJSON(w, output)
	}

	fmt.Fprintf(w, "Name:       %s\n", detail.Name)
	if detail.Group != "" {
		fmt.Fprintf(w, "Group:      %s\n", detail.Group)
	}
	if detail.Pinned {
		fmt.Fprintln(w, "Pinned:     yes")
	}
	fmt.Fprintf(w, "Categories: %d\n", detail.CategoryCount)
	fmt.Fprintf(w, "Tasks:      %d, %d open\n", detail.TaskCount, detail.OpenCount)
	fmt.Fprintf(w, "Notes:      %d\n", detail.NoteCount)
	fmt.Fprintf(w, "Created:    %s\n", app.FormatDate(detail.CreatedAt))
	fmt.Fprintf(w, "Updated:    %s\n", app.FormatDate(detail.UpdatedAt))
	if len(categories) > 0 {
		fmt.Fprintf(w, "\nCategories: %s\n", strings.Join(categories, ", "))
	}
	return nil
}

type CategoryDetailOutput struct {
	Category CategoryDetail `json:"category"`
}

type CategoryDetail struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	TaskCount int    `json:"task_count"`
	NoteCount int    `json:"note_count"`
	// Position counts from 1, top first; Above and Below name the category it sits above and below.
	Position int    `json:"position"`
	Count    int    `json:"count"`
	Above    string `json:"above,omitempty"`
	Below    string `json:"below,omitempty"`
	// Rows is filled by `category show` alone.
	Rows    []TaskListItem `json:"rows,omitempty"`
	Warning string         `json:"warning,omitempty"`
	Project string         `json:"project"`
}

func writeCategoryDetail(w io.Writer, project domain.Project, i int, rows []TaskListItem, warning string) error {
	cat := project.Categories()[i]
	detail := CategoryDetail{
		ID:        cat.ID,
		Name:      cat.Name,
		Path:      cat.Name,
		CreatedAt: cat.CreatedAt,
		UpdatedAt: cat.UpdatedAt,
		TaskCount: cat.TaskCount(),
		NoteCount: noteCount(cat),
		Rows:      rows,
		Warning:   warning,
		Project:   project.Name,
	}
	detail.Position, detail.Count = listedPlace(project.Categories(), i)
	detail.Above, detail.Below = neighbours(project.Categories(), i)

	if getOutputFormat() == FormatJSON {
		output := CategoryDetailOutput{Category: detail}
		return writeJSON(w, output)
	}

	fmt.Fprintf(w, "Name:    %s\n", detail.Name)
	fmt.Fprintf(w, "ID:      %s\n", detail.ID)
	fmt.Fprintf(w, "Project: %s\n", detail.Project)
	fmt.Fprintf(w, "Tasks:   %d\n", detail.TaskCount)
	fmt.Fprintf(w, "Notes:   %d\n", detail.NoteCount)
	fmt.Fprintf(w, "Created: %s\n", detail.CreatedAt)
	if detail.UpdatedAt != "" {
		fmt.Fprintf(w, "Updated: %s\n", detail.UpdatedAt)
	}
	if len(rows) == 0 {
		return nil
	}
	fmt.Fprintln(w, "\nRows:")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	writeRows(tw, project, rows, "  ")
	return tw.Flush()
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func writeSuccess(w io.Writer, message string) {
	switch {
	case isQuiet():
	case getOutputFormat() == FormatJSON:
		_ = writeJSON(w, struct {
			Message string `json:"message"`
		}{message})
	default:
		fmt.Fprintln(w, message)
	}
}

func writeRowResult(w io.Writer, project domain.Project, id, msg string) error {
	if getOutputFormat() != FormatJSON {
		writeSuccess(w, msg)
		return nil
	}
	ci, ti, err := locateRow(&project, id)
	if err != nil {
		return err
	}
	images, err := attachmentStore()
	if err != nil {
		return err
	}
	return writeTaskDetail(w, project, ci, ti, images)
}

// writeRowsResult is writeRowResult for several rows, which JSON lists under "tasks".
func writeRowsResult(w io.Writer, project domain.Project, ids []string, msg string) error {
	if len(ids) == 1 {
		return writeRowResult(w, project, ids[0], msg)
	}
	if getOutputFormat() != FormatJSON {
		writeSuccess(w, msg)
		return nil
	}
	images, err := attachmentStore()
	if err != nil {
		return err
	}
	out := struct {
		Tasks []TaskDetail `json:"tasks"`
	}{make([]TaskDetail, 0, len(ids))}
	for _, id := range ids {
		ci, ti, err := locateRow(&project, id)
		if err != nil {
			return err
		}
		out.Tasks = append(out.Tasks, taskDetail(project, ci, ti, images))
	}
	return writeJSON(w, out)
}

// writeCategoryResult takes a warning for JSON to carry; a terminal has it on stderr already.
func writeCategoryResult(w io.Writer, project domain.Project, id, msg string, warning ...string) error {
	if getOutputFormat() != FormatJSON {
		writeSuccess(w, msg)
		return nil
	}
	ci, err := project.FindCategoryByID(id)
	if err != nil {
		return err
	}
	return writeCategoryDetail(w, project, ci, nil, strings.Join(warning, "\n"))
}

func writeProjectResult(w io.Writer, project domain.Project, msg string) error {
	if getOutputFormat() != FormatJSON {
		writeSuccess(w, msg)
		return nil
	}
	return writeProjectDetail(w, project)
}
