package domain

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoriesBecomeTopLevelNotes(t *testing.T) {
	p := loadFixture(t, "migration", "categories.json")

	assert.Equal(t, []string{
		"note:c-epinglee",
		"c-doublon<c-epinglee",
		"note:c-vide",
		"note:c-blanche",
		"t-blanche<c-blanche",
		"note:c-sections",
		"t-avant<c-sections",
		"separator:s-plus-tard<c-sections",
		"t-apres<c-sections",
		"separator:s-trait<c-sections",
		"t-fin<c-sections",
		"note:c-doublon-a5610718",
		"t-ok<c-doublon-a5610718",
	}, kindShape(p.Tasks), "a pinned category first, a separator a leaf under its note, a category taking an ID no row holds")

	byID := make(map[string]Task)
	for _, r := range p.Tasks {
		byID[r.ID] = r
	}
	assert.True(t, byID["c-epinglee"].Pinned)
	assert.Equal(t, "2026-10-02T08:00:00Z", byID["c-epinglee"].UpdatedAt)
	assert.Equal(t, "Vide", byID["c-vide"].Title, "an empty category is a note with nothing under it")
	assert.Equal(t, "2026-09-01T08:00:00Z", byID["c-vide"].UpdatedAt, "the note's stamp never comes from the clock")
	assert.Equal(t, "Untitled", byID["c-blanche"].Title, "a name of only spaces")
	assert.Equal(t, "Plus tard", byID["s-plus-tard"].Title)
	assert.Equal(t, "red", byID["s-plus-tard"].TagColor)
	assert.Empty(t, byID["s-trait"].Title)
	assert.Equal(t, "c-doublon", byID["c-doublon"].ID, "the task keeps its ID")
	assert.NoError(t, ValidateProjectText(p))
	assert.Empty(t, p.LegacyCategories)
}

func TestAnOrphanSubCategoryBecomesATopLevelNote(t *testing.T) {
	p := loadFixture(t, "migration", "orphan.json")

	assert.Equal(t, []string{"note:c-fille", "t-fille<c-fille", "note:c-mere", "t-mere<c-mere"}, kindShape(p.Tasks))
	assert.Equal(t, "Fille sans mère", p.Tasks[0].Title)
	assert.Empty(t, p.Tasks[0].ParentID)
}

func TestAMigratedFileWritesAsSchemaSixAndReadsBackTheSame(t *testing.T) {
	for _, name := range []string{"categories.json", "orphan.json", "meetings.json"} {
		t.Run(name, func(t *testing.T) {
			p := loadFixture(t, "migration", name)
			data, err := FileBytes(p)
			require.NoError(t, err)
			assert.Contains(t, string(data), `"schema": 6`)
			assert.NotContains(t, string(data), `"categories"`)

			again, err := ParseImport(data)
			require.NoError(t, err)
			assert.Equal(t, p.Tasks, again.Tasks)
			rewritten, err := FileBytes(again)
			require.NoError(t, err)
			assert.Equal(t, string(data), string(rewritten))
		})
	}
}

func TestEveryDeviceMigratesAFileTheSameWay(t *testing.T) {
	for _, name := range []string{"categories.json", "orphan.json", "meetings.json"} {
		t.Run(name, func(t *testing.T) {
			var first []byte
			for range 3 {
				p := loadFixture(t, "migration", name)
				data, err := FileBytes(p)
				require.NoError(t, err)
				if first == nil {
					first = data
				}
				assert.Equal(t, string(first), string(data))
			}
		})
	}
}

func TestACategoryIDHeldByARowKeepsEveryRow(t *testing.T) {
	long := ""
	for len(long) < MaxIDLen {
		long += "x"
	}
	p := Project{LegacyCategories: []Category{
		{ID: long, Name: "a", Tasks: []Task{{ID: "t1", Title: "one"}}},
		{ID: "t1", Name: "b", Tasks: []Task{{ID: "t2", Title: "two"}}},
		{ID: "t2", Name: "c", Tasks: []Task{{ID: long[:MaxIDLen-2] + "-1", Title: "three"}}},
	}}
	NormalizeNesting(&p)

	seen := make(map[string]bool)
	for _, r := range p.Tasks {
		assert.False(t, seen[r.ID], "ID %s twice", r.ID)
		assert.NoError(t, ValidateID(r.ID))
		seen[r.ID] = true
	}
	assert.Len(t, p.Tasks, 6)
	assert.Equal(t, long, p.Tasks[0].ID)
	assert.NotEqual(t, "t1", p.Tasks[2].ID)
	assert.Equal(t, "t1", p.Tasks[1].ID)
}

func randomLegacyProject(rng *rand.Rand) Project {
	var p Project
	next := 0
	id := func(prefix string) string {
		next++
		return fmt.Sprintf("%s%d", prefix, next)
	}
	for range rng.Intn(5) {
		c := Category{
			ID:        id("c"),
			Name:      fmt.Sprintf("name %d", next),
			CreatedAt: fmt.Sprintf("2026-01-%02dT00:00:00Z", 1+rng.Intn(28)),
			Pinned:    rng.Intn(3) == 0,
		}
		if rng.Intn(2) == 0 {
			c.UpdatedAt = "2026-02-01T00:00:00Z"
		}
		var open []string
		for range rng.Intn(9) {
			t := Task{ID: id("t"), Title: "row", Status: StatusTodo}
			switch rng.Intn(6) {
			case 0:
				t.Kind, t.Status = KindSeparator, ""
				if rng.Intn(2) == 0 {
					t.Title = ""
				}
			case 1:
				t.Kind, t.Status = KindNote, ""
			}
			if len(open) > 0 && rng.Intn(2) == 0 && t.Kind != KindSeparator {
				t.ParentID = open[rng.Intn(len(open))]
			}
			if t.Kind != KindSeparator {
				open = append(open, t.ID)
			}
			c.Tasks = append(c.Tasks, t)
		}
		p.LegacyCategories = append(p.LegacyCategories, c)
	}
	return p
}

func canonicalCategories(cats []Category) []Category {
	out := slices.Clone(cats)
	for i := range out {
		if len(out[i].Tasks) == 0 {
			out[i].Tasks = nil
		}
	}
	return out
}

func expectedLegacyShape(p Project) []Category {
	var cats []Category
	for _, c := range p.LegacyCategories {
		cats = append(cats, Category{
			ID: c.ID, Name: c.Name, CreatedAt: c.CreatedAt, UpdatedAt: cmp.Or(c.UpdatedAt, c.CreatedAt),
			Pinned: c.Pinned, Tasks: normalizeCategoryRows(slices.Clone(c.Tasks)),
		})
	}
	slices.SortStableFunc(cats, func(a, b Category) int { return cmp.Compare(pinRank(a), pinRank(b)) })
	return canonicalCategories(cats)
}

func TestTheLegacyShapeInvertsTheMigration(t *testing.T) {
	for seed := range int64(300) {
		rng := rand.New(rand.NewSource(seed))
		x := randomLegacyProject(rng)
		want := expectedLegacyShape(x)

		y := Project{LegacyCategories: slices.Clone(x.LegacyCategories)}
		NormalizeNesting(&y)
		require.Empty(t, y.LegacyCategories)
		got := canonicalCategories(LegacyShape(y))
		require.Equal(t, want, got, "seed %d", seed)

		z := Project{LegacyCategories: LegacyShape(y)}
		NormalizeNesting(&z)
		require.Equal(t, y.Tasks, z.Tasks, "a project read back from its legacy shape is the same rows, seed %d", seed)

		again := Project{Tasks: slices.Clone(y.Tasks)}
		NormalizeNesting(&again)
		require.Equal(t, y.Tasks, again.Tasks, "a settled project is left alone, seed %d", seed)
	}
}

func TestLooseTopLevelRowsStayOutOfTheNotesInTheLegacyShape(t *testing.T) {
	p := Project{Tasks: []Task{
		{ID: "a", Title: "loose", Status: StatusTodo},
		{ID: "a1", Title: "sub", Status: StatusTodo, ParentID: "a"},
		{ID: "n", Title: "Note", Kind: KindNote},
		{ID: "n1", Title: "under", Status: StatusTodo, ParentID: "n"},
		{ID: "b", Title: "loose again", Status: StatusTodo},
	}}
	cats := LegacyShape(p)
	require.Len(t, cats, 3)
	assert.Equal(t, []string{"a", "a1<a"}, taskShape(cats[0].Tasks))
	assert.Equal(t, "n", cats[1].ID)
	assert.Equal(t, []string{"n1"}, taskShape(cats[1].Tasks))
	assert.Equal(t, []string{"b"}, taskShape(cats[2].Tasks))
	assert.NotEqual(t, cats[0].Name, cats[2].Name)
	assert.NotEqual(t, cats[0].ID, cats[2].ID)
}
