package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// pinnedCategories specs are nestedCategories' with a leading "*" for a pinned one.
func pinnedCategories(specs ...string) []Category {
	cats := make([]Category, len(specs))
	for i, s := range specs {
		pinned := s != "" && s[0] == '*'
		if pinned {
			s = s[1:]
		}
		cats[i] = nestedCategories(s)[0]
		cats[i].Pinned = pinned
	}
	return cats
}

func pinShape(cats []Category) []string {
	out := categoryShape(cats)
	for i, c := range cats {
		if c.Pinned {
			out[i] = "*" + out[i]
		}
	}
	return out
}

func TestSettlePinnedPutsPinnedFirst(t *testing.T) {
	cases := []struct {
		name     string
		in, want []string
	}{
		{"already settled", []string{"*a", "*b", "c"}, []string{"*a", "*b", "c"}},
		{"a newly pinned one ends the pinned run", []string{"*a", "b", "*c", "d"}, []string{"*a", "*c", "b", "d"}},
		{"a newly unpinned one starts the rest", []string{"a", "*b", "c"}, []string{"*b", "a", "c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Project{Tasks: Rows(pinnedCategories(tc.in...))}
			p.SettlePinned()
			assert.Equal(t, tc.want, pinShape(p.Categories()))
		})
	}
}

func TestNormalizeNestingSettlesPins(t *testing.T) {
	p := Project{Tasks: Rows(pinnedCategories("a", "*b", "c"))}
	NormalizeNesting(&p)
	assert.Equal(t, []string{"*b", "a", "c"}, pinShape(p.Categories()))
}

func TestReverseCategoriesReversesEachRun(t *testing.T) {
	p := Project{Tasks: Rows(pinnedCategories("*a", "*b", "c", "d"))}
	p.ReverseCategories()
	assert.Equal(t, []string{"*b", "*a", "d", "c"}, pinShape(p.Categories()))
	p.ReverseCategories()
	assert.Equal(t, []string{"*a", "*b", "c", "d"}, pinShape(p.Categories()))
}
