package markdown

// Units maps between rune offsets and UTF-16 code unit indices, which Kotlin and JS count in.
type Units struct {
	// u16[i] is the UTF-16 index of rune i; nil when every rune is one unit.
	u16 []int
	n   int
}

func NewUnits(text string) Units {
	rs := []rune(text)
	wide := false
	for _, r := range rs {
		if r > 0xFFFF {
			wide = true
			break
		}
	}
	if !wide {
		return Units{n: len(rs)}
	}
	u16 := make([]int, len(rs)+1)
	at := 0
	for i, r := range rs {
		u16[i] = at
		at++
		if r > 0xFFFF {
			at++
		}
	}
	u16[len(rs)] = at
	return Units{u16: u16, n: len(rs)}
}

func (u Units) ToUTF16(rune int) int {
	if u.u16 == nil {
		return rune
	}
	return u.u16[max(0, min(rune, u.n))]
}

// ToRune lands a index inside a surrogate pair on the rune that holds it.
func (u Units) ToRune(unit int) int {
	if u.u16 == nil {
		return max(0, min(unit, u.n))
	}
	lo, hi := 0, u.n
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if u.u16[mid] <= unit {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// InUTF16 rewrites every offset of the doc from rune offsets to UTF-16 indices.
func (d *Doc) InUTF16(u Units) {
	if u.u16 == nil {
		return
	}
	conv := func(rs []Range) {
		for i := range rs {
			rs[i] = Range{u.ToUTF16(rs[i][0]), u.ToUTF16(rs[i][1])}
		}
	}
	for i := range d.Lines {
		l := &d.Lines[i]
		l.Start, l.End = u.ToUTF16(l.Start), u.ToUTF16(l.End)
		conv(l.Marks)
		for j := range l.Spans {
			s := &l.Spans[j]
			s.Start, s.End = u.ToUTF16(s.Start), u.ToUTF16(s.End)
			conv(s.Marks)
		}
	}
}

// InUTF16 rewrites the spans of r, whose offsets count runes of r.Text.
func (r *Rendered) InUTF16() {
	u := NewUnits(r.Text)
	for i := range r.Spans {
		r.Spans[i].Start, r.Spans[i].End = u.ToUTF16(r.Spans[i].Start), u.ToUTF16(r.Spans[i].End)
	}
}
