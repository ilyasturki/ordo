package operations

import (
	"slices"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

// CreateCategory fails with ErrNameRequired or the domain's ErrDuplicateCategoryName.
func CreateCategory(p *domain.Project, name string) (domain.Category, error) {
	return createCategory(p, "", name)
}

func createCategory(p *domain.Project, id, name string) (domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, ErrNameRequired
	}
	if err := domain.ValidateLine(name); err != nil {
		return domain.Category{}, err
	}
	cat, err := p.AddCategoryWithID(id, name)
	if err != nil {
		return domain.Category{}, err
	}
	return *cat, nil
}

// RenameCategory renames the category identified by categoryID to name
// (trimmed). Returns ErrNameRequired, domain.ErrCategoryNotFound, or
// domain.ErrDuplicateCategoryName.
func RenameCategory(p *domain.Project, categoryID, name string) (domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Category{}, ErrNameRequired
	}
	if err := domain.ValidateLine(name); err != nil {
		return domain.Category{}, err
	}
	idx, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	if err := p.RenameCategory(idx, name); err != nil {
		return domain.Category{}, err
	}
	return p.Categories[idx], nil
}

// Clash is a category.add or category.rename refused for a name another category holds, with the
// names that would free it: This for the edited category, Other for the one holding it, Taken.
type Clash struct {
	Taken string `json:"taken"`
	This  string `json:"this"`
	Other string `json:"other"`
	// The name's trailing number stepped to the nearest free one, for the edited category.
	Up   string `json:"up,omitempty"`
	Down string `json:"down,omitempty"`
}

// CategoryClash is op's clash on p, nil when op names a free name or is no add or rename.
func CategoryClash(p *domain.Project, op Op) *Clash {
	name := strings.TrimSpace(op.Title)
	except := -1
	switch op.Action {
	case "category.add":
	case "category.rename":
		ci, err := p.FindCategoryByID(op.Cat)
		if err != nil {
			return nil
		}
		except = ci
	default:
		return nil
	}
	ti := domain.CategoryNameConflict(p.Categories, name, except)
	if ti < 0 {
		return nil
	}
	others := p.Categories
	if except >= 0 {
		others = slices.Delete(slices.Clone(others), except, except+1)
	}
	up, down := domain.SteppedCategoryNames(others, name)
	return &Clash{
		Taken: p.Categories[ti].ID,
		This:  domain.UniqueCategoryName(others, name),
		Other: domain.UniqueCategoryName(p.Categories, p.Categories[ti].Name),
		Up:    up,
		Down:  down,
	}
}

// MoveCategory moves by delta steps of ShiftCategories; a step it refuses returns ErrNoChange.
func MoveCategory(p *domain.Project, categoryID string, delta int) (domain.Category, error) {
	idx, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	before, stamp := Clone(*p).Categories, p.UpdatedAt
	for range max(delta, -delta) {
		if err := ShiftCategories(p, []string{categoryID}, sign(delta)); err != nil {
			p.Categories, p.UpdatedAt = before, stamp
			return p.Categories[idx], ErrNoChange
		}
	}
	at, _ := p.FindCategoryByID(categoryID)
	return p.Categories[at], nil
}

// ShiftCategories moves the run of categories ids cover one category in dir. It never takes an
// unpinned category into the pinned run.
func ShiftCategories(p *domain.Project, ids []string, dir int) error {
	cats := p.Categories
	lo, hi := len(cats), 0
	for _, id := range ids {
		i, err := p.FindCategoryByID(id)
		if err != nil {
			return err
		}
		lo, hi = min(lo, i), max(hi, i+1)
	}
	if hi-lo != len(ids) {
		return refuse("Can't: selection isn't contiguous")
	}
	var pinned, unpinned bool
	for _, c := range cats[lo:hi] {
		pinned, unpinned = pinned || c.Pinned, unpinned || !c.Pinned
	}
	switch {
	case dir > 0 && hi >= len(cats), dir < 0 && lo == 0:
		return EdgeRefusal(dir, false)
	case dir > 0 && pinned && !cats[hi].Pinned:
		return refuse("Already at the bottom of the pinned ones")
	case dir < 0 && unpinned && cats[lo-1].Pinned:
		return refuse("Already at the top of the unpinned ones")
	case dir > 0:
		domain.SwapRanges(cats, lo, hi, hi+1)
	default:
		domain.SwapRanges(cats, lo-1, lo, hi)
	}
	p.UpdatedAt = domain.NowTimestamp()
	return nil
}

// PinCategory pins or unpins the category: pinned, it ends the pinned run; unpinned, it starts the rest.
func PinCategory(p *domain.Project, categoryID string, pinned bool) (domain.Category, error) {
	ci, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	if p.Categories[ci].Pinned == pinned {
		return p.Categories[ci], ErrNoChange
	}
	now := domain.NowTimestamp()
	p.Categories[ci].Pinned = pinned
	p.Categories[ci].UpdatedAt = now
	p.UpdatedAt = now
	domain.SettlePinned(p.Categories)
	ci, _ = p.FindCategoryByID(categoryID)
	return p.Categories[ci], nil
}

// PlaceCategory moves the category above before; a before that is empty or gone lands it last.
// It stays in its pinned or unpinned run, at the run's edge nearest before.
func PlaceCategory(p *domain.Project, categoryID, before string) (domain.Category, error) {
	ci, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	if before == categoryID {
		return p.Categories[ci], ErrNoChange
	}
	cat := p.Categories[ci]
	cats := slices.Delete(slices.Clone(p.Categories), ci, ci+1)
	at := len(cats)
	if bi := slices.IndexFunc(cats, func(c domain.Category) bool { return c.ID == before }); before != "" && bi >= 0 {
		at = bi
	}
	p.Categories = slices.Insert(cats, at, cat)
	domain.SettlePinned(p.Categories)
	p.UpdatedAt = domain.NowTimestamp()
	return cat, nil
}

// DeleteCategory removes the identified category and every row it held.
func DeleteCategory(p *domain.Project, categoryID string) error {
	idx, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return err
	}
	return p.RemoveCategory(idx)
}
