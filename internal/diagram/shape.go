package diagram

import "strings"

// ID names a shape within its document. IDs are never reused, so other shapes
// can refer to one and the reference stays unambiguous after deletions.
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

	paint(r *Raster, tag Tag)
}

// Box is a rectangle outline with an optional label inside it.
type Box struct {
	id ID
	// Rect includes the border, so the smallest box is 2 by 2.
	Rect Rect
	// Label is the text as it was typed, which may hold several lines
	// separated by "\n". How it is broken to fit the box is worked out when
	// it is drawn; see LabelLayout.
	Label string
	// Style is how the border is drawn.
	Style Style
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
	for _, pl := range b.LabelLayout(titleRows, top).Placed() {
		r.write(pl.At, pl.Text, tag)
	}
}

// Line is a path of horizontal and vertical segments through Points. Each
// point shares a row or a column with the next one.
type Line struct {
	id     ID
	Points []Point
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

func (l *Line) paint(r *Raster, tag Tag) {
	for i := 1; i < len(l.Points); i++ {
		r.stroke(l.Points[i-1], l.Points[i], tag)
	}
}

// Text is free text. Its first character sits at At, and each further line
// starts one row lower in the same column.
type Text struct {
	id      ID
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
		w = max(w, len([]rune(line)))
	}
	return Rect{X: t.At.X, Y: t.At.Y, W: w, H: len(lines)}
}

func (t *Text) Contains(p Point) bool {
	lines := t.Lines()
	row := p.Y - t.At.Y
	if row < 0 || row >= len(lines) {
		return false
	}
	return p.X >= t.At.X && p.X < t.At.X+len([]rune(lines[row]))
}

// Caret is the cell just past the last character, where typing continues.
func (t *Text) Caret() Point {
	lines := t.Lines()
	last := len(lines) - 1
	return Point{X: t.At.X + len([]rune(lines[last])), Y: t.At.Y + last}
}

func (t *Text) paint(r *Raster, tag Tag) {
	for i, line := range t.Lines() {
		r.write(Point{X: t.At.X, Y: t.At.Y + i}, line, tag)
	}
}
