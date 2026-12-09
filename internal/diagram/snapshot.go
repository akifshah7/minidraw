package diagram

import "slices"

// Snapshot is a drawing as it was at one moment: the canvas, every shape
// with its ID, in drawing order, and the last ID given out. Nothing that is
// done to the document afterwards changes it, so a row of them is what a
// drawing can be taken back through.
//
// Everything a shape is made of is in it, the attachments of line ends
// included: which box, which side, how far along. A box that comes back
// from a snapshot therefore has its lines on it exactly as they were, with
// nothing worked out again. The groups a shape is in and whether it is
// locked are part of the shape, so they come back with it. The grid and
// the guides are in it as well.
type Snapshot struct {
	w, h   int
	grid   Grid
	guides [2][]int
	// shapes are copies that are in no document and are never changed, so
	// snapshots can share the ones that are the same in both.
	shapes []Shape
	lastID ID
}

// Snapshot returns the drawing as it is now. prev is an earlier snapshot,
// or nil. If the drawing is still as it was then, prev itself is returned,
// which is how a caller finds out whether anything changed. Otherwise the
// shapes that are as they were are shared with prev, so that a snapshot
// takes little more room than what has changed since the one before.
func (d *Document) Snapshot(prev *Snapshot) *Snapshot {
	if prev != nil && prev.Shows(d) {
		return prev
	}
	s := &Snapshot{w: d.w, h: d.h, grid: d.grid, guides: d.guides, lastID: d.lastID, shapes: make([]Shape, len(d.shapes))}
	var byID map[ID]Shape
	for i, sh := range d.shapes {
		var old Shape
		switch {
		case prev == nil:
		case i < len(prev.shapes) && prev.shapes[i].ID() == sh.ID():
			old = prev.shapes[i] // most shapes are where they were
		default:
			if byID == nil {
				byID = make(map[ID]Shape, len(prev.shapes))
				for _, o := range prev.shapes {
					byID[o.ID()] = o
				}
			}
			old = byID[sh.ID()]
		}
		if old != nil && sameShape(old, sh) {
			s.shapes[i] = old
		} else {
			s.shapes[i] = copyShape(sh)
		}
	}
	return s
}

// Shows reports whether d is the drawing of the snapshot: the same canvas,
// the same grid and guides, and the same shapes in the same order. The
// last ID given out is not compared, since no part of a drawing shows it.
func (s *Snapshot) Shows(d *Document) bool {
	if s.w != d.w || s.h != d.h || len(s.shapes) != len(d.shapes) {
		return false
	}
	if s.grid != d.grid || !slices.Equal(s.guides[Across], d.guides[Across]) || !slices.Equal(s.guides[Down], d.guides[Down]) {
		return false
	}
	for i, sh := range d.shapes {
		if !sameShape(s.shapes[i], sh) {
			return false
		}
	}
	return true
}

// Restore makes the document the drawing of the snapshot: its canvas, its
// grid and guides, its shapes with the IDs, routes and attachments they
// had, in the order they had, and its count of IDs, so that what is drawn
// next gets the ID it would have got then.
//
// A shape that is in the document already, under the same ID, stays the
// same object and is made what it was; the others are added or go. So a
// shape that is held by a caller is still the shape of the document
// afterwards, if the snapshot has it.
func (d *Document) Restore(s *Snapshot) {
	live := make(map[ID]Shape, len(d.shapes))
	for _, sh := range d.shapes {
		live[sh.ID()] = sh
	}
	shapes := make([]Shape, len(s.shapes))
	for i, was := range s.shapes {
		sh, ok := live[was.ID()]
		switch {
		case ok && sameShape(sh, was):
			shapes[i] = sh // most shapes are as they were
		case ok && setShape(sh, was):
			shapes[i] = sh
		default:
			shapes[i] = copyShape(was)
		}
	}
	d.w, d.h, d.shapes, d.lastID = s.w, s.h, shapes, s.lastID
	d.grid, d.guides = s.grid, s.guides
}

// sameShape reports whether a and b are the same shape in every respect:
// kind, ID, place, size, content, style, route, arrow heads, attachments,
// groups, lock.
func sameShape(a, b Shape) bool {
	switch a := a.(type) {
	case *Box:
		b, ok := b.(*Box)
		return ok && a.id == b.id && a.Rect == b.Rect && a.Style == b.Style && a.Label == b.Label && a.membership.same(b.membership)
	case *Line:
		b, ok := b.(*Line)
		return ok && a.id == b.id && a.Ends == b.Ends && slices.Equal(a.Points, b.Points) && a.membership.same(b.membership)
	case *Text:
		b, ok := b.(*Text)
		return ok && a.id == b.id && a.At == b.At && a.Content == b.Content && a.membership.same(b.membership)
	}
	return false
}

// copyShape returns a copy of s that keeps its ID, unlike Clone, which
// makes a new shape of it.
func copyShape(s Shape) Shape {
	switch s := s.(type) {
	case *Box:
		return &Box{id: s.id, membership: s.membership.copy(), Rect: s.Rect, Label: s.Label, Style: s.Style}
	case *Line:
		return &Line{id: s.id, membership: s.membership.copy(), Points: slices.Clone(s.Points), Ends: s.Ends}
	case *Text:
		return &Text{id: s.id, membership: s.membership.copy(), At: s.At, Content: s.Content}
	}
	return nil
}

// setShape makes the shape to what from is and reports whether it could:
// the two have to be of one kind.
func setShape(to, from Shape) bool {
	switch to := to.(type) {
	case *Box:
		from, ok := from.(*Box)
		if ok {
			*to = Box{id: from.id, membership: from.membership.copy(), Rect: from.Rect, Label: from.Label, Style: from.Style}
		}
		return ok
	case *Line:
		from, ok := from.(*Line)
		if ok {
			*to = Line{id: from.id, membership: from.membership.copy(), Points: slices.Clone(from.Points), Ends: from.Ends}
		}
		return ok
	case *Text:
		from, ok := from.(*Text)
		if ok {
			*to = Text{id: from.id, membership: from.membership.copy(), At: from.At, Content: from.Content}
		}
		return ok
	}
	return false
}
