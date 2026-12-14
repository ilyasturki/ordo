package merge

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

type shaper struct {
	r    *rand.Rand
	next int
}

func (s *shaper) id(prefix string) string {
	s.next++
	return fmt.Sprintf("%s%d", prefix, s.next)
}

func (s *shaper) base() domain.Project {
	p := domain.Project{ID: "p", Name: "P"}
	var cats []domain.Category
	for range s.r.IntN(5) {
		cat := domain.Category{ID: s.id("c"), Name: fmt.Sprintf("Cat %d", s.r.IntN(4))}
		for range s.r.IntN(9) {
			t := row(s.id("t"), fmt.Sprintf("Task %d", s.next))
			if n := len(cat.Tasks); n > 0 && s.r.IntN(4) == 0 {
				t.ParentID = cat.Tasks[n-1].ID
			}
			cat.Tasks = append(cat.Tasks, t)
		}
		cats = append(cats, cat)
	}
	p.Tasks = domain.Rows(cats)
	domain.NormalizeNesting(&p)
	return p
}

// edit applies a handful of random edits of every kind the merge reads: fields, adds, deletes, moves.
func (s *shaper) edit(p domain.Project, shared []string) domain.Project {
	p = Clone(p)
	cats := domain.LegacyShape(p)
	for range s.r.IntN(6) {
		if len(cats) == 0 || s.r.IntN(8) == 0 {
			name := fmt.Sprintf("Cat %d", s.r.IntN(4))
			id := s.id("c")
			if s.r.IntN(2) == 0 {
				id = shared[0]
			}
			if !slices.ContainsFunc(cats, func(c domain.Category) bool { return c.ID == id }) {
				cats = slices.Insert(cats, s.r.IntN(len(cats)+1), domain.Category{ID: id, Name: name})
			}
			continue
		}
		ci := s.r.IntN(len(cats))
		cat := &cats[ci]
		switch op := s.r.IntN(9); {
		case op == 0:
			cats = slices.Delete(cats, ci, ci+1)
		case op == 1 && len(cats) > 1:
			c := cats[ci]
			cats = slices.Delete(cats, ci, ci+1)
			cats = slices.Insert(cats, s.r.IntN(len(cats)+1), c)
		case op == 2:
			cat.Name = fmt.Sprintf("Cat %d", s.r.IntN(4))
		case len(cat.Tasks) == 0 || op == 3:
			t := row(s.id("t"), fmt.Sprintf("Added %d", s.next))
			if s.r.IntN(3) == 0 {
				t.ID = shared[1]
			}
			if !slices.ContainsFunc(cats, func(c domain.Category) bool {
				return slices.ContainsFunc(c.Tasks, func(x domain.Task) bool { return x.ID == t.ID })
			}) {
				cat.Tasks = slices.Insert(cat.Tasks, s.r.IntN(len(cat.Tasks)+1), t)
			}
		case op == 4:
			ti := s.r.IntN(len(cat.Tasks))
			cat.Tasks = slices.Delete(cat.Tasks, ti, ti+1)
		case op == 5:
			ti := s.r.IntN(len(cat.Tasks))
			t := cat.Tasks[ti]
			cat.Tasks = slices.Delete(cat.Tasks, ti, ti+1)
			cat.Tasks = slices.Insert(cat.Tasks, s.r.IntN(len(cat.Tasks)+1), t)
		case op == 6:
			ti := s.r.IntN(len(cat.Tasks))
			t := cat.Tasks[ti]
			cat.Tasks = slices.Delete(cat.Tasks, ti, ti+1)
			to := &cats[s.r.IntN(len(cats))]
			to.Tasks = slices.Insert(to.Tasks, s.r.IntN(len(to.Tasks)+1), t)
		case op == 7:
			cat.Tasks[s.r.IntN(len(cat.Tasks))].Title = fmt.Sprintf("Title %d", s.r.IntN(3))
		default:
			cat.Tasks[s.r.IntN(len(cat.Tasks))].Priority = domain.PriorityOrder[s.r.IntN(len(domain.PriorityOrder))]
		}
	}
	p.Tasks = domain.Rows(cats)
	domain.NormalizeNesting(&p)
	return p
}

// addsTwinName reports a new top-level note named like another, which a merge folds into one by design.
func addsTwinName(base, side domain.Project) bool {
	had := make(map[string]bool)
	for _, t := range base.Tasks {
		had[t.ID] = true
	}
	names := make(map[string]bool)
	for _, t := range side.Tasks {
		if t.ParentID != "" || !t.IsNote() {
			continue
		}
		name := domain.NormalizeName(t.Title)
		if names[name] && !had[t.ID] || !had[t.ID] && slices.ContainsFunc(base.Tasks, func(b domain.Task) bool {
			return b.ParentID == "" && b.IsNote() && domain.NormalizeName(b.Title) == name
		}) {
			return true
		}
		names[name] = true
	}
	return false
}

// byID drops the order, which a merge only keeps for rows it can tell were moved.
func byID(p domain.Project) domain.Project {
	p = Clone(p)
	slices.SortStableFunc(p.Tasks, func(a, b domain.Task) int { return strings.Compare(a.ID, b.ID) })
	return p
}

func TestThreeKeepsWhatOneSideChangedAndTheOtherLeftAlone(t *testing.T) {
	s := &shaper{r: rand.New(rand.NewPCG(7, 11))}
	for i := range 5000 {
		base := s.base()
		shared := []string{s.id("c"), s.id("t")}
		side := s.edit(base, shared)
		if addsTwinName(base, side) {
			continue
		}
		for name, got := range map[string]Result{
			"mine":   Three(base, side, base),
			"theirs": Three(base, base, side),
			"both":   Three(base, side, side),
		} {
			require.Empty(t, got.Collisions, "case %d %s", i, name)
			require.True(t, Same(byID(side), byID(got.Project)), "case %d %s", i, name)
		}
	}
}

func TestThreeIsStableOnItsOwnResult(t *testing.T) {
	s := &shaper{r: rand.New(rand.NewPCG(3, 5))}
	for i := range 5000 {
		base := s.base()
		shared := []string{s.id("c"), s.id("t")}
		mine, theirs := s.edit(base, shared), s.edit(base, shared)
		got := Three(base, mine, theirs).Project
		again := Three(got, got, got).Project
		require.True(t, Same(got, again), "case %d", i)
	}
}
