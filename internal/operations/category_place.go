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
// first of a series, above the first numbered category.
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
	newestOnTop, _ := seriesDirection(all, want.series)
	// The new one goes beside the closest number under it among the members in order.
	kept := inOrder(at, orderSign(newestOnTop))
	under := -1
	for _, k := range kept {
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
		return nextCategory(cats, members[kept[len(kept)-1]])
	}
	return cats[members[kept[0]]].ID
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

// SeriesPlace is the category id would be added above to sit in its numbered series, empty for last.
func SeriesPlace(all []domain.Category, id string) string {
	others := slices.DeleteFunc(slices.Clone(all), func(c domain.Category) bool { return c.ID == id })
	for _, c := range all {
		if c.ID == id {
			return NewCategoryPlace(others, c.Name)
		}
	}
	return ""
}

// SeriesBreak reports that the move from before to after left id out of the order its numbered
// series ran in before, newest on top or not. A move that ends a disordered series sorted never does.
func SeriesBreak(before, after []domain.Category, id string) (newestOnTop, broke bool) {
	series := wholeSeries(before)
	var own numbered
	for _, c := range after {
		if c.ID == id && !c.Pinned && !c.Loose {
			own, _ = numberOf(c.Name, series)
		}
	}
	if own.series == "" {
		return true, false
	}
	was, now := members(before, own.series), members(after, own.series)
	newestOnTop, known := seriesDirection(before, own.series)
	if !known || slices.Equal(was, now) {
		return newestOnTop, false
	}
	_, wasSorted := sortedRun(was)
	if _, sorted := sortedRun(now); sorted && !wasSorted {
		return newestOnTop, false
	}
	// wrong is how a member above compares to one below it when the two are out of order.
	wrong, above := -orderSign(newestOnTop), true
	series = wholeSeries(after)
	for _, c := range after {
		if c.ID == id {
			above = false
			continue
		}
		n, ok := numberOf(c.Name, series)
		if !ok || n.series != own.series || c.Pinned || c.Loose {
			continue
		}
		x, y := n.at, own.at
		if !above {
			x, y = y, x
		}
		if slices.Compare(x[:], y[:]) == wrong {
			return newestOnTop, true
		}
	}
	return newestOnTop, false
}

// seriesDirection is the way the series name runs in cats: its own when three or more members are
// sorted, else the one the other sorted series share, else that of its longest run in order, newest
// on top on a tie. known is false when two sorted members or fewer are all there is to tell by.
func seriesDirection(cats []domain.Category, name string) (newestOnTop, known bool) {
	at := members(cats, name)
	own, sorted := sortedRun(at)
	if sorted && len(at) > 2 {
		return own, true
	}
	if shared, ok := sharedDirection(cats, name); ok {
		return shared, true
	}
	switch {
	case sorted:
		return own, false
	case len(at) < 2:
		return true, false
	}
	return len(inOrder(at, 1)) >= len(inOrder(at, -1)), true
}

// sharedDirection is the way every sorted series but name runs, ok false when none is or they differ.
func sharedDirection(cats []domain.Category, name string) (newestOnTop, ok bool) {
	series := wholeSeries(cats)
	up, down := false, false
	for _, c := range cats {
		n, numbered := numberOf(c.Name, series)
		if !numbered || n.series == name {
			continue
		}
		switch newest, sorted := sortedRun(members(cats, n.series)); {
		case sorted && newest:
			down = true
		case sorted:
			up = true
		}
	}
	return down, down != up
}

func orderSign(newestOnTop bool) int {
	if newestOnTop {
		return 1
	}
	return -1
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

func sortedRun(at [][3]int) (newestOnTop, ok bool) {
	down, up := false, false
	for i := range at {
		for _, below := range at[i+1:] {
			switch d := slices.Compare(at[i][:], below[:]); {
			case d > 0:
				down = true
			case d < 0:
				up = true
			}
		}
	}
	return down, down != up
}

// inOrder is the indexes of the longest run of at already in order, newest first with sign 1,
// oldest with -1: the topmost such run when several are as long.
func inOrder(at [][3]int, sign int) []int {
	follows := func(i, j int) bool { return slices.Compare(at[i][:], at[j][:]) != -sign }
	from := make([]int, len(at))
	longest := 0
	for i := len(at) - 1; i >= 0; i-- {
		from[i] = 1
		for j := i + 1; j < len(at); j++ {
			if follows(i, j) {
				from[i] = max(from[i], from[j]+1)
			}
		}
		longest = max(longest, from[i])
	}
	run := make([]int, 0, longest)
	for i := range at {
		if from[i] == longest-len(run) && (len(run) == 0 || follows(run[len(run)-1], i)) {
			run = append(run, i)
		}
	}
	return run
}
