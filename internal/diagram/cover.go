package diagram

// Boxes are opaque. This file decides which boxes hide which shapes; the
// raster then leaves out what falls inside those boxes.
//
// The rules, in the order they matter in practice:
//
//   - A line passing through a box is hidden inside it, whichever was drawn
//     first, so it appears to stop at one edge and carry on from the other.
//   - A line that stays within a box, such as a divider from edge to edge or
//     a line between two boxes inside a larger one, is not hidden by it.
//   - A line that leaves a box is still shown inside it if it starts or ends
//     on the edge of another box in there, so a box inside a container can be
//     connected to something outside.
//   - Of two overlapping boxes the one drawn later hides the other, except
//     that a box lying wholly inside another is never hidden by it, so a
//     container can be drawn around boxes that already exist.
//   - Text is never hidden, and neither is the title of a box by the boxes
//     inside it.

// covers returns the boxes that hide s where it runs through them. boxes
// holds every box bottom first, and nth is how many of them come before s in
// drawing order.
func covers(s Shape, nth int, boxes []*Box) []*Box {
	var out []*Box
	for i, b := range boxes {
		if !b.Rect.Overlaps(s.Bounds()) {
			continue
		}
		hides := false
		switch s := s.(type) {
		case *Line:
			hides = hidesLine(b, s, boxes)
		case *Box:
			hides = s != b && boxAbove(b, i, s, nth)
		}
		if hides {
			out = append(out, b)
		}
	}
	return out
}

// IsContainer reports whether b has another of the boxes wholly inside it.
// Such a box shows its label as a title in its top left corner.
func IsContainer(b *Box, boxes []*Box) bool {
	in := b.Interior()
	for _, o := range boxes {
		if in.ContainsRect(o.Rect) {
			return true
		}
	}
	return false
}

// boxAbove reports whether box b, the bth box in drawing order, hides box x,
// the xth.
func boxAbove(b *Box, bth int, x *Box, xth int) bool {
	switch {
	case b.Interior().ContainsRect(x.Rect):
		return false // x sits inside b
	case x.Interior().ContainsRect(b.Rect):
		return true // b sits inside x
	}
	return bth > xth
}

// hidesLine reports whether box b hides the part of line l inside it.
func hidesLine(b *Box, l *Line, boxes []*Box) bool {
	if len(l.Points) == 0 {
		return false
	}
	within := true
	for _, p := range l.Points {
		within = within && b.Rect.Contains(p)
	}
	if within {
		return false
	}
	in := b.Interior()
	for _, end := range []Point{l.Points[0], l.Points[len(l.Points)-1]} {
		if !in.Contains(end) {
			continue
		}
		for _, other := range boxes {
			if other != b && other.OnEdge(end) {
				return false
			}
		}
	}
	return true
}

// BoxAt returns the box showing at p, which where boxes overlap is the one
// on top, or nil if p is not on a box.
func (d *Document) BoxAt(p Point) *Box {
	var top *Box
	var topNth int
	for i, b := range d.Boxes() {
		if b.Rect.Contains(p) && (top == nil || boxAbove(b, i, top, topNth)) {
			top, topNth = b, i
		}
	}
	return top
}
