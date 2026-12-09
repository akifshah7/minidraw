package diagram

import (
	"slices"
	"strings"

	"minidraw/internal/cells"
)

// ID names a shape within its document. IDs are never reused, so other shapes
// can refer to one and the reference stays unambiguous after deletions. Only
// Restore winds the count back, together with the shapes that had the IDs.
type ID int

// Shape is one object of the drawing. The set of shapes is closed: Box, Line
// and Text.
type Shape interface {
	// ID is zero until the shape has been added to a document.
	ID() ID
	// Bounds is the smallest rectangle holding every cell the shape occupies.
	Bounds() Rect
	// Contains reports whether p is on the shape: anywhere in a box, on a
	// segment of a line, on a character of a text.
	Contains(p Point) bool
	// Group is the ID of the outermost group the shape is in, the one
	// that is picked as a whole, or 0 if it is in none.
	Group() ID
	// Locked reports whether the shape itself is locked. What is locked
	// is locked together with all that is grouped with it; see
	// Document.Locked.
	Locked() bool

	paint(r *Raster, tag Tag)
	member() *membership
}

// membership is what every shape has besides what it looks like: the
// groups it is in and whether it is locked (see group.go).
type membership struct {
	// groups are the IDs of the groups the shape is in, from the innermost
	// out, or nil. A group is nothing but its ID in the shapes that are
	// in it.
	groups []ID
	locked bool
}

func (m *membership) Group() ID {
	if len(m.groups) == 0 {
		return 0
	}
	return m.groups[len(m.groups)-1]
}

func (m *membership) Locked() bool { return m.locked }

func (m *membership) member() *membership { return m }

// copy returns the membership with a list of groups of its own.
func (m membership) copy() membership {
	m.groups = slices.Clone(m.groups)
	return m
}

func (m membership) same(o membership) bool {
	return m.locked == o.locked && slices.Equal(m.groups, o.groups)
}

// Box is a rectangle outline with an optional label inside it.
type Box struct {
	id ID
	membership
	// Rect includes the border, so the smallest box is 2 by 2.
	Rect Rect
	// Label is the text as it was typed, which may hold several lines
	// separated by "\n". How it is broken to fit the box is worked out when
	// it is drawn; see LabelLayout.
	Label string
	// Style is how the border is drawn.
	Style Style
	// origin is the ID of the box this one is a copy of, while the copy is
	// in no document. Lines copied along with it name that box as the one
	// they are attached to.
	origin ID
}

func (b *Box) ID() ID                { return b.id }
func (b *Box) Bounds() Rect          { return b.Rect }
func (b *Box) Contains(p Point) bool { return b.Rect.Contains(p) }

// Interior is the area inside the border. It is empty for boxes less than
// three cells wide or high.
func (b *Box) Interior() Rect {
	return Rect{X: b.Rect.X + 1, Y: b.Rect.Y + 1, W: b.Rect.W - 2, H: b.Rect.H - 2}
}

// OnEdge reports whether p is one of the cells of the box's border.
func (b *Box) OnEdge(p Point) bool {
	return b.Rect.Contains(p) && !b.Interior().Contains(p)
}

// paint draws the border. The label is drawn by paintLabel, since where it
// goes depends on the other boxes.
func (b *Box) paint(r *Raster, tag Tag) {
	x0, y0, x1, y1 := b.Rect.X, b.Rect.Y, b.Rect.Right(), b.Rect.Bottom()
	r.style = b.Style
	r.stroke(Point{x0, y0}, Point{x1, y0}, tag)
	r.stroke(Point{x1, y0}, Point{x1, y1}, tag)
	r.stroke(Point{x1, y1}, Point{x0, y1}, tag)
	r.stroke(Point{x0, y1}, Point{x0, y0}, tag)
	r.style = Single
	if b.Style == Rounded {
		for _, corner := range []Point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} {
			if c := r.cell(corner); c != nil && !r.hidden(corner) {
				c.Round = true
			}
		}
	}
}

// paintLabel draws the label: as a title on at most titleRows rows, or
// centred if that is 0.
func (b *Box) paintLabel(r *Raster, tag Tag, titleRows int) {
	if b.Label == "" {
		return
	}
	top := 0
	if b == r.scrolled {
		top = r.scrollTop
	}
	mark := ellipsis
	if r.ascii {
		mark = cutMarkASCII
	}
	for _, pl := range b.LabelLayout(titleRows, top).placed(mark) {
		r.write(pl.At, pl.Text, tag)
	}
}

// Line is a path of horizontal and vertical segments through Points. Each
// point shares a row or a column with the next one.
type Line struct {
	id ID
	membership
	Points []Point
	// Ends is what the two ends carry, an arrow head and an attachment to a
	// box: Ends[0] is the end at the first point, Ends[1] the one at the
	// last.
	Ends [2]End
}

func (l *Line) ID() ID { return l.id }

func (l *Line) Bounds() Rect {
	if len(l.Points) == 0 {
		return Rect{}
	}
	r := Rect{X: l.Points[0].X, Y: l.Points[0].Y, W: 1, H: 1}
	for _, p := range l.Points[1:] {
		x0, y0 := min(r.X, p.X), min(r.Y, p.Y)
		x1, y1 := max(r.Right(), p.X), max(r.Bottom(), p.Y)
		r = Rect{X: x0, Y: y0, W: x1 - x0 + 1, H: y1 - y0 + 1}
	}
	return r
}

func (l *Line) Contains(p Point) bool {
	for i := 1; i < len(l.Points); i++ {
		if RectFromCorners(l.Points[i-1], l.Points[i]).Contains(p) {
			return true
		}
	}
	return false
}

// paint draws the line and its arrow heads. A head takes the place of the
// last cell of the line. Where the line ends on the border of a box, meeting
// it straight on, that is the cell before the border: the line is drawn up
// to there and the border is left whole, so the head points at the box.
func (l *Line) paint(r *Raster, tag Tag) {
	n := len(l.Points)
	if n < 2 {
		return
	}
	pts := append([]Point(nil), l.Points...)
	type head struct {
		at  Point
		dir Dir
	}
	var heads []head
	for e, i := range [2]int{0, n - 1} {
		if !l.Ends[e].Arrow {
			continue
		}
		at, next := l.end(e)
		other, _ := l.end(1 - e)
		before := at.to(dirOf(at, next))
		h := head{at, dirOf(before, at)}
		if r.joined(at, before) {
			if before == other && r.joined(other, at) {
				continue // two boxes side by side: no cell to put it in
			}
			h.at, pts[i] = before, before
		}
		heads = append(heads, h)
	}
	// Two parts in a row count as one, so that the cell between them is
	// one the line passes through.
	pts, _ = tidyPoints(pts, 0)
	r.line = true
	for i := 1; i < len(pts); i++ {
		r.stroke(pts[i-1], pts[i], tag)
	}
	r.line = false
	for _, h := range heads {
		// A head does not take the place of the border of a box that hides
		// its line, as it would between two boxes that touch.
		if c := r.cell(h.at); c != nil && !r.labelHidden(h.at) {
			c.Head = h.dir
			c.Tag = max(c.Tag, tag)
		}
	}
}

// Text is free text. Its first character sits at At, and each further line
// starts one row lower in the same column. A character takes one cell or
// two.
type Text struct {
	id ID
	membership
	At      Point
	Content string
}

func (t *Text) ID() ID { return t.id }

// Lines returns the content split into its lines.
func (t *Text) Lines() []string { return strings.Split(t.Content, "\n") }

func (t *Text) Bounds() Rect {
	lines := t.Lines()
	w := 0
	for _, line := range lines {
		w = max(w, cells.StringWidth(line))
	}
	return Rect{X: t.At.X, Y: t.At.Y, W: w, H: len(lines)}
}

func (t *Text) Contains(p Point) bool {
	lines := t.Lines()
	row := p.Y - t.At.Y
	if row < 0 || row >= len(lines) {
		return false
	}
	return p.X >= t.At.X && p.X < t.At.X+cells.StringWidth(lines[row])
}

// Caret is the cell just past the last character, where typing continues.
func (t *Text) Caret() Point {
	lines := t.Lines()
	last := len(lines) - 1
	return Point{X: t.At.X + cells.StringWidth(lines[last]), Y: t.At.Y + last}
}

func (t *Text) paint(r *Raster, tag Tag) {
	for i, line := range t.Lines() {
		r.write(Point{X: t.At.X, Y: t.At.Y + i}, line, tag)
	}
}
