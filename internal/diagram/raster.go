package diagram

import "strings"

// Dir is a set of the four directions in which a cell's line continues into
// its neighbours.
type Dir uint8

const (
	North Dir = 1 << iota
	East
	South
	West
)

// Tag marks which cells a shape touched, so a caller can draw some shapes
// differently (a shape still being placed, say). Zero means unmarked.
type Tag uint8

// Cell is what ended up in one canvas cell after shapes were drawn.
type Cell struct {
	// Mask is the union of the directions of every line and box edge passing
	// through the cell.
	Mask Dir
	// Dashed, Double and Heavy are the parts of Mask drawn by strokes of
	// those styles, and Solid the part drawn by any stroke that is not
	// dashed. What is in none of them is an ordinary light line.
	Dashed, Solid, Double, Heavy Dir
	// Round is set on the corners of a rounded box.
	Round bool
	// Head is the direction an arrow head in the cell points in, or 0.
	Head Dir
	// Ch is the character written here by a text or label, or 0.
	Ch rune
	// Tag is the highest tag among the shapes that touched the cell and
	// show in it.
	Tag Tag
	// through holds the directions in which lines pass straight through
	// the cell, and joint the directions of everything else in it: the
	// edges of boxes, and lines that end or turn here.
	through, joint Dir
	// acrossTag is the highest tag among the lines that pass through the
	// cell along its row, which is not part of Tag until it is known that
	// they show here (see Raster.At).
	acrossTag Tag
}

// Crossing reports whether the lines in the cell only cross: one passes
// through it along the row, one along the column, and nothing ends, turns
// or has an edge here. Such lines are not joined, and the cell shows the
// one going down unbroken, which leaves a gap in the one going across.
func (c Cell) Crossing() bool {
	return c.through == North|East|South|West && c.joint == 0
}

// Rune is the character to show: text wins over lines, an arrow head over
// the line it is on, and lines that meet are joined by the matching corner,
// tee or cross. Lines that only cross are not joined (see Crossing).
func (c Cell) Rune() rune {
	switch {
	case c.Ch != 0:
		return c.Ch
	case c.Head != 0:
		return arrowHeads[c.Head]
	}
	return c.glyph()
}

// arrowHeads are the characters for an arrow head pointing each way. They
// are the pointers and triangles that terminals draw one cell wide and
// never as emoji.
var arrowHeads = [16]rune{North: '▲', East: '►', South: '▼', West: '◄'}

// Raster is a window onto the canvas that shapes are drawn into. Anything
// outside the window is clipped.
type Raster struct {
	area  Rect
	cells []Cell
	// boxes are the boxes among the shapes being drawn, bottom first.
	boxes []*Box
	// covering lists the boxes that hide the shape now being drawn.
	covering []*Box
	// style is how the strokes of the shape now being drawn look.
	style Style
	// line is set while the shape being drawn is a line.
	line bool
	// scrolled is a box whose label is shown from row scrollTop on.
	scrolled  *Box
	scrollTop int
}

// NewRaster returns an empty raster covering area.
func NewRaster(area Rect) *Raster {
	if area.Empty() {
		return &Raster{area: Rect{X: area.X, Y: area.Y}}
	}
	return &Raster{area: area, cells: make([]Cell, area.W*area.H)}
}

// ScrollLabel makes Draw show the label of b from its row top on, instead of
// from its first row. It is for a label with more rows than its box has
// room for, while it is being edited.
func (r *Raster) ScrollLabel(b *Box, top int) { r.scrolled, r.scrollTop = b, top }

// Draw adds shapes, given bottom first, as they look together: boxes hide
// what is behind them (see covers) and lines join where they meet. The
// cells a shape touches are marked with the tag that mark returns for it;
// a nil mark leaves everything unmarked.
//
// Characters go on in three rounds, so that what must stay readable does:
// centred labels along with the lines and edges, then the titles of boxes
// that hold other boxes, then free text on top of everything.
func (r *Raster) Draw(shapes []Shape, mark func(Shape) Tag) {
	var boxes []*Box
	for _, s := range shapes {
		if b, ok := s.(*Box); ok {
			boxes = append(boxes, b)
		}
	}
	r.boxes = boxes
	tagOf := func(s Shape) Tag {
		if mark == nil {
			return 0
		}
		return mark(s)
	}
	type title struct {
		box      *Box
		rows     int
		covering []*Box
	}
	var titles []title
	var texts []*Text

	nth := 0 // how many boxes come before the current shape
	for _, s := range shapes {
		r.covering = covers(s, nth, boxes)
		switch s := s.(type) {
		case *Text:
			texts = append(texts, s)
		case *Box:
			s.paint(r, tagOf(s))
			if rows := TitleRows(s, boxes); rows > 0 {
				// The boxes inside it do not hide its title.
				var covering []*Box
				for _, c := range r.covering {
					if !s.Interior().ContainsRect(c.Rect) {
						covering = append(covering, c)
					}
				}
				titles = append(titles, title{s, rows, covering})
			} else {
				s.paintLabel(r, tagOf(s), 0)
			}
			nth++
		default:
			s.paint(r, tagOf(s))
		}
	}
	for _, t := range titles {
		r.covering = t.covering
		t.box.paintLabel(r, tagOf(t.box), t.rows)
	}
	r.covering = nil
	for _, t := range texts {
		t.paint(r, tagOf(t))
	}
}

// DrawAll adds every shape of the document, unmarked.
func (r *Raster) DrawAll(d *Document) { r.Draw(d.Shapes(), nil) }

// Mark puts a single character at p, on top of whatever is there.
func (r *Raster) Mark(p Point, ch rune, tag Tag) {
	if c := r.cell(p); c != nil {
		c.Ch = ch
		c.Tag = max(c.Tag, tag)
	}
}

// At returns the cell at canvas position p, or an empty cell outside the
// raster's area.
func (r *Raster) At(p Point) Cell {
	c := r.cell(p)
	if c == nil {
		return Cell{}
	}
	out := *c
	if !out.Crossing() {
		// A line across the cell shows in it unless it is the one with
		// the gap.
		out.Tag = max(out.Tag, out.acrossTag)
	}
	return out
}

// Text returns the raster as lines of characters, one per row, with trailing
// spaces removed.
func (r *Raster) Text() string {
	var sb strings.Builder
	row := make([]rune, r.area.W)
	for y := 0; y < r.area.H; y++ {
		for x := range row {
			row[x] = r.cells[y*r.area.W+x].Rune()
		}
		sb.WriteString(strings.TrimRight(string(row), " "))
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (r *Raster) cell(p Point) *Cell {
	if !r.area.Contains(p) {
		return nil
	}
	return &r.cells[(p.Y-r.area.Y)*r.area.W+(p.X-r.area.X)]
}

// joined reports whether a line that ends on the cell end, coming from the
// cell before next to it, meets the border of a box there straight on.
func (r *Raster) joined(end, before Point) bool {
	for _, b := range r.boxes {
		if _, _, ok := touch(b, end, before); ok {
			return true
		}
	}
	return false
}

// hidden reports whether a line or box edge of the shape now being drawn is
// hidden at p: inside a box covering it. On that box's own edge it shows,
// and joins the edge.
func (r *Raster) hidden(p Point) bool {
	for _, b := range r.covering {
		if b.Interior().Contains(p) {
			return true
		}
	}
	return false
}

// labelHidden reports whether a label character of the shape now being
// drawn is hidden at p. Unlike a line it has nothing to join, so the edge
// of a covering box hides it too.
func (r *Raster) labelHidden(p Point) bool {
	for _, b := range r.covering {
		if b.Rect.Contains(p) {
			return true
		}
	}
	return false
}

// stroke draws the straight segment from a to b, which must share a row or a
// column. Every cell points at its neighbours along the segment, so the two
// end cells point inwards only and join whatever else passes through them.
//
// Where the segment is hidden it draws nothing, and the cells either side of
// a hidden stretch do not point into it. That is what makes a line passing
// behind a box end in a tee on each of the box's edges.
//
// A cell also remembers whether a line passes straight through it, which
// is what tells lines that cross from lines that join.
func (r *Raster) stroke(a, b Point, tag Tag) {
	var fwd, back Dir
	var dx, dy int
	switch {
	case a.Y == b.Y && a.X < b.X:
		fwd, back, dx = East, West, 1
	case a.Y == b.Y && a.X > b.X:
		fwd, back, dx = West, East, -1
	case a.X == b.X && a.Y < b.Y:
		fwd, back, dy = South, North, 1
	case a.X == b.X && a.Y > b.Y:
		fwd, back, dy = North, South, -1
	default:
		return
	}
	span := RectFromCorners(a, b)
	// Only the part inside the window needs visiting.
	x0, x1 := max(span.X, r.area.X), min(span.Right(), r.area.Right())
	y0, y1 := max(span.Y, r.area.Y), min(span.Bottom(), r.area.Bottom())
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			p := Point{x, y}
			if r.hidden(p) {
				continue
			}
			var m Dir
			if p != b && !r.hidden(Point{x + dx, y + dy}) {
				m |= fwd
			}
			if p != a && !r.hidden(Point{x - dx, y - dy}) {
				m |= back
			}
			if m == 0 {
				continue
			}
			c := r.cell(p)
			c.Mask |= m
			across := false
			if r.line && m == fwd|back {
				c.through |= m
				across = dy == 0
			} else {
				c.joint |= m
			}
			switch r.style {
			case Dashed:
				c.Dashed |= m
			case Double:
				c.Solid, c.Double = c.Solid|m, c.Double|m
			case Heavy:
				c.Solid, c.Heavy = c.Solid|m, c.Heavy|m
			default:
				c.Solid |= m
			}
			if across {
				c.acrossTag = max(c.acrossTag, tag)
			} else {
				c.Tag = max(c.Tag, tag)
			}
		}
	}
}

// write puts the characters of s in a row starting at p, leaving out the
// ones that are hidden.
func (r *Raster) write(p Point, s string, tag Tag) {
	for _, ch := range s {
		if !r.labelHidden(p) {
			r.Mark(p, ch, tag)
		}
		p.X++
	}
}
