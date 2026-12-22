package operations

import (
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
