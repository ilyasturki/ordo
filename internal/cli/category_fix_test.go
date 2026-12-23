package cli

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// Whatever order the series is in, the move a warning advises warns about nothing; out of a sorted
// one of three or more, it is always advised and gives that order back.
func TestAdvisedSeriesMoveNeverWarns(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for trial := range 3000 {
		project := domain.Project{Name: "P"}
		size, sorted := 2+rng.IntN(7), rng.IntN(2) == 0
		var names []string
		for n := 1; n <= size; n++ {
			names = append(names, "dispatch "+strconv.Itoa(n))
		}
		if !sorted {
			rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		} else if rng.IntN(2) == 0 {
			slices.Reverse(names)
		}
		names = slices.Insert(names, rng.IntN(len(names)+1), "ideas")
		if rng.IntN(2) == 0 {
			names = append(names, "v2.0", "v1.0")
		}
		for _, name := range names {
			if _, err := operations.CreateCategory(&project, name); err != nil {
				t.Fatal(err)
			}
		}
		from, to := rng.IntN(len(project.Tasks)), rng.IntN(len(project.Tasks))
		id := project.Tasks[from].ID
		moved := operations.Clone(project)
		row := moved.Tasks[from]
		moved.Tasks = slices.Insert(slices.Delete(moved.Tasks, from, from+1), to, row)
		if _, broke := operations.SeriesBreak(project.Categories(), moved.Categories(), id); !broke {
			continue
		}
		how, target, err := seriesFix(project, moved, id)
		if err != nil {
			t.Fatal(err)
		}
		if how == "" {
			if sorted && size > 2 {
				t.Fatalf("trial %d: nothing advised out of a sorted series: %v", trial, categoryNames(moved))
			}
			continue
		}
		flag := putBack(target, id)
		advised := operations.Clone(moved)
		var before, after string
		var first, last bool
		switch {
		case flag == "--first":
			first = true
		case flag == "--last":
			last = true
		case flag[:8] == "--before":
			before = flag[9:]
		default:
			after = flag[8:]
		}
		if err := placeCategory(&advised, id, before, after, first, last, 0); err != nil {
			t.Fatalf("trial %d: %s from %v: %v", trial, flag, categoryNames(moved), err)
		}
		if _, broke := operations.SeriesBreak(moved.Categories(), advised.Categories(), id); broke {
			t.Fatalf("trial %d: %s from %v warns", trial, flag, categoryNames(moved))
		}
		if sorted && size > 2 && !slices.Equal(categoryOrder(advised), categoryOrder(project)) {
			t.Fatalf("trial %d: %s gives %v, not %v", trial, flag, categoryNames(advised), categoryNames(project))
		}
	}
}
