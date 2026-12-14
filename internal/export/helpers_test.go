package export

import (
	"strconv"

	"github.com/ilyasturki/ordo/internal/domain"
)

// rows is domain.Rows for fixtures that leave a category's ID blank.
func rows(cats []domain.Category) []domain.Task {
	for i := range cats {
		if cats[i].ID == "" {
			cats[i].ID = "cat" + strconv.Itoa(i)
		}
	}
	return domain.Rows(cats)
}
