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
	return cat, nil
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
	return p.Categories()[idx], nil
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
	// The cascades in words, full names: "0.16.2 → 0.16.3, then 0.16.1 → 0.16.2".
	ShiftUpLabel   string `json:"shift_up_label,omitempty"`
	ShiftDownLabel string `json:"shift_down_label,omitempty"`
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
	cats := p.Categories()
	ti := domain.CategoryNameConflict(cats, name, except)
	if ti < 0 {
		return nil
	}
	others := cats
	edited := Rename{To: name}
	if except >= 0 {
		others = slices.Delete(slices.Clone(others), except, except+1)
		edited.Cat, edited.From = cats[except].ID, cats[except].Name
	}
	up, down := domain.SteppedCategoryNames(others, name, edited.From)
	shiftUp, shiftDown := cascade(others, edited, 1), cascade(others, edited, -1)
	return &Clash{
		Taken:          cats[ti].ID,
		This:           domain.UniqueCategoryName(others, name),
		Other:          domain.UniqueCategoryName(cats, cats[ti].Name),
		Up:             up,
		Down:           down,
		ShiftUp:        shiftUp,
		ShiftDown:      shiftDown,
		ShiftUpLabel:   DescribeRenames(shiftUp),
		ShiftDownLabel: DescribeRenames(shiftDown),
	}
}

// DescribeRenames reads a cascade in words with full names, the edited category's own rename last.
func DescribeRenames(rs []Rename) string {
	steps := make([]string, 0, len(rs))
	for i, r := range rs {
		step := r.From + " → " + r.To
		if r.From == "" {
			step = "add " + r.To
		}
		if i == len(rs)-1 && i > 0 {
			step = "then " + step
		}
		steps = append(steps, step)
	}
	return strings.Join(steps, ", ")
}

// ApplyRenames sets every step's name at once, so a swap lands; the project is untouched on an error.
func ApplyRenames(p *domain.Project, steps []Rename) error {
	before := Clone(*p)
	for _, r := range steps {
		i, err := RowIndex(p, r.Cat)
		if err != nil || p.Tasks[i].ParentID != "" {
			*p = before
			return domain.ErrCategoryNotFound
		}
		p.Tasks[i].Title = strings.TrimSpace(r.To)
	}
	cats := p.Categories()
	for i, c := range cats {
		if err := domain.ValidateLine(c.Name); err != nil {
			*p = before
			return err
		}
		if !c.Loose && domain.CategoryNameConflict(cats, c.Name, i) >= 0 {
			*p = before
			return domain.ErrDuplicateCategoryName
		}
	}
	now := domain.NowTimestamp()
	for _, r := range steps {
		stamp(p, r.Cat, now)
	}
	p.UpdatedAt = now
	return nil
}

// cascade moves each category holding the edited one's new name to the next number in dir, and
// the one holding that to the next, down the line; the renames come last one first so no step
// meets a name still held, the edited one's at the end. The line ends at a free number, the edited
// category's own included (a swap). Nil when the name has no number or a step goes below LowestNumber.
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
	before := Clone(*p)
	for range max(delta, -delta) {
		if err := ShiftCategories(p, []string{categoryID}, sign(delta)); err != nil {
			*p = before
			return p.Categories()[idx], ErrNoChange
		}
	}
	at, _ := p.FindCategoryByID(categoryID)
	return p.Categories()[at], nil
}

// ShiftCategories moves the run of categories ids cover one category in dir. It never takes an
// unpinned category into the pinned run.
func ShiftCategories(p *domain.Project, ids []string, dir int) error {
	cats := p.Categories()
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
		domain.SwapRanges(p.Tasks, cats[lo].Index, cats[hi].Index, domain.BlockEnd(p.Tasks, cats[hi].Index))
	default:
		domain.SwapRanges(p.Tasks, cats[lo-1].Index, cats[lo].Index, domain.BlockEnd(p.Tasks, cats[hi-1].Index))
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
	cat := p.Categories()[ci]
	if cat.Pinned == pinned {
		return cat, ErrNoChange
	}
	now := domain.NowTimestamp()
	p.Tasks[cat.Index].Pinned = pinned
	p.Tasks[cat.Index].UpdatedAt = now
	p.UpdatedAt = now
	p.SettlePinned()
	ci, _ = p.FindCategoryByID(categoryID)
	return p.Categories()[ci], nil
}

// PlaceCategory moves the category above before; a before that is empty or gone lands it last.
// It stays in its pinned or unpinned run, at the run's edge nearest before.
func PlaceCategory(p *domain.Project, categoryID, before string) (domain.Category, error) {
	ci, err := p.FindCategoryByID(categoryID)
	if err != nil {
		return domain.Category{}, err
	}
	cats := p.Categories()
	cat := cats[ci]
	if before == categoryID {
		return cat, ErrNoChange
	}
	block := slices.Clone(p.Tasks[cat.Index : cat.Index+1+len(cat.Tasks)])
	rest := slices.Delete(slices.Clone(p.Tasks), cat.Index, cat.Index+len(block))
	at := len(rest)
	if bi := slices.IndexFunc(rest, func(t domain.Task) bool { return t.ID == before && t.ParentID == "" }); before != "" && bi >= 0 {
		at = bi
	}
	p.Tasks = domain.SettlePinned(slices.Insert(rest, at, block...))
	p.UpdatedAt = domain.NowTimestamp()
	return cat, nil
}

// ReverseOp is the category.reverse op that flips p's categories: the pinned run and the unpinned
// run each reversed, carrying the order they end in.
func ReverseOp(p *domain.Project) Op {
	flipped := Clone(*p)
	flipped.ReverseCategories()
	return Op{Action: "category.reverse", IDs: categoryIDs(flipped.Categories())}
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
	cats := p.Categories()
	order := make([]int, len(cats))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		ra, okA := rank[cats[a].ID]
		rb, okB := rank[cats[b].ID]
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
	rows := make([]domain.Task, 0, len(p.Tasks))
	for _, i := range order {
		rows = append(rows, p.Tasks[cats[i].Index:cats[i].Index+1+len(cats[i].Tasks)]...)
	}
	rows = domain.SettlePinned(rows)
	if slices.EqualFunc(rows, p.Tasks, func(a, b domain.Task) bool { return a.ID == b.ID }) {
		return ErrNoChange
	}
	p.Tasks = rows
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
