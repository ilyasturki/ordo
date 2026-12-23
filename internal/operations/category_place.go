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

var seriesDotted = regexp.MustCompile(`(?:^|[\s#])(\d+(?:\.\d+){1,2})(?:$|[\s:,;()\-–—])`)

type numbered struct {
	series string
	at     [3]int
}

// numberOf reads name's place in a series; series holds those named by whole numbers, which a dotted one joins.
func numberOf(name string, series map[string]bool) (numbered, bool) {
	if m := seriesDotted.FindStringSubmatchIndex(name); m != nil {
		if s := seriesName(name[:m[2]]); series[s] {
			var at [3]int
			for i, part := range strings.Split(name[m[2]:m[3]], ".") {
				at[i], _ = strconv.Atoi(part)
			}
			return numbered{series: s, at: at}, true
		}
	}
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
	return numbered{series: seriesName(name[:m[2]]), at: [3]int{n}}, true
}

func seriesName(prefix string) string {
	word := strings.ToLower(strings.TrimRight(prefix, " #"))
	return "w:" + strings.ReplaceAll(word, "é", "e")
}

func wholeSeries(cats []domain.Category) map[string]bool {
	series := map[string]bool{}
	for _, c := range cats {
		if n, ok := numberOf(c.Name, nil); ok && n.series != "v" && n.series != "w:" {
			series[n.series] = true
		}
	}
	return series
}

// NewCategoryPlace is the category a new one named name lands above, empty for last. A numbered
// name goes by its number among its series, in the direction the series runs, newest on top when
// that can't be told; any other, and the first of a series, above the first numbered category.
func NewCategoryPlace(all []domain.Category, name string) string {
	want, isNumbered := numberOf(name, wholeSeries(all))
	return seriesPlace(all, want, isNumbered)
}

// newestVersionPlace is where a version newer than all of them lands.
func newestVersionPlace(all []domain.Category) string {
	return seriesPlace(all, numbered{series: "v", at: [3]int{math.MaxInt}}, true)
}

func seriesPlace(all []domain.Category, want numbered, isNumbered bool) string {
	cats := slices.DeleteFunc(slices.Clone(all), func(c domain.Category) bool { return c.Loose || c.Pinned })
	series := wholeSeries(cats)
	first := -1
	var members []int
	var at [][3]int
	for i, c := range cats {
		n, ok := numberOf(c.Name, series)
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

// RenamePlace is the category a rename from old lands above, empty for last. ok is false when the
// category stays: it is pinned, its number is the same, or no other member shares the new name's series.
func RenamePlace(all []domain.Category, id, old, name string) (before string, ok bool) {
	others := slices.DeleteFunc(slices.Clone(all), func(c domain.Category) bool { return c.ID == id })
	if len(others) == len(all) || slices.ContainsFunc(all, func(c domain.Category) bool { return c.ID == id && c.Pinned }) {
		return "", false
	}
	series := wholeSeries(others)
	want, isNumbered := numberOf(name, series)
	if !isNumbered {
		return "", false
	}
	if was, wasNumbered := numberOf(old, series); wasNumbered && was.at == want.at {
		return "", false
	}
	if !slices.ContainsFunc(others, func(c domain.Category) bool {
		n, ok := numberOf(c.Name, series)
		return ok && n.series == want.series && !c.Loose && !c.Pinned
	}) {
		return "", false
	}
	return seriesPlace(others, want, true), true
}

// SeriesBreak reports that the categories went from before to after by putting id further from
// the order its numbered series had, newest on top or not.
func SeriesBreak(before, after []domain.Category, id string) (newestOnTop, broke bool) {
	series := wholeSeries(before)
	members := func(cats []domain.Category) (at [][3]int) {
		var own string
		for _, c := range cats {
			if c.ID == id && !c.Pinned && !c.Loose {
				n, _ := numberOf(c.Name, series)
				own = n.series
			}
		}
		for _, c := range cats {
			if n, ok := numberOf(c.Name, series); ok && own != "" && n.series == own && !c.Pinned && !c.Loose {
				at = append(at, n.at)
			}
		}
		return at
	}
	// Every pair counts, so one misplaced member doesn't turn the series around.
	pairs := func(at [][3]int) (down, up int) {
		for i := range at {
			for _, below := range at[i+1:] {
				switch d := slices.Compare(at[i][:], below[:]); {
				case d > 0:
					down++
				case d < 0:
					up++
				}
			}
		}
		return down, up
	}
	down, up := pairs(members(before))
	nowDown, nowUp := pairs(members(after))
	newestOnTop = down >= up
	if newestOnTop {
		return true, nowUp > up
	}
	return false, nowDown > down
}
