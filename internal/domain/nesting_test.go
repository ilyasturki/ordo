package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nestedTasks specs: "id", "id<parent", or "-" for a separator.
func nestedTasks(specs ...string) []Task {
	tasks := make([]Task, len(specs))
	for i, s := range specs {
		if s == "-" {
			tasks[i] = Task{ID: "sep", Kind: KindSeparator}
			continue
		}
		id, parent, _ := cutParent(s)
		tasks[i] = Task{ID: id, ParentID: parent, Title: id, Status: StatusTodo}
	}
	return tasks
}

func cutParent(s string) (id, parent string, nested bool) {
	for i := range s {
		if s[i] == '<' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

func taskShape(tasks []Task) []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.ID
		if t.ParentID != "" {
			out[i] += "<" + t.ParentID
		}
	}
	return out
}

func nestedCategories(specs ...string) []Category {
	cats := make([]Category, len(specs))
	for i, s := range specs {
		id, parent, _ := cutParent(s)
		cats[i] = Category{ID: id, Name: id, LegacyParentID: parent}
	}
	return cats
}

func categoryShape(cats []Category) []string {
	out := make([]string, len(cats))
	for i, c := range cats {
		out[i] = c.ID
		if c.LegacyParentID != "" {
			out[i] += "<" + c.LegacyParentID
		}
	}
	return out
}

func TestBlockEndAndParentIndex(t *testing.T) {
	tasks := nestedTasks("a", "a1<a", "a2<a", "b", "-", "c", "c1<c")
	assert.Equal(t, 3, BlockEnd(tasks, 0), "a parent's block holds its subtasks")
	assert.Equal(t, 2, BlockEnd(tasks, 1), "a subtask is a block of its own")
	assert.Equal(t, 4, BlockEnd(tasks, 3))
	assert.Equal(t, 7, BlockEnd(tasks, 5))

	assert.Equal(t, -1, ParentIndex(tasks, 0))
	assert.Equal(t, 0, ParentIndex(tasks, 2))
	assert.Equal(t, 5, ParentIndex(tasks, 6))
	assert.True(t, HasChildren(tasks, 0))
	assert.False(t, HasChildren(tasks, 3))
}

func TestBlocksAtAnyDepth(t *testing.T) {
	tasks := nestedTasks("a", "b<a", "c<b", "d<c", "e<b", "f<a", "g", "-")
	assert.Equal(t, 6, BlockEnd(tasks, 0), "a block holds every descendant")
	assert.Equal(t, 5, BlockEnd(tasks, 1))
	assert.Equal(t, 4, BlockEnd(tasks, 2))
	assert.Equal(t, 2, ParentIndex(tasks, 3))
	assert.Equal(t, 1, ParentIndex(tasks, 4))
	assert.Equal(t, 0, RootIndex(tasks, 3))
	assert.Equal(t, 6, RootIndex(tasks, 6))
	assert.Equal(t, []int{0, 1, 2, 3, 2, 1, 0, 0}, Depths(tasks))
	assert.Equal(t, 3, Depth(tasks, 3))
	assert.Equal(t, 5, DescendantCount(tasks, 0))
	assert.Equal(t, 5, LastBlockStart(tasks, 1, 6), "the last sibling block of a run")
	assert.Equal(t, 1, LastBlockStart(tasks, 1, 5))

	lo, hi, ok := SiblingBlock(tasks, 5, -1)
	require.True(t, ok)
	assert.Equal(t, [2]int{1, 5}, [2]int{lo, hi}, "the sibling above is a whole subtree")
	_, _, ok = SiblingBlock(tasks, 3, 1)
	assert.False(t, ok, "an only child has no sibling")
	lo, hi, ok = SiblingBlock(tasks, 0, 1)
	require.True(t, ok)
	assert.Equal(t, [2]int{6, 7}, [2]int{lo, hi})

	assert.Equal(t, 1, SiblingSlot(tasks, 0, 3), "an index inside a child's block falls back to its start")
	assert.Equal(t, 6, SiblingSlot(tasks, 0, 9), "past the parent's block is its end")
	assert.Equal(t, 0, SiblingSlot(tasks, -1, 4))
	assert.Equal(t, 8, SiblingSlot(tasks, -1, 99))
}

func TestIndentTask(t *testing.T) {
	t.Run("nests under the task above as its last subtask", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "b")}
		require.NoError(t, c.IndentTasks(2, 3))
		assert.Equal(t, []string{"a", "a1<a", "b<a"}, taskShape(c.Tasks))
	})
	t.Run("refuses the first task", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b")}
		assert.ErrorIs(t, c.IndentTasks(0, 1), ErrNothingToNest)
	})
	t.Run("a subtask nests under the sibling above it", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a")}
		require.NoError(t, c.IndentTasks(2, 3))
		assert.Equal(t, []string{"a", "a1<a", "a2<a1"}, taskShape(c.Tasks))
	})
	t.Run("the first subtask has nothing above to nest under", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a")}
		assert.ErrorIs(t, c.IndentTasks(1, 2), ErrNothingToNest)
	})
	t.Run("a parent nests with its subtree", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b", "b1<b")}
		require.NoError(t, c.IndentTasks(1, 3))
		assert.Equal(t, []string{"a", "b<a", "b1<b"}, taskShape(c.Tasks))
	})
	t.Run("nests under the sibling above, past its subtree", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a1", "b")}
		require.NoError(t, c.IndentTasks(3, 4))
		assert.Equal(t, []string{"a", "a1<a", "a2<a1", "b<a"}, taskShape(c.Tasks))
	})
	t.Run("a note nests and holds rows", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b", "c")}
		c.Tasks[1].Kind = KindNote
		require.NoError(t, c.IndentTasks(1, 2))
		c.Tasks[0].Kind = KindNote
		require.NoError(t, c.IndentTasks(2, 3))
		assert.Equal(t, []string{"a", "b<a", "c<a"}, taskShape(c.Tasks))
	})
	t.Run("refuses under a separator", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "-", "b")}
		assert.ErrorIs(t, c.IndentTasks(2, 3), ErrNothingToNest)
	})
	t.Run("a separator never nests", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "-")}
		assert.ErrorIs(t, c.IndentTasks(1, 2), ErrSeparatorNest)
	})
}

func TestOutdentTask(t *testing.T) {
	t.Run("lands right after the parent's block", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a", "a3<a", "b")}
		at, err := c.OutdentTasks(1, 2)
		require.NoError(t, err)
		assert.Equal(t, 3, at)
		assert.Equal(t, []string{"a", "a2<a", "a3<a", "a1", "b"}, taskShape(c.Tasks))
	})
	t.Run("comes out one level, with its subtree", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b<a", "c<b", "d<c", "e<b", "f")}
		at, err := c.OutdentTasks(2, 4)
		require.NoError(t, err)
		assert.Equal(t, 3, at)
		assert.Equal(t, []string{"a", "b<a", "e<b", "c<a", "d<c", "f"}, taskShape(c.Tasks))
	})
	t.Run("refuses a top-level task", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b")}
		_, err := c.OutdentTasks(1, 2)
		assert.ErrorIs(t, err, ErrNotNested)
	})
}

func TestNestingRuns(t *testing.T) {
	t.Run("several tasks nest under the one above", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b", "c", "d")}
		require.NoError(t, c.IndentTasks(1, 3))
		assert.Equal(t, []string{"a", "b<a", "c<a", "d"}, taskShape(c.Tasks))
	})
	t.Run("several subtasks come out together, in order", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a", "a3<a", "b")}
		at, err := c.OutdentTasks(1, 3)
		require.NoError(t, err)
		assert.Equal(t, 2, at)
		assert.Equal(t, []string{"a", "a3<a", "a1", "a2", "b"}, taskShape(c.Tasks))
	})
	t.Run("a run with a parent in it nests whole", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "b", "c", "c1<c")}
		require.NoError(t, c.IndentTasks(1, 4))
		assert.Equal(t, []string{"a", "b<a", "c<a", "c1<c"}, taskShape(c.Tasks))
	})
	t.Run("a run across two parents refuses to come out", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "b", "b1<b")}
		_, err := c.OutdentTasks(1, 4)
		assert.ErrorIs(t, err, ErrMixedLevels)
	})
}

func TestCoverBlocks(t *testing.T) {
	tasks := nestedTasks("a", "a1<a", "a2<a", "b", "c", "c1<c")
	lo, hi, err := CoverBlocks(tasks, []int{0, 3})
	require.NoError(t, err)
	assert.Equal(t, [2]int{0, 4}, [2]int{lo, hi}, "a parent brings its subtasks")

	_, _, err = CoverBlocks(tasks, []int{1, 2})
	assert.NoError(t, err, "subtasks of one parent")

	_, _, err = CoverBlocks(tasks, []int{2, 3})
	assert.ErrorIs(t, err, ErrMixedLevels)

	_, _, err = CoverBlocks(tasks, []int{0, 4})
	assert.ErrorIs(t, err, ErrNotContiguous)

	deep := nestedTasks("a", "b<a", "c<b", "d<a", "e")
	lo, hi, err = CoverBlocks(deep, []int{1, 3})
	require.NoError(t, err)
	assert.Equal(t, [2]int{1, 4}, [2]int{lo, hi}, "a nested parent brings its subtree")
	_, _, err = CoverBlocks(deep, []int{2, 3})
	assert.ErrorIs(t, err, ErrMixedLevels)
}

func TestMoveTaskBlock(t *testing.T) {
	t.Run("a parent hops the next sibling block with its subtasks", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "b", "b1<b", "b2<b", "c")}
		at, ok := c.MoveTaskBlock(0, 1)
		require.True(t, ok)
		assert.Equal(t, 3, at)
		assert.Equal(t, []string{"b", "b1<b", "b2<b", "a", "a1<a", "c"}, taskShape(c.Tasks))

		at, ok = c.MoveTaskBlock(at, -1)
		require.True(t, ok)
		assert.Equal(t, 0, at)
		assert.Equal(t, []string{"a", "a1<a", "b", "b1<b", "b2<b", "c"}, taskShape(c.Tasks))
	})
	t.Run("a subtask moves among its siblings only", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a", "b")}
		at, ok := c.MoveTaskBlock(1, 1)
		require.True(t, ok)
		assert.Equal(t, 2, at)
		assert.Equal(t, []string{"a", "a2<a", "a1<a", "b"}, taskShape(c.Tasks))

		_, ok = c.MoveTaskBlock(2, 1)
		assert.False(t, ok, "the last subtask stays in its parent")
		_, ok = c.MoveTaskBlock(1, -1)
		assert.False(t, ok, "the first subtask stays in its parent")
	})
	t.Run("a separator is a sibling block", func(t *testing.T) {
		c := Category{Tasks: nestedTasks("a", "a1<a", "-")}
		at, ok := c.MoveTaskBlock(2, -1)
		require.True(t, ok)
		assert.Equal(t, 0, at)
		assert.Equal(t, []string{"sep", "a", "a1<a"}, taskShape(c.Tasks))
	})
}

func TestNormalizeRows(t *testing.T) {
	t.Run("regroups a stray child after its parent", func(t *testing.T) {
		got := NormalizeRows(nestedTasks("a1<a", "b", "a", "b1<b"))
		assert.Equal(t, []string{"b", "b1<b", "a", "a1<a"}, taskShape(got))
	})
	t.Run("an orphan becomes top-level in place", func(t *testing.T) {
		got := NormalizeRows(nestedTasks("a", "x<gone", "b"))
		assert.Equal(t, []string{"a", "x", "b"}, taskShape(got))
	})
	t.Run("a grandchild stays under its parent", func(t *testing.T) {
		got := NormalizeRows(nestedTasks("c<b", "a", "b<a"))
		assert.Equal(t, []string{"a", "b<a", "c<b"}, taskShape(got))
	})
	t.Run("a cycle opens at its first row", func(t *testing.T) {
		got := NormalizeRows(nestedTasks("x", "a<c", "b<a", "c<b"))
		assert.Equal(t, []string{"x", "a", "b<a", "c<b"}, taskShape(got))
	})
	t.Run("a row can't hold itself", func(t *testing.T) {
		got := NormalizeRows(nestedTasks("a<a", "b<a"))
		assert.Equal(t, []string{"a", "b<a"}, taskShape(got))
	})
	t.Run("separators never nest", func(t *testing.T) {
		tasks := nestedTasks("-", "a<sep", "b")
		tasks[2].ParentID = "a"
		tasks = append(tasks, Task{ID: "s2", Kind: KindSeparator, ParentID: "b"})
		got := NormalizeRows(tasks)
		assert.Equal(t, []string{"sep", "a", "b<a", "s2"}, taskShape(got))
	})
	t.Run("a valid outline is unchanged", func(t *testing.T) {
		tasks := nestedTasks("a", "a1<a", "a2<a1", "-", "b", "b1<b")
		assert.Equal(t, taskShape(tasks), taskShape(NormalizeRows(tasks)))
	})
}

func TestRequiredSchema(t *testing.T) {
	p := Project{Categories: nestedCategories("v", "w")}
	p.Categories[0].Tasks = nestedTasks("a", "b", "c")
	assert.Equal(t, 1, RequiredSchema(p))

	p.Categories[0].Tasks[1].ParentID = "a"
	assert.Equal(t, 2, RequiredSchema(p), "one level of subtasks is schema 2")

	p.Categories[1].Tasks = []Task{{ID: "n", Kind: KindNote, Title: "N"}}
	assert.Equal(t, 4, RequiredSchema(p), "a note needs schema 4")

	p.Categories[0].Tasks[2].ParentID = "b"
	assert.Equal(t, 5, RequiredSchema(p), "a second level needs schema 5")

	p.Categories[0].Tasks[2].ParentID = ""
	p.Categories[0].Tasks[1].Kind = KindNote
	assert.Equal(t, 5, RequiredSchema(p), "a note under a task needs schema 5")

	p.Categories[0].Tasks[1].Kind = ""
	p.Categories[0].Tasks[0].Kind = KindNote
	assert.Equal(t, 5, RequiredSchema(p), "a note holding a task needs schema 5")
}

func TestCheckSchemaReadsUpToVersionFive(t *testing.T) {
	assert.NoError(t, CheckSchema(Project{Schema: 0}))
	assert.NoError(t, CheckSchema(Project{Schema: 4}))
	assert.NoError(t, CheckSchema(Project{Schema: 5}))

	err := CheckSchema(Project{Schema: 6})
	assert.ErrorIs(t, err, ErrSchemaTooNew)
	assert.EqualError(t, err, "schema version 6, this build reads up to 5: written by a newer ordo; upgrade ordo to open it")
}

func TestCategoryNamesAreUniqueInTheProject(t *testing.T) {
	p := Project{Categories: nestedCategories("v1", "ui", "v2")}
	assert.Equal(t, -1, CategoryNameConflict(p.Categories, "api", -1))
	assert.Equal(t, 1, CategoryNameConflict(p.Categories, " UI ", -1))
	assert.Equal(t, -1, CategoryNameConflict(p.Categories, "ui", 1), "a category doesn't clash with itself")

	assert.NoError(t, p.RenameCategory(1, "UI"), "renaming to its own name in another case")
	assert.ErrorIs(t, p.RenameCategory(0, "V2"), ErrDuplicateCategoryName)
}

func TestAddCategoryWithID(t *testing.T) {
	p := Project{Categories: nestedCategories("v1")}
	cat, err := p.AddCategoryWithID("mine", "api")
	require.NoError(t, err)
	assert.Equal(t, "mine", cat.ID)
	assert.Equal(t, []string{"v1", "mine"}, categoryShape(p.Categories))

	_, err = p.AddCategoryWithID("", "API")
	assert.ErrorIs(t, err, ErrDuplicateCategoryName)
}

func TestMoveTaskAcrossCategoriesTakesSubtasks(t *testing.T) {
	p := Project{Categories: nestedCategories("v1", "v2")}
	p.Categories[0].Tasks = nestedTasks("a", "a1<a", "a2<a", "b")
	p.Categories[1].Tasks = nestedTasks("x")

	require.NoError(t, p.MoveTask(0, 0, 1))
	assert.Equal(t, []string{"b"}, taskShape(p.Categories[0].Tasks))
	assert.Equal(t, []string{"x", "a", "a1<a", "a2<a"}, taskShape(p.Categories[1].Tasks))

	require.NoError(t, p.MoveTask(1, 2, 0))
	assert.Equal(t, []string{"b", "a1"}, taskShape(p.Categories[0].Tasks), "a lone subtask lands top-level")
}

func TestProgressAndTreeCounts(t *testing.T) {
	c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a", "a3<a", "b")}
	c.Tasks[1].Status = StatusCompleted
	c.Tasks[2].Status = StatusCancelled
	done, total := c.ChildProgress(0)
	assert.Equal(t, 2, done)
	assert.Equal(t, 3, total)
	done, total = c.ChildProgress(4)
	assert.Zero(t, done)
	assert.Zero(t, total)

	deep := Category{Tasks: nestedTasks("a", "n<a", "b<n", "c<b", "d")}
	deep.Tasks[1].Kind = KindNote
	deep.Tasks[3].Status = StatusCompleted
	done, total = deep.ChildProgress(0)
	assert.Equal(t, [2]int{1, 2}, [2]int{done, total}, "every task below counts, a note doesn't")
	done, total = deep.ChildProgress(1)
	assert.Equal(t, [2]int{1, 2}, [2]int{done, total}, "a note counts the tasks it holds")
}

func TestReleaseAndRemoveBlocks(t *testing.T) {
	c := Category{Tasks: nestedTasks("a", "a1<a", "a2<a", "b")}
	c.ReleaseChildren(0)
	require.NoError(t, c.RemoveTask(0))
	assert.Equal(t, []string{"a1", "a2", "b"}, taskShape(c.Tasks))

	c = Category{Tasks: nestedTasks("a", "b<a", "c<b", "d<c", "e<b")}
	c.ReleaseChildren(1)
	require.NoError(t, c.RemoveTask(1))
	assert.Equal(t, []string{"a", "c<a", "d<c", "e<a"}, taskShape(c.Tasks), "children go to the row's own parent")

	c = Category{Tasks: nestedTasks("a", "a1<a", "b")}
	c.RemoveTaskBlock(0)
	assert.Equal(t, []string{"b"}, taskShape(c.Tasks))
}

func TestAnIDLessItemHasNoChildren(t *testing.T) {
	tasks := nestedTasks("a", "b", "c")
	tasks[0].ID = ""
	assert.Equal(t, 1, BlockEnd(tasks, 0))
	assert.Equal(t, []string{"b", "c"}, taskShape(PickBlocks(tasks, map[string]bool{"b": true, "c": true})))

	p := Project{Categories: nestedCategories("", "h", "m")}
	require.NoError(t, p.MergeCategory(0, 2))
	assert.Equal(t, []string{"h", "m"}, categoryShape(p.Categories))
}

func TestPickBlocksKeepsTheOutlineOrder(t *testing.T) {
	tasks := nestedTasks("x", "b", "a<b", "c")
	picked := map[string]bool{"a": true, "b": true}
	assert.Equal(t, []string{"b", "a<b"}, taskShape(PickBlocks(tasks, picked)))
}

func TestMoveTaskRestampsASubtaskItUnnests(t *testing.T) {
	p := Project{Categories: nestedCategories("v1", "v2")}
	p.Categories[0].Tasks = nestedTasks("a", "a1<a")
	require.NoError(t, p.MoveTask(0, 1, 1))
	assert.NotEmpty(t, p.Categories[1].Tasks[0].UpdatedAt)
}
