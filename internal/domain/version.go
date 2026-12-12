package domain

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

type VersionPart int

const (
	// PatchPart is the last part a version has: the patch of v1.2.3, the minor of v1.2.
	PatchPart VersionPart = iota
	MinorPart
	MajorPart
)

var (
	ErrNoVersion   = errors.New("no version in this name")
	ErrVersionZero = errors.New("the version is already at 0")

	versionPattern = regexp.MustCompile(`\bv?(\d+)\.(\d+)(?:\.(\d+))?`)
)

// versionSpans are the byte ranges of the first version's major, minor and patch; patch is nil on a two-part version.
func versionSpans(name string) [][]int {
	for _, m := range versionPattern.FindAllStringSubmatchIndex(name, -1) {
		if rest := name[m[1]:]; len(rest) >= 2 && rest[0] == '.' && rest[1] >= '0' && rest[1] <= '9' {
			continue
		}
		spans := [][]int{{m[2], m[3]}, {m[4], m[5]}}
		if m[6] >= 0 {
			spans = append(spans, []int{m[6], m[7]})
		}
		return spans
	}
	return nil
}

func HasVersion(name string) bool {
	return versionSpans(name) != nil
}

// VersionNumbers are the major, minor and patch of the first version in name, patch 0 on a two-part one.
func VersionNumbers(name string) (v [3]int, ok bool) {
	spans := versionSpans(name)
	if spans == nil {
		return v, false
	}
	for i, s := range spans {
		n, err := strconv.Atoi(name[s[0]:s[1]])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// NextMinorVersion is the name of the next minor version: the prefix and format of name's version, without what follows it.
func NextMinorVersion(name string) (string, error) {
	bumped, err := BumpVersion(name, MinorPart, 1)
	if err != nil {
		return "", err
	}
	spans := versionSpans(bumped)
	return strings.TrimRight(bumped[:spans[len(spans)-1][1]], " "), nil
}

// BumpVersion adds delta to one part of the first version in name, zeroing the parts after it; only the digits change.
func BumpVersion(name string, part VersionPart, delta int) (string, error) {
	spans := versionSpans(name)
	if spans == nil {
		return "", ErrNoVersion
	}
	at := len(spans) - 1
	switch part {
	case MinorPart:
		at = 1
	case MajorPart:
		at = 0
	}
	values := make([]int, len(spans))
	for i, s := range spans {
		n, err := strconv.Atoi(name[s[0]:s[1]])
		if err != nil {
			return "", ErrNoVersion
		}
		values[i] = n
	}
	if values[at]+delta < 0 {
		return "", ErrVersionZero
	}
	values[at] += delta
	for i := at + 1; i < len(values); i++ {
		values[i] = 0
	}
	var b strings.Builder
	end := 0
	for i, s := range spans {
		b.WriteString(name[end:s[0]])
		b.WriteString(formatLike(name[s[0]:s[1]], values[i]))
		end = s[1]
	}
	b.WriteString(name[end:])
	return b.String(), nil
}

// formatLike keeps a zero-padded part padded ("05" + 1 = "06").
func formatLike(orig string, n int) string {
	s := strconv.Itoa(n)
	if len(orig) > 1 && orig[0] == '0' && len(s) < len(orig) {
		s = strings.Repeat("0", len(orig)-len(s)) + s
	}
	return s
}

// LowestNumber is the smallest number a name steps down to: no release is numbered 0.
const LowestNumber = 1

// Numbered is a name split around its number: the last part of its version when it has one
// ("v1.3.0 - polish"), else its last run of digits ("Sprint 3").
type Numbered struct {
	prefix, digits, suffix string
	Value                  int
}

// SplitNumber reports false for a name with no number.
func SplitNumber(name string) (Numbered, bool) {
	at := []int(nil)
	if spans := versionSpans(name); spans != nil {
		at = spans[len(spans)-1]
	} else if runs := digitRuns.FindAllStringIndex(name, -1); runs != nil {
		at = runs[len(runs)-1]
	}
	if at == nil {
		return Numbered{}, false
	}
	n, err := strconv.Atoi(name[at[0]:at[1]])
	if err != nil {
		return Numbered{}, false
	}
	return Numbered{name[:at[0]], name[at[0]:at[1]], name[at[1]:], n}, true
}

// At is the name with its number set to k, the padding kept.
func (n Numbered) At(k int) string {
	return n.prefix + formatLike(n.digits, k) + n.suffix
}

// SteppedCategoryNames step name's number up and down to the first one no category in cats
// carries, never to own (the edited category's current name, which it would keep) nor below
// LowestNumber; either is empty when there is none.
func SteppedCategoryNames(cats []Category, name, own string) (up, down string) {
	num, ok := SplitNumber(name)
	if !ok {
		return "", ""
	}
	free := func(k int) (string, bool) {
		candidate := num.At(k)
		return candidate, NormalizeName(candidate) != NormalizeName(own) && CategoryNameConflict(cats, candidate, -1) < 0
	}
	for k := num.Value + 1; up == ""; k++ {
		if c, ok := free(k); ok {
			up = c
		}
	}
	for k := num.Value - 1; k >= LowestNumber && down == ""; k-- {
		if c, ok := free(k); ok {
			down = c
		}
	}
	return up, down
}

var digitRuns = regexp.MustCompile(`\d+`)
