package operations

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestNewCategoryPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		cats string
		add  string
		want string
	}{
		{"newest first series", "ai|dispatch 4|dispatch 3|v0.14.4|v0.2.0", "dispatch 5", "dispatch 4"},
		{"a version under the dispatches", "ai|dispatch 4|v0.14.4|v0.2.0", "v0.20.0", "v0.14.4"},
		{"a number inside the series", "dispatch 4|dispatch 2", "dispatch 3", "dispatch 2"},
		{"older than all", "backlog|dispatch 3|dispatch 2|done", "dispatch 1", "done"},
		{"oldest first", "v0.0.0|v0.1.0|v1.5.5|FUTURE|MARKETING", "v1.6.0", "FUTURE"},
		{"oldest first, inside", "v0.0.0|v1.5.5|FUTURE", "v1.0", "v1.5.5"},
		{"one member counts as newest first", "next|dispatch 1", "dispatch 2", "dispatch 1"},
		{"numéro and numero are one series", "numéro 2|numero 1", "Numéro 3", "numéro 2"},
		{"a dotted number in a named series", "dispatch 4|dispatch 3|v0.14.4|v0.2.0", "dispatch 3.5", "dispatch 3"},
		{"past a dotted member", "dispatch 4|dispatch 3.5|dispatch 3|v0.2.0", "dispatch 3.7", "dispatch 3.5"},
		{"a named version without a series", "dispatch 4|v0.14.4|v0.2.0", "release 0.5", "v0.2.0"},
		{"a sub-series", "backlog|dispatch UI 2|dispatch plain 4|dispatch plain 3", "dispatch plain 5", "dispatch plain 4"},
		{"first of a series", "backlog|v2.0|v1.0", "dispatch 1", "v2.0"},
		{"no number", "backlog|v2.0|v1.0", "ideas", "v2.0"},
		{"no numbered category", "inbox|i18n|3D", "gaming", ""},
		{"empty project", "", "inbox", ""},
		{"a member moved last keeps oldest first", "dispatch 2|dispatch 3|dispatch 4|dispatch 1|x", "dispatch 5", "dispatch 1"},
		{"a member moved first keeps newest first", "dispatch 1|dispatch 4|dispatch 3|dispatch 2", "dispatch 5", "dispatch 4"},
		{"a misplaced member counts for nothing", "d 4|d 3|d 2|d 1|d 5", "d 6", "d 4"},
		{"a misplaced member in the middle", "d 1|d 2|d 9|d 3|d 4", "d 10", ""},
		{"two members follow the other series", "d 1|d 2|v3.0|v2.0|v1.0", "d 3", "d 1"},
		{"two members alone keep their order", "d 1|d 2", "d 3", ""},
		{"a tie follows the other series", "v0.1.0|v0.2.0|dispatch 2|dispatch 3|dispatch 1", "dispatch 4", "dispatch 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cats []domain.Category
			if tc.cats != "" {
				for _, n := range strings.Split(tc.cats, "|") {
					cats = append(cats, domain.Category{ID: n, Name: n})
				}
			}
			assert.Equal(t, tc.want, NewCategoryPlace(cats, tc.add))
		})
	}
}

// Out of a sorted series of three or more, a move warns and going back is silent; one that leaves
// it sorted is silent.
func TestSeriesBreak_FromASortedSeries(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for trial := range 5000 {
		size, newestOnTop := 2+rng.IntN(7), rng.IntN(2) == 0
		var cats []domain.Category
		for n := 1; n <= size; n++ {
			cats = append(cats, domain.Category{ID: strconv.Itoa(n), Name: "dispatch " + strconv.Itoa(n)})
		}
		if newestOnTop {
			slices.Reverse(cats)
		}
		cats = slices.Insert(cats, rng.IntN(len(cats)+1), domain.Category{ID: "other", Name: "ideas"})

		from, to := rng.IntN(len(cats)), rng.IntN(len(cats))
		moved := cats[from]
		after := slices.Insert(slices.Delete(slices.Clone(cats), from, from+1), to, moved)
		ids := func(cats []domain.Category) (n []int) {
			for _, c := range cats {
				if at, err := strconv.Atoi(c.ID); err == nil {
					n = append(n, at)
				}
			}
			return n
		}
		direction, broke := SeriesBreak(cats, after, moved.ID)
		want := size > 2 && !slices.Equal(ids(cats), ids(after))
		if size > 2 && (broke != want || broke && direction != newestOnTop) {
			t.Fatalf("trial %d: %v -> %v moving %s: broke %v newest on top %v", trial, names(cats), names(after), moved.ID, broke, direction)
		}
		if slices.Equal(ids(cats), ids(after)) && broke {
			t.Fatalf("trial %d: a move keeping the series warns", trial)
		}
		if _, again := SeriesBreak(after, cats, moved.ID); broke && again {
			t.Fatalf("trial %d: going back from %v warns", trial, names(after))
		}
	}
}

// A series turned round one member at a time warns at every step but the last.
func TestSeriesBreak_TurningASeriesRound(t *testing.T) {
	for size := 3; size <= 8; size++ {
		var cats []domain.Category
		for n := size; n > 0; n-- {
			cats = append(cats, domain.Category{ID: strconv.Itoa(n), Name: "dispatch " + strconv.Itoa(n)})
		}
		for n := 2; n <= size; n++ {
			i := slices.IndexFunc(cats, func(c domain.Category) bool { return c.ID == strconv.Itoa(n) })
			moved := cats[i]
			after := append(slices.Delete(slices.Clone(cats), i, i+1), moved)
			if _, broke := SeriesBreak(cats, after, moved.ID); broke != (n < size) {
				t.Errorf("size %d, moving %d: %v -> %v: warns %v", size, n, names(cats), names(after), broke)
			}
			cats = after
		}
	}
}

func names(cats []domain.Category) (out []string) {
	for _, c := range cats {
		out = append(out, c.Name)
	}
	return out
}
