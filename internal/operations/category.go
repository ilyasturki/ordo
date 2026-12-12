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

// Rename is one step of a proposal: the category Cat from From to To. An empty Cat is the edited
// category itself: the new one of a category.add.
type Rename struct {
	Cat  string `json:"cat,omitempty"`
	From string `json:"from,omitempty"`
	To   string `json:"to"`
}

// Clash is a category.add or category.rename refused for a name another category holds, with the
// names that would free it: This for the edited category, Other for the one holding it, Taken.
type Clash struct {
	Taken string `json:"taken"`
	This  string `json:"this"`
	Other string `json:"other"`
	// The name's number stepped to the nearest free one, for the edited category.
	Up   string `json:"up,omitempty"`
	Down string `json:"down,omitempty"`
	// Each a cascade of renames to apply in order, the edited category's last: the others move up
	// or down a number until a free one, and the edited one takes the name.
	ShiftUp   []Rename `json:"shift_up,omitempty"`
	ShiftDown []Rename `json:"shift_down,omitempty"`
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
	edited := Rename{To: name}
	if except >= 0 {
		others = slices.Delete(slices.Clone(others), except, except+1)
		edited.Cat, edited.From = p.Categories[except].ID, p.Categories[except].Name
	}
	up, down := domain.SteppedCategoryNames(others, name, edited.From)
	return &Clash{
		Taken:     p.Categories[ti].ID,
		This:      domain.UniqueCategoryName(others, name),
		Other:     domain.UniqueCategoryName(p.Categories, p.Categories[ti].Name),
		Up:        up,
		Down:      down,
		ShiftUp:   cascade(others, edited, 1),
		ShiftDown: cascade(others, edited, -1),
	}
}

// cascade moves each category holding the edited one's new name to the next number in dir, and
// the one holding that to the next, down the line; the renames come last one first so no step
// meets a name still held, the edited one's at the end. Nil when the name has no number, a step
// goes below LowestNumber, or the line reaches the edited category's own name: that would be a swap.
func cascade(others []domain.Category, edited Rename, dir int) []Rename {
	num, ok := domain.SplitNumber(edited.To)
	if !ok {
		return nil
	}
	var chain []Rename
	name, k := edited.To, num.Value
	for {
		held := domain.CategoryNameConflict(others, name, -1)
		if held < 0 {
			break
		}
		k += dir
		if k < domain.LowestNumber {
			return nil
		}
		own, _ := domain.SplitNumber(others[held].Name)
		to := own.At(k)
		if edited.From != "" && domain.NormalizeName(to) == domain.NormalizeName(edited.From) {
			return nil
		}
		chain = append(chain, Rename{Cat: others[held].ID, From: others[held].Name, To: to})
		name = to
	}
	slices.Reverse(chain)
	return append(chain, edited)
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

// ReverseOp is the category.reverse op that flips p's categories: the pinned run and the unpinned
// run each reversed, carrying the order they end in.
func ReverseOp(p *domain.Project) Op {
	flipped := Clone(*p)
	flipped.ReverseCategories()
	return Op{Action: "category.reverse", IDs: categoryIDs(flipped.Categories)}
}

func categoryIDs(cats []domain.Category) []string {
	ids := make([]string, len(cats))
	for i, c := range cats {
		ids[i] = c.ID
	}
	return ids
}

// OrderCategories puts the categories ids name first, in that order; a category ids leaves out
// follows in its place order, an unknown ID is skipped, and pinned ones stay ahead.
func OrderCategories(p *domain.Project, ids []string) error {
	rank := make(map[string]int, len(ids))
	for _, id := range ids {
		if _, seen := rank[id]; !seen {
			rank[id] = len(rank)
		}
	}
	cats := slices.Clone(p.Categories)
	slices.SortStableFunc(cats, func(a, b domain.Category) int {
		ra, okA := rank[a.ID]
		rb, okB := rank[b.ID]
		switch {
		case okA && okB:
			return ra - rb
		case okA:
			return -1
		case okB:
			return 1
		}
		return 0
	})
	domain.SettlePinned(cats)
	if slices.EqualFunc(cats, p.Categories, func(a, b domain.Category) bool { return a.ID == b.ID }) {
		return ErrNoChange
	}
	p.Categories = cats
	p.UpdatedAt = domain.NowTimestamp()
	return nil
}

// DeleteCategory removes the identified category and every row it held.
func DeleteCategory(p *domain.Project, categoryID string) error {
	idx, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return err
	}
	return p.RemoveCategory(idx)
}
