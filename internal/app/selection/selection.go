package selection

type FocusKind int

const (
	FocusProject FocusKind = iota
	FocusTask
	FocusDescription
	// FocusSeparator is a separator or a note row, top-level or not. It shares the
	// addressing of a task but gates out task-only actions (status, priority, tag…).
	FocusSeparator
	// FocusHidden is a top-level row's "N hidden by the filter" row: Row and ID are the top-level row's.
	FocusHidden
)

type Position struct {
	Kind FocusKind
	// Row is the place of the row in the project's rows, -1 on the project row.
	Row int
	// ID is the row's ID, stable across rebuilds; "" on the project row.
	ID string
}

type Manager struct {
	positions []Position
	selected  int
}

func NewManager(positions []Position, initialSelection int) *Manager {
	m := &Manager{
		positions: positions,
		selected:  initialSelection,
	}
	m.clamp()
	return m
}

func (m *Manager) Positions() []Position {
	return m.positions
}

func (m *Manager) Selected() int {
	return m.selected
}

func (m *Manager) SetSelected(index int) {
	m.selected = index
	m.clamp()
}

func (m *Manager) SetPositions(positions []Position) {
	m.positions = positions
	m.clamp()
}

func (m *Manager) Count() int {
	return len(m.positions)
}

func (m *Manager) IsEmpty() bool {
	return len(m.positions) == 0
}

func (m *Manager) SelectedPosition() (Position, bool) {
	if m.selected < 0 || m.selected >= len(m.positions) {
		return Position{}, false
	}
	return m.positions[m.selected], true
}

func (m *Manager) MoveBy(delta int) bool {
	if len(m.positions) == 0 {
		return false
	}
	prev := m.selected
	m.selected += delta
	m.clamp()
	return m.selected != prev
}

func (m *Manager) MoveTo(index int) bool {
	if len(m.positions) == 0 {
		return false
	}
	prev := m.selected
	m.selected = index
	m.clamp()
	return m.selected != prev
}

func (m *Manager) JumpToFirst() bool {
	if len(m.positions) == 0 {
		return false
	}
	prev := m.selected
	m.selected = 0
	return m.selected != prev
}

func (m *Manager) JumpToLast() bool {
	if len(m.positions) == 0 {
		return false
	}
	prev := m.selected
	m.selected = len(m.positions) - 1
	return m.selected != prev
}

func (m *Manager) FindPositionIndex(predicate func(Position) bool) int {
	for i, pos := range m.positions {
		if predicate(pos) {
			return i
		}
	}
	return -1
}

func (m *Manager) SelectByPredicate(predicate func(Position) bool) bool {
	idx := m.FindPositionIndex(predicate)
	if idx >= 0 {
		m.selected = idx
		return true
	}
	return false
}

func (m *Manager) clamp() {
	if len(m.positions) == 0 {
		m.selected = -1
		return
	}
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= len(m.positions) {
		m.selected = len(m.positions) - 1
	}
}
