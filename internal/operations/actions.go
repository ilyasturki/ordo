package operations

// Surface is a bit set of the front ends offering an action.
type Surface uint8

const (
	TUI Surface = 1 << iota
	// App is the Android and web apps, which run the action through Apply.
	App
	Both = TUI | App
)

// Action names one user-facing edit; TestEveryAppActionApplies keys off Actions.
type Action struct {
	ID      string
	Label   string
	Surface Surface
}

var Actions = []Action{
	{"task.add", "Add task", Both},
	{"task.insert", "Add task at the top or below a row", Both},
	{"separator.add", "Add separator", Both},
	{"note.add", "Add note", Both},
	{"task.title", "Edit title", Both},
	{"task.description", "Edit description", Both},
	{"task.split", "Move the rest of the title to the description", TUI},
	{"task.swap", "Swap the title and the description", Both},
	{"task.attach", "Attach image", Both},
	{"task.delete", "Delete", Both},
	{"status.cycle", "Cycle status", Both},
	{"status.set", "Set status", App},
	{"priority.step", "Raise or lower priority", TUI},
	{"priority.set", "Set priority", App},
	{"tag.cycle", "Cycle tag", TUI},
	{"tag.set", "Set tag", Both},
	{"tag.paste", "Paste tag", TUI},
	{"task.kind", "Turn a task into a note or back", Both},
	{"task.nest", "Nest under the row above", Both},
	{"task.unnest", "Un-nest", Both},
	{"task.shift", "Move up or down", Both},
	{"task.move", "Move to category", Both},
	{"task.place", "Drag to a position", Both},
	{"task.paste", "Paste a copy", TUI},
	{"version.bump", "Bump a version", TUI},
	{"version.next", "Add the next version", Both},
	{"category.add", "Add category", Both},
	{"category.rename", "Rename category", Both},
	{"category.renames", "Rename several categories at once", Both},
	{"category.merge", "Merge categories", TUI},
	{"category.delete", "Delete category", Both},
	{"category.shift", "Move category", TUI},
	{"category.place", "Drag a category to a position", App},
	{"category.pin", "Pin or unpin a category", Both},
	{"category.reverse", "Reverse the order of categories", Both},
	{"row.pin", "Pin or unpin a top-level row", Both},
	{"project.manage", "Create, rename or delete a project", TUI},
	{"project.group", "Set a project's group", Both},
	{"project.pin", "Pin or unpin a project", Both},
}
