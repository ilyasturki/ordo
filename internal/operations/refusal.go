package operations

import (
	"errors"
	"fmt"

	"github.com/ilyasturki/ordo/internal/domain"
)

// ErrSubCategories refuses what an app older than the row tree still asks of a sub-category.
var ErrSubCategories = refuse("Sub-categories are gone: nest rows under a note instead")

var errNestUnderItself = refuse("Can't nest a row under itself")

// Refusal is a request the rules turn down; its message is written for the user.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

// NestRefusal phrases a nesting error from domain.
func NestRefusal(err error) error {
	switch {
	case errors.Is(err, domain.ErrNothingToNest):
		return refuse("Nothing above to nest under")
	case errors.Is(err, domain.ErrSeparatorNest):
		return refuse("A separator doesn't nest")
	case errors.Is(err, domain.ErrNotNested):
		return refuse("Already at the top level")
	case errors.Is(err, domain.ErrMixedLevels):
		return refuse("Can't: the selection mixes levels")
	}
	return err
}

func EdgeRefusal(dir int, nested bool) error {
	switch {
	case dir > 0 && nested:
		return refuse("Already at the bottom of its parent")
	case dir > 0:
		return refuse("Already at the bottom")
	case nested:
		return refuse("Already at the top of its parent")
	}
	return refuse("Already at the top")
}

func NoNoteRefusal(dir int) error {
	if dir > 0 {
		return refuse("No top-level note below")
	}
	return refuse("No top-level note above")
}
