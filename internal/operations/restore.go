package operations

import (
	"slices"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

var (
	errBadRows       = refuse("Can't restore those rows")
	errBadCategories = refuse("Can't restore that top-level note")
)

// restoreRows puts back rows a delete removed, as they were. A row the project holds again stays
// where it is, and the rows it held go back last under it.
func restoreRows(p *domain.Project, op Op) (Outcome, error) {
	if err := checkRows(op.Rows); err != nil {
		return Outcome{}, err
	}
	missing := make(map[string]bool, len(op.Rows))
	for _, t := range op.Rows {
		if _, err := RowIndex(p, t.ID); err != nil {
			missing[t.ID] = true
		}
	}
	if len(missing) == 0 {
		return Outcome{}, ErrNoChange
	}
	var blocks [][]domain.Task
	at := make(map[string]int)
	for i, t := range op.Rows {
		if !missing[t.ID] {
			continue
		}
		t.TagColor = domain.CanonicalTagColor(t.TagColor)
		t.Priority = domain.CanonicalPriority(t.Priority)
		b, joins := at[t.ParentID]
		if i == 0 || !joins {
			b = len(blocks)
			blocks = append(blocks, nil)
		}
		at[t.ID] = b
		blocks[b] = append(blocks[b], t)
	}
	first := ""
	for _, rows := range blocks {
		cat, parent, before := op.Cat, op.Parent, op.Before
		if rows[0].ID != op.Rows[0].ID {
			cat, parent, before = "", rows[0].ParentID, ""
		}
		scope, under, ok := resolveParent(p, cat, parent)
		if !ok && rows[0].ID != op.Rows[0].ID {
			return Outcome{}, errBadRows
		}
		head, lo, hi, err := scopeRange(p, scope)
		if err != nil {
			return Outcome{}, err
		}
		if head >= 0 && !p.Tasks[head].Nests() {
			return Outcome{}, errBadRows
		}
		c := p.Tasks[lo:hi]
		index := len(c)
		pi := slices.IndexFunc(c, func(t domain.Task) bool { return t.ID == under })
		if under == "" || pi < 0 || !c[pi].Nests() || !rows[0].Nests() {
			under, pi = scope, -1
		} else {
			index = domain.BlockEnd(c, pi)
		}
		if bi := slices.IndexFunc(c, func(t domain.Task) bool { return t.ID == before }); before != "" && bi >= 0 {
			index = bi
		}
		if under != scope && slices.ContainsFunc(rows, func(t domain.Task) bool { return t.IsSeparator() && t.ParentID == rows[0].ID }) {
			return Outcome{}, errBadRows
		}
		rows[0].ParentID = under
		slot := domain.SiblingSlot(c, pi, index)
		p.Tasks = slices.Insert(p.Tasks, lo+slot, rows...)
		if scope == "" {
			p.SettlePinned()
		}
		stamp(p, scope, domain.NowTimestamp())
		if first == "" {
			first = rows[0].ID
		}
	}
	p.UpdatedAt = domain.NowTimestamp()
	return Outcome{Msg: plural(len(missing), "1 row restored", "%d rows restored"), Row: first}, nil
}

// checkRows takes the rows of a restore as untrusted, like an imported file: each one well formed,
// and every row after the first under one that comes before it, in file order.
func checkRows(rows []domain.Task) error {
	if len(rows) == 0 {
		return ErrNoChange
	}
	if err := domain.ValidateProjectText(domain.Project{Tasks: rows}); err != nil {
		return err
	}
	seen := make(map[string]bool, len(rows))
	for i, t := range rows {
		if domain.ValidateID(t.ID) != nil || seen[t.ID] {
			return errBadRows
		}
		if i > 0 && (!seen[t.ParentID] || (!t.Nests() && t.ParentID != rows[0].ID)) {
			return errBadRows
		}
		seen[t.ID] = true
		if err := checkRow(t); err != nil {
			return err
		}
	}
	if len(rows) > 1 && !rows[0].Nests() {
		return errBadRows
	}
	settled := slices.Clone(rows)
	settled[0].ParentID = ""
	for i, t := range domain.NormalizeRows(settled) {
		if t.ID != rows[i].ID {
			return errBadRows
		}
	}
	return nil
}

// restoreCategories puts back a category a delete removed, with its rows, as they were: above
// op.Before when that category is still there, else last. A category or a row the project holds
// again stays where it is.
func restoreCategories(p *domain.Project, op Op) (Outcome, error) {
	if err := checkCategories(op.Cats); err != nil {
		return Outcome{}, err
	}
	c := op.Cats[0]
	if _, err := RowIndex(p, c.ID); err == nil {
		return Outcome{}, ErrNoChange
	}
	c.Tasks = slices.DeleteFunc(slices.Clone(c.Tasks), func(t domain.Task) bool {
		_, err := RowIndex(p, t.ID)
		return err == nil
	})
	kept := make(map[string]bool, len(c.Tasks))
	for _, t := range c.Tasks {
		kept[t.ID] = true
	}
	for i := range c.Tasks {
		if !kept[c.Tasks[i].ParentID] {
			c.Tasks[i].ParentID = ""
		}
	}
	holder := domain.Project{Tasks: domain.Rows([]domain.Category{c})}
	domain.NormalizeNesting(&holder)
	domain.NormalizeTags(&holder)
	if domain.CategoryNameConflict(p.Categories(), c.Name, -1) >= 0 {
		return Outcome{}, domain.ErrDuplicateCategoryName
	}
	at := len(p.Tasks)
	if bi, err := p.FindCategoryByID(op.Before); err == nil {
		at = p.Categories()[bi].Index
	}
	p.Tasks = slices.Insert(p.Tasks, at, holder.Tasks...)
	p.SettlePinned()
	p.UpdatedAt = domain.NowTimestamp()
	return Outcome{Msg: "Restored " + quote(c.Name), Row: c.ID}, nil
}

// checkCategories takes the category of a restore as untrusted, like an imported file.
func checkCategories(cats []domain.Category) error {
	if len(cats) == 0 {
		return ErrNoChange
	}
	if len(cats) > 1 || cats[0].LegacyParentID != "" {
		return ErrSubCategories
	}
	if err := domain.ValidateProjectText(domain.Project{LegacyCategories: cats}); err != nil {
		return err
	}
	c := cats[0]
	if domain.ValidateID(c.ID) != nil {
		return errBadCategories
	}
	if strings.TrimSpace(c.Name) == "" {
		return ErrNameRequired
	}
	seenRows := make(map[string]bool)
	for _, t := range c.Tasks {
		if domain.ValidateID(t.ID) != nil || seenRows[t.ID] {
			return errBadCategories
		}
		seenRows[t.ID] = true
		if err := checkRow(t); err != nil {
			return err
		}
	}
	return nil
}

func checkRow(t domain.Task) error {
	switch {
	case !t.IsTask() && !t.IsSeparator() && !t.IsNote():
		return ErrInvalidKind
	case !t.IsSeparator() && strings.TrimSpace(t.Title) == "":
		return ErrTitleRequired
	}
	if t.Status != "" || t.IsTask() {
		if err := domain.ValidateStatus(t.Status); err != nil {
			return err
		}
	}
	if err := domain.ValidatePriority(t.Priority); err != nil {
		return err
	}
	return domain.ValidateTagColor(t.TagColor)
}
