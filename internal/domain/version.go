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

// SteppedCategoryNames step a name's trailing number up and down to the first one no category
// under parentID in cats carries; down stops at 0, and either is empty when there is none.
func SteppedCategoryNames(cats []Category, parentID, name string) (up, down string) {
	digits := trailingNumber.FindString(name)
	if digits == "" {
		return "", ""
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return "", ""
	}
	stem := name[:len(name)-len(digits)]
	free := func(k int) (string, bool) {
		candidate := stem + formatLike(digits, k)
		return candidate, CategoryNameConflict(cats, parentID, candidate, -1) < 0
	}
	for k := n + 1; up == ""; k++ {
		if c, ok := free(k); ok {
			up = c
		}
	}
	for k := n - 1; k >= 0 && down == ""; k-- {
		if c, ok := free(k); ok {
			down = c
		}
	}
	return up, down
}

var trailingNumber = regexp.MustCompile(`\d+$`)
