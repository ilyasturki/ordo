package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadFixture(t *testing.T, path ...string) Project {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "testdata"}, path...)...))
	require.NoError(t, err)
	p, err := ParseImport(data)
	require.NoError(t, err)
	return p
}

func kindShape(tasks []Task) []string {
	out := taskShape(tasks)
	for i, t := range tasks {
		if t.Kind != "" {
			out[i] = t.Kind + ":" + out[i]
		}
	}
	return out
}

func TestSubCategoriesBecomeNotes(t *testing.T) {
	p := loadFixture(t, "migration", "meetings.json")

	assert.Equal(t, []string{"c-perso", "c-reunions"}, categoryShape(p.Categories), "categories are flat, pinned first")
	assert.Equal(t, []string{
		"note:n-rappel",
		"separator:s-anciennes",
		"t-archiver",
		"note:c-client",
		"note:n-contrat<c-client",
		"note:n-livraison<c-client",
		"note:c-equipe",
		"note:n-budget<c-equipe",
		"note:n-recrutement<c-equipe",
		"note:s-todo<c-equipe",
		"t-devis<s-todo",
		"t-devis-relire<t-devis",
		"note:n-prochaine<c-equipe",
	}, kindShape(p.Categories[1].Tasks), "each sub-category is a note with its ID, the pinned one first, after the category's own rows")

	rows := p.Categories[1].Tasks
	assert.Equal(t, "client Dupont", rows[3].Title)
	assert.Equal(t, "2026-11-10T14:00:00Z", rows[3].CreatedAt)
	assert.Equal(t, "2026-11-10T14:00:00Z", rows[3].UpdatedAt, "the note's stamp never comes from the clock")
	assert.Equal(t, "point d'équipe", rows[6].Title)
	assert.Equal(t, "2026-11-03T10:00:00Z", rows[6].UpdatedAt)
	assert.Equal(t, "todo", rows[9].Title, "a labelled separator becomes a note holding its section")
	assert.Equal(t, "red", rows[9].TagColor)
	assert.Equal(t, StatusCompleted, rows[11].Status)
	assert.NoError(t, ValidateProjectText(p))

	assert.Equal(t, 5, RequiredSchema(p))
	data, err := FileBytes(p)
	require.NoError(t, err)
	assert.NotContains(t, string(data), `"parent_id": "c-reunions"`, "no category keeps a parent")

	again, err := ParseImport(data)
	require.NoError(t, err)
	assert.Equal(t, kindShape(rows), kindShape(again.Categories[1].Tasks), "a migrated file reads back the same")
}

func TestTheNestedFixtureMigrates(t *testing.T) {
	p := loadFixture(t, "vhs", "nested.json")

	assert.Equal(t, []string{"c-v020", "c-v013", "c-next"}, categoryShape(p.Categories))
	assert.Equal(t, []string{
		"t-onboard",
		"note:c-workout",
		"t-timer<c-workout",
		"t-timer-default<t-timer",
		"t-timer-sound<t-timer",
		"t-timer-skip<t-timer",
		"t-sets<c-workout",
		"t-history<c-workout",
		"note:c-ui",
		"t-dark<c-ui",
		"t-icons<c-ui",
		"t-icons-draw<t-icons",
		"t-icons-ship<t-icons",
	}, kindShape(p.Categories[0].Tasks))
	assert.Equal(t, []string{
		"t-crash", "separator:s-later", "t-export", "note:c-exercises", "t-library<c-exercises",
	}, kindShape(p.Categories[1].Tasks))
	assert.Equal(t, 5, RequiredSchema(p))
}

func TestMigrationIsTheSameOnEveryDevice(t *testing.T) {
	a := loadFixture(t, "migration", "meetings.json")
	b := loadFixture(t, "migration", "meetings.json")
	left, err := json.Marshal(a.Categories)
	require.NoError(t, err)
	right, err := json.Marshal(b.Categories)
	require.NoError(t, err)
	assert.JSONEq(t, string(left), string(right))

	NormalizeNesting(&a)
	settled, err := json.Marshal(a.Categories)
	require.NoError(t, err)
	assert.JSONEq(t, string(left), string(settled), "a settled project is left alone")
}

func TestASubCategoryWithoutItsParentStaysACategory(t *testing.T) {
	p := Project{Categories: nestedCategories("a<gone", "b", "c<b", "d<c")}
	p.Categories[2].Tasks = nestedTasks("x")
	p.Categories[3].Tasks = nestedTasks("y")
	NormalizeNesting(&p)
	assert.Equal(t, []string{"a", "b", "d"}, categoryShape(p.Categories), "a sub-category of a sub-category was already top-level")
	assert.Equal(t, []string{"note:c", "x<c"}, kindShape(p.Categories[1].Tasks))
}

func TestASubCategoryThatStaysACategoryTakesAFreeName(t *testing.T) {
	p := Project{Categories: nestedCategories("a<gone", "b", "c<gone")}
	p.Categories[0].Name, p.Categories[2].Name = "B", "b"
	NormalizeNesting(&p)
	assert.Equal(t, []string{"B (2)", "b", "b (3)"}, []string{p.Categories[0].Name, p.Categories[1].Name, p.Categories[2].Name})

	NormalizeNesting(&p)
	assert.Equal(t, "B (2)", p.Categories[0].Name, "a settled project is left alone")
}

func TestAFileThatNeedsNoTreeKeepsItsSchema(t *testing.T) {
	p := Project{Name: "P", Categories: []Category{{ID: "c", Name: "c", Tasks: nestedTasks("a", "a1<a", "-")}}}
	data, err := FileBytes(p)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"schema": 2`)

	p.Categories[0].Tasks = nestedTasks("a", "a1<a", "a2<a1")
	data, err = FileBytes(p)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"schema": 5`)
}
