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
// name goes by its number among its series, in the direction the series runs; any other, and the
// first of a series, above the first numbered category. past is as seriesDirection's orders.
func NewCategoryPlace(all []domain.Category, name string, past ...[]domain.Category) string {
	want, isNumbered := numberOf(name, wholeSeries(all))
	return seriesPlace(all, want, isNumbered, past)
}

// newestVersionPlace is where a version newer than all of them lands.
func newestVersionPlace(all []domain.Category) string {
	return seriesPlace(all, numbered{series: "v", at: [3]int{math.MaxInt}}, true, nil)
}

func seriesPlace(all []domain.Category, want numbered, isNumbered bool, past [][]domain.Category) string {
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
	newestOnTop, known := seriesDirection(want.series, append(slices.Clone(past), all))
	newestOnTop = newestOnTop || !known
	// The new one goes beside the closest number under it, so a member out of place moves nothing.
	under := -1
	for k := range members {
		d := slices.Compare(at[k][:], want.at[:])
		if (d < 0 || d == 0 && !newestOnTop) && (under < 0 || slices.Compare(at[k][:], at[under][:]) > 0) {
			under = k
		}
	}
	switch {
	case under >= 0 && newestOnTop:
		return cats[members[under]].ID
	case under >= 0:
		return nextCategory(cats, members[under])
	case newestOnTop:
		return nextCategory(cats, members[len(members)-1])
	}
	return cats[members[0]].ID
}

// RenamePlace is the category a rename from old lands above, empty for last. ok is false when the
// category stays: it is pinned, its number is the same, or no other member shares the new name's series.
func RenamePlace(all []domain.Category, id, old, name string, past ...[]domain.Category) (before string, ok bool) {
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
	return seriesPlace(others, want, true, past), true
}

// SeriesBreak reports that the categories went from before to after by putting id further from
// the order its numbered series runs in, newest on top or not. past is as seriesDirection's orders,
// before when empty.
func SeriesBreak(before, after []domain.Category, id string, past ...[]domain.Category) (newestOnTop, broke bool) {
	series := wholeSeries(before)
	var own string
	for _, c := range after {
		if c.ID == id && !c.Pinned && !c.Loose {
			n, _ := numberOf(c.Name, series)
			own = n.series
		}
	}
	if own == "" {
		return true, false
	}
	if len(past) == 0 {
		past = [][]domain.Category{before}
	}
	was, now := members(before, own), members(after, own)
	newestOnTop, known := seriesDirection(own, past)
	if !known {
		if _, sorted := sortedRun(now); sorted {
			return true, false
		}
		down, up := pairs(was)
		newestOnTop = down >= up
	}
	against := func(at [][3]int) int {
		down, up := pairs(at)
		if newestOnTop {
			return up
		}
		return down
	}
	return newestOnTop, against(now) > against(was)
}

// seriesDirection is the way the series name runs, read from orders the categories have had, oldest
// first: the latest one holding it sorted says it. When none does, the direction the last order is
// fewer moves away from, then the one the other series of that order have.
func seriesDirection(name string, orders [][]domain.Category) (newestOnTop, known bool) {
	for _, cats := range slices.Backward(orders) {
		if newestOnTop, ok := sortedRun(members(cats, name)); ok {
			return newestOnTop, true
		}
	}
	last := orders[len(orders)-1]
	at := members(last, name)
	if down, up := longestRun(at, 1), longestRun(at, -1); down != up {
		return down > up, true
	}
	lean, seen := 0, map[string]bool{name: true}
	series := wholeSeries(last)
	for _, c := range last {
		n, ok := numberOf(c.Name, series)
		if !ok || seen[n.series] {
			continue
		}
		seen[n.series] = true
		switch newest, ok := sortedRun(members(last, n.series)); {
		case ok && newest:
			lean++
		case ok:
			lean--
		}
	}
	return lean > 0, lean != 0
}

// members is the numbers of the unpinned categories of the series name, top first.
func members(cats []domain.Category, name string) (at [][3]int) {
	series := wholeSeries(cats)
	for _, c := range cats {
		if n, ok := numberOf(c.Name, series); ok && n.series == name && !c.Pinned && !c.Loose {
			at = append(at, n.at)
		}
	}
	return at
}

// pairs counts the pairs of at that read newest first and those that read oldest first.
func pairs(at [][3]int) (down, up int) {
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

func sortedRun(at [][3]int) (newestOnTop, ok bool) {
	down, up := pairs(at)
	return down > 0, (down > 0) != (up > 0)
}

// longestRun is the most members of at already in order: newest first with sign 1, oldest with -1.
func longestRun(at [][3]int, sign int) (longest int) {
	run := make([]int, len(at))
	for i := range at {
		run[i] = 1
		for j := range i {
			if slices.Compare(at[j][:], at[i][:]) == sign {
				run[i] = max(run[i], run[j]+1)
			}
		}
		longest = max(longest, run[i])
	}
	return longest
}
