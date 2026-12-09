package diagram

import "minidraw/internal/cells"

// A label is kept as it was typed and laid out afresh every time its box is
// drawn: broken into rows no wider than the inside of the box, each row
// placed, and what there is no room for left out. This file does that, and
// answers the questions an editor has about the result: which cell a
// character of the label is in, and what is not showing.

// ellipsis marks the place where a label is cut.
const ellipsis = '…'

// LabelRow is one row of a label laid out in its box.
type LabelRow struct {
	// Start and End bound the characters of the label on the row, counted in
	// runes: [Start, End). A character can be several runes (a letter and
	// its accent) and take two cells; see package cells. The spaces a row was broken at, and the new line
	// that ends it, come after End and are on no row.
	Start, End int
	// X is the canvas column of the row's first character.
	X int
}

// LabelLayout is a label as it is laid out in its box.
type LabelLayout struct {
	// Rows is every row the label makes, whether or not the box has room to
	// show it. A box with no inside has none.
	Rows []LabelRow
	// Top is the first row shown and Shown how many are, on the canvas rows
	// from Y down.
	Top, Shown, Y int
	// Height is how many rows the box has room for.
	Height int

	label []rune
	// left and right are the first and last columns the label may use.
	left, right int
	inside      bool
	origin      Point
}

// PlacedText is one line of text and the cell its first character goes in.
type PlacedText struct {
	At   Point
	Text string
}

// wrap breaks text into rows of at most width cells. A row ends at a new
// line, or at the last space that leaves it narrow enough; a word wider
// than a whole row is broken where the row is full. A character is never
// split, so one that is wider than a whole row has a row to itself, which
// is then wider than width.
func wrap(text []rune, width int) []LabelRow {
	var rows []LabelRow
	row := func(start, end int) {
		for end > start && text[end-1] == ' ' {
			end--
		}
		rows = append(rows, LabelRow{Start: start, End: end})
	}
	// The characters of one typed line: where each starts, how many cells
	// come before it on the line, and whether it is a space to break at.
	var starts, before []int
	var space []bool
	start := 0
	for start <= len(text) {
		starts, before, space = starts[:0], before[:0], space[:0]
		end, cellsBefore := start, 0
		for end < len(text) && text[end] != '\n' {
			n, w := cells.Next(text[end:])
			starts, before = append(starts, end), append(before, cellsBefore)
			space = append(space, n == 1 && text[end] == ' ')
			end, cellsBefore = end+n, cellsBefore+w
		}
		count := len(starts)
		starts, before = append(starts, end), append(before, cellsBefore)

		i := 0
		for i >= 0 && before[count]-before[i] > width {
			at := -1
			for j := count - 1; j > i; j-- {
				if space[j] && before[j]-before[i] <= width {
					at = j
					break
				}
			}
			for at > i && space[at-1] {
				at--
			}
			if at <= i {
				// No space to break at, or nothing but spaces before it.
				to := i + 1
				for to < count && before[to+1]-before[i] <= width {
					to++
				}
				row(starts[i], starts[to])
				i = to
				continue
			}
			row(starts[i], starts[at])
			for i = at; i < count && space[i]; i++ {
			}
			if i == count {
				// Only spaces were left over; they make no row of their own.
				i = -1
			}
		}
		if i >= 0 {
			row(starts[i], end)
		}
		start = end + 1
	}
	return rows
}

// width is how many cells the characters on the row take.
func (l LabelLayout) width(row LabelRow) int {
	return cells.Width(l.label[row.Start:row.End])
}

// tooWide reports whether the row cannot be shown: it is a single character
// two cells wide in a box with one cell to a row.
func (l LabelLayout) tooWide(row LabelRow) bool {
	return l.width(row) > l.right-l.left+1
}

// unshown counts the rows that cannot be shown however many rows the box
// has.
func (l LabelLayout) unshown() int {
	n := 0
	for _, row := range l.Rows {
		if l.tooWide(row) {
			n++
		}
	}
	return n
}

// LabelLayout lays the label out in the box. A box on its own has it centred
// both ways (titleRows 0). A box with other boxes inside it has it as a
// title in the top left corner, in the first row under the top edge, on at
// most titleRows rows; see TitleRows.
//
// A label with more rows than there is room for is cut, and the cut is
// marked with "…". top is the first row to show, for scrolling through such
// a label while it is edited; it is brought into range, and the result says
// what it became. The label itself is never changed, so a larger box shows
// it in full again.
func (b *Box) LabelLayout(titleRows, top int) LabelLayout {
	in := b.Interior()
	l := LabelLayout{label: []rune(b.Label), origin: Point{X: b.Rect.X, Y: b.Rect.Y}}
	if in.Empty() {
		return l
	}
	l.inside = true
	l.left, l.right, l.Height = in.X, in.Right(), in.H
	l.Rows = wrap(l.label, in.W)
	if titleRows > 0 {
		l.Height = min(titleRows, in.H)
		// A title starts one cell in from the edge, level with boxes drawn a
		// cell inside, unless that cell saves it a row.
		if in.W > 1 {
			inset := l
			inset.Rows, inset.left = wrap(l.label, in.W-1), in.X+1
			if len(inset.Rows) <= len(l.Rows) && inset.unshown() <= l.unshown() {
				l = inset
			}
		}
	}
	l.Top = max(min(top, len(l.Rows)-l.Height), 0)
	l.Shown = min(l.Height, len(l.Rows)-l.Top)
	l.Y = in.Y
	if titleRows == 0 {
		l.Y += (in.H - l.Shown) / 2
	}
	for i := range l.Rows {
		r := &l.Rows[i]
		r.X = l.left
		if titleRows == 0 {
			r.X += max(in.W-l.width(*r), 0) / 2
		}
	}
	return l
}

// Placed returns the rows that show, as they are drawn. Where rows above or
// below them are left out, the first or last one carries a "…": next to
// its text if the row has a cell to spare, and in place of its first or
// last character if not. A character too wide for the box is where the
// label is cut as well: it shows as "…", and nothing after it is drawn.
func (l LabelLayout) Placed() []PlacedText { return l.placed(ellipsis) }

// placed is Placed with another character than "…" to mark a cut.
func (l LabelLayout) placed(ellipsis rune) []PlacedText {
	out := make([]PlacedText, 0, l.Shown)
	for i := l.Top; i < l.Top+l.Shown; i++ {
		row := l.Rows[i]
		x := row.X
		rs := append([]rune(nil), l.label[row.Start:row.End]...)
		tooWide := l.tooWide(row)
		if tooWide {
			rs = []rune{ellipsis}
		}
		if i == l.Top && l.Top > 0 {
			switch {
			case x > l.left:
				x--
				rs = append([]rune{ellipsis}, rs...)
			case len(rs) > 0:
				// The "…" goes in the last cell of the character it stands
				// for, so that the rest of the row stays where it is.
				n, w := cells.Next(rs)
				x += w - 1
				rs = append([]rune{ellipsis}, rs[n:]...)
			default:
				rs = []rune{ellipsis}
			}
		}
		if !tooWide && i == l.Top+l.Shown-1 && l.cutBelow() {
			if x+cells.Width(rs) <= l.right {
				rs = append(rs, ellipsis)
			} else {
				rs = append(rs[:cells.Before(rs, len(rs))], ellipsis)
			}
		}
		out = append(out, PlacedText{At: Point{X: x, Y: l.Y + i - l.Top}, Text: string(rs)})
		if tooWide {
			break
		}
	}
	return out
}

// cutBelow reports whether anything is left out below the rows that show.
// Empty rows are not missed.
func (l LabelLayout) cutBelow() bool {
	for _, row := range l.Rows[l.Top+l.Shown:] {
		if row.End > row.Start {
			return true
		}
	}
	return false
}

// spareAfter reports whether the row has a free cell after its text.
func (l LabelLayout) spareAfter(row LabelRow) bool {
	return row.X+l.width(row) <= l.right
}

// Cut returns the end of the label that does not show because the box has
// no room for it: everything from the first "…" on. It is empty when the
// label shows to its end.
func (l LabelLayout) Cut() string {
	if !l.inside || l.Shown == 0 {
		return string(l.label)
	}
	for _, row := range l.Rows[l.Top : l.Top+l.Shown] {
		if l.tooWide(row) {
			return string(l.label[row.Start:])
		}
	}
	if !l.cutBelow() {
		return ""
	}
	last := l.Top + l.Shown - 1
	if l.spareAfter(l.Rows[last]) {
		return string(l.label[l.Rows[last+1].Start:])
	}
	return string(l.label[cells.Before(l.label, l.Rows[last].End):])
}

// RowOf returns the row that the character at pos is on, where pos counts
// runes from the start of the label and may be one past its end. The spaces
// and the new line after a row count as on it.
func (l LabelLayout) RowOf(pos int) int {
	row := 0
	for i, r := range l.Rows {
		if r.Start <= pos {
			row = i
		}
	}
	return row
}

// Cell returns the canvas cell of the character at pos, the first of its
// cells if it has two, for showing a cursor there while the label is edited. It is kept inside the box: past the end
// of a full row it is the row's last cell, and on a row that does not show
// it is the nearest row that does.
func (l LabelLayout) Cell(pos int) Point { return l.CellOnRow(l.RowOf(pos), pos) }

// CellOnRow is Cell for a position that is taken to be on row i. Where a
// row was broken with no space to break at, as rows of Chinese or Japanese
// are, the position at the break is both the end of one row and the start
// of the next, and Cell gives the start of the next.
func (l LabelLayout) CellOnRow(i, pos int) Point {
	if !l.inside || len(l.Rows) == 0 {
		return l.origin
	}
	row := l.Rows[i]
	shown := min(max(i, l.Top), l.Top+max(l.Shown, 1)-1)
	return Point{
		X: min(max(row.X+cells.Width(l.label[row.Start:max(min(pos, len(l.label)), row.Start)]), l.left), l.right),
		Y: l.Y + shown - l.Top,
	}
}

// TitleRows returns how many rows b has for its label as a title: the rows
// between its top edge and the first of the boxes wholly inside it, and one
// even if a box sits right under the edge. It is 0 if no box is inside, and
// the label is then centred instead.
func TitleRows(b *Box, boxes []*Box) int {
	in := b.Interior()
	rows := 0
	for _, o := range boxes {
		if in.ContainsRect(o.Rect) {
			if free := max(o.Rect.Y-in.Y, 1); rows == 0 || free < rows {
				rows = free
			}
		}
	}
	return rows
}

// LabelLayout lays out the label of b as it shows in this document, from its
// first row.
func (d *Document) LabelLayout(b *Box) LabelLayout {
	return b.LabelLayout(TitleRows(b, d.Boxes()), 0)
}
