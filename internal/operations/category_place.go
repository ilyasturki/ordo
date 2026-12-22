package operations

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

// A number standing as its own word: "dispatch 5", not "i18n" or "3D".
var seriesNumber = regexp.MustCompile(`(?:^|[\s#])(\d+)(?:$|[\s:,;()\-–—])`)

type numbered struct {
	series string
	at     [3]int
}

func numberOf(name string) (numbered, bool) {
	if v, ok := domain.VersionNumbers(name); ok {
		return numbered{series: "v", at: v}, true
	}
	m := seriesNumber.FindStringSubmatchIndex(name)
	if m == nil {
		return numbered{}, false
	}
	n, err := strconv.Atoi(name[m[2]:m[3]])
	if err != nil {
		return numbered{}, false
	}
	word := strings.ToLower(strings.TrimRight(name[:m[2]], " #"))
	return numbered{series: "w:" + strings.ReplaceAll(word, "é", "e"), at: [3]int{n}}, true
}

// NewCategoryPlace is the category a new one named name lands above, empty for last. A numbered
// name goes by its number among its series, in the direction the series runs, newest on top when
// that can't be told; any other, and the first of a series, above the first numbered category.
func NewCategoryPlace(all []domain.Category, name string) string {
	want, isNumbered := numberOf(name)
	return seriesPlace(all, want, isNumbered)
}

// newestVersionPlace is where a version newer than all of them lands.
func newestVersionPlace(all []domain.Category) string {
	return seriesPlace(all, numbered{series: "v", at: [3]int{math.MaxInt}}, true)
}

func seriesPlace(all []domain.Category, want numbered, isNumbered bool) string {
	cats := slices.DeleteFunc(slices.Clone(all), func(c domain.Category) bool { return c.Loose || c.Pinned })
	first := -1
	var members []int
	var at [][3]int
	for i, c := range cats {
		n, ok := numberOf(c.Name)
		if !ok {
			continue
		}
		if first < 0 {
			first = i
		}
		if isNumbered && n.series == want.series {
			members, at = append(members, i), append(at, n.at)
		}
	}
	if len(members) == 0 {
		if first < 0 {
			return ""
		}
		return cats[first].ID
	}
	compare := func(a, b [3]int) int { return slices.Compare(a[:], b[:]) }
	newestOnTop := compare(at[0], at[len(at)-1]) >= 0
	for k, i := range members {
		if d := compare(at[k], want.at); d < 0 && newestOnTop || d > 0 && !newestOnTop {
			return cats[i].ID
		}
	}
	return nextCategory(cats, members[len(members)-1])
}
