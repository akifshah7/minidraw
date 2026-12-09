package diagram

import (
	"errors"
	"strings"
)

// Errors returned when a shape cannot be added.
var (
	ErrOutside   = errors.New("shape would leave the canvas")
	ErrBoxSize   = errors.New("a box needs two different rows and two different columns")
	ErrLineShape = errors.New("a line needs two different points, each straight across or straight down from the last")
	ErrEmptyText = errors.New("text is empty")
	ErrSideEnd   = errors.New("an attached end stays between the corners of its side")
)

// Document is a drawing: a canvas of fixed size and the shapes on it, kept
// in the order they are drawn, bottom first, with the grid and the guides
// that shapes can be made to land on.
type Document struct {
	w, h   int
	shapes []Shape
	lastID ID
	grid   Grid
	// guides are the columns that have a guide and the rows that have one,
	// by Axis, lowest first. A slice is never changed once it is here, so
	// snapshots can share it.
	guides [2][]int
}

// New returns an empty document with a canvas of w by h cells. Its grid is
// off and it has no guides.
func New(w, h int) *Document {
	return &Document{w: max(w, 1), h: max(h, 1), grid: Grid{X: DefaultGridX, Y: DefaultGridY}}
}

// Bounds is the canvas area.
func (d *Document) Bounds() Rect { return Rect{W: d.w, H: d.h} }

// Shapes returns the shapes, bottom first. The slice must not be modified.
func (d *Document) Shapes() []Shape { return d.shapes }

// Boxes returns the boxes among the shapes, bottom first.
func (d *Document) Boxes() []*Box {
	var boxes []*Box
	for _, s := range d.shapes {
		if b, ok := s.(*Box); ok {
			boxes = append(boxes, b)
		}
	}
	return boxes
}

// IsContainer reports whether b has another box of the document wholly
// inside it.
func (d *Document) IsContainer(b *Box) bool { return IsContainer(b, d.Boxes()) }

// SnapLines moves the ends of every line that stop one cell short of a box
// edge onto that edge (see SnapEnds). It is for after a box has been added
// or changed; lines already joined are left as they are.
func (d *Document) SnapLines() {
	boxes := d.Boxes()
	for _, s := range d.shapes {
		if l, ok := s.(*Line); ok {
			l.Points = SnapEnds(l.Points, boxes)
		}
	}
}

// AddBox adds a box covering r, border included.
func (d *Document) AddBox(r Rect) (*Box, error) {
	if r.W < 2 || r.H < 2 {
		return nil, ErrBoxSize
	}
	if !d.Bounds().ContainsRect(r) {
		return nil, ErrOutside
	}
	b := &Box{id: d.newID(), Rect: r}
	d.shapes = append(d.shapes, b)
	return b, nil
}

// AddLine adds a line through pts, exactly as given, with both ends free.
// Use JoinEnds first to bring its ends onto the boxes it reaches, and
// AttachLines afterwards to attach them there.
func (d *Document) AddLine(pts ...Point) (*Line, error) {
	if err := d.checkLine(pts); err != nil {
		return nil, err
	}
	l := &Line{id: d.newID(), Points: append([]Point(nil), pts...)}
	d.shapes = append(d.shapes, l)
	return l, nil
}

// checkLine reports whether pts can be the points of a line on this canvas.
func (d *Document) checkLine(pts []Point) error {
	if len(pts) < 2 {
		return ErrLineShape
	}
	for i, p := range pts {
		if !d.Bounds().Contains(p) {
			return ErrOutside
		}
		if i == 0 {
			continue
		}
		prev := pts[i-1]
		if p == prev || (p.X != prev.X && p.Y != prev.Y) {
			return ErrLineShape
		}
	}
	return nil
}

// AddText adds free text whose first character is at at.
func (d *Document) AddText(at Point, content string) (*Text, error) {
	if strings.TrimSpace(content) == "" {
		return nil, ErrEmptyText
	}
	if err := d.CheckText(at, content); err != nil {
		return nil, err
	}
	t := &Text{id: d.newID(), At: at, Content: content}
	d.shapes = append(d.shapes, t)
	return t, nil
}

// CheckText reports whether content placed at at is made of characters
// that can be shown and stays on the canvas.
func (d *Document) CheckText(at Point, content string) error {
	if err := CheckContent(content); err != nil {
		return err
	}
	probe := Text{At: at, Content: content}
	b := probe.Bounds()
	b.W = max(b.W, 1)
	if !d.Bounds().ContainsRect(b) {
		return ErrOutside
	}
	return nil
}

// Remove deletes the shape with the given ID and reports whether it existed.
// Lines attached to a box that goes stay where they are, with those ends
// free. A group that the shape was in and that is left with a single
// member goes too.
func (d *Document) Remove(id ID) bool {
	for i, s := range d.shapes {
		if s.ID() == id {
			d.shapes = append(d.shapes[:i], d.shapes[i+1:]...)
			if _, ok := s.(*Box); ok {
				d.detach(id)
			}
			if s.Group() != 0 {
				tidyGroups(d.shapes)
			}
			return true
		}
	}
	return false
}

// TopAt returns the topmost shape at p for which want returns true, or nil.
func (d *Document) TopAt(p Point, want func(Shape) bool) Shape {
	for i := len(d.shapes) - 1; i >= 0; i-- {
		if s := d.shapes[i]; s.Contains(p) && want(s) {
			return s
		}
	}
	return nil
}

func (d *Document) newID() ID {
	d.lastID++
	return d.lastID
}
