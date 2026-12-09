package diagram

// A line end can be attached to a box. The line then follows the box: when
// the box is moved or resized the end stays on its side for as long as that
// side faces the other end of the line, and the line is routed again from
// there (route.go, drag.go).
//
// The rule for what is attached is that what looks joined is joined. An end
// is attached to a box when it lies on the box's border and the line meets
// that side straight on, from outside as a connector does or from inside as
// a divider does. A line that runs into a box and ends in there, hidden, is
// cut back to the cell where it comes in and attached there, since that is
// where it is seen to end. An end that only runs along a border is not
// attached.
//
// Attachments are worked out by AttachLines, which the editor calls when a
// change is finished: a line or box placed, a move or resize ended, shapes
// pasted. In between, the ends that are attached already stay attached to
// their boxes whatever else they come to touch.

// End is what one end of a line carries besides the cell it is on.
type End struct {
	// Arrow puts an arrow head on the end.
	Arrow bool
	// Attach says which box the end is attached to, if any.
	Attach Attach
}

// Attach is the place on a box where a line end is attached. The zero value
// is an end that is free.
type Attach struct {
	// Box is the ID of the box, or 0 for a free end.
	Box ID
	// Side is the side of the box the end is on, named by the way it
	// faces: North is the top.
	Side Dir
	// Inside is set when the line meets the side from inside the box.
	Inside bool
	// Offset is how many cells along the side the end is, from the side's
	// first cell: its left one, or its top one.
	Offset int
}

// attachAt returns the attachment of an end on cell p of the given side of
// b.
func attachAt(b *Box, side Dir, inside bool, p Point) Attach {
	a := Attach{Box: b.id, Side: side, Inside: inside, Offset: p.Y - b.Rect.Y}
	if side == North || side == South {
		a.Offset = p.X - b.Rect.X
	}
	return a
}

// Cell is the cell on the border of b where the end is.
func (a Attach) Cell(b *Box) Point {
	r := b.Rect
	i := min(max(a.Offset, 0), a.length(b)-1)
	switch a.Side {
	case North:
		return Point{r.X + i, r.Y}
	case South:
		return Point{r.X + i, r.Bottom()}
	case West:
		return Point{r.X, r.Y + i}
	}
	return Point{r.Right(), r.Y + i}
}

// length is how many cells the side of b that the end is on has.
func (a Attach) length(b *Box) int {
	if a.Side == North || a.Side == South {
		return b.Rect.W
	}
	return b.Rect.H
}

// span returns the first and last offset an end may have on a side of n
// cells, given the offset it has: between the corners where the side has a
// cell there, since a line that ends on a corner hides how the corner is
// drawn. An end that is on a corner already may stay.
func span(n, offset int) (lo, hi int) {
	lo, hi = 0, n-1
	if n >= 3 {
		lo, hi = 1, n-2
	}
	return min(lo, max(offset, 0)), max(hi, min(offset, n-1))
}

// Out is the direction in which the line leaves the box's border: away
// from the box, or into it for an end attached from inside.
func (a Attach) Out() Dir {
	if a.Inside {
		return a.Side.opposite()
	}
	return a.Side
}

// opposite is the direction facing d.
func (d Dir) opposite() Dir {
	switch d {
	case North:
		return South
	case South:
		return North
	case East:
		return West
	case West:
		return East
	}
	return 0
}

// to is the cell next to p in direction d.
func (p Point) to(d Dir) Point {
	switch d {
	case North:
		p.Y--
	case South:
		p.Y++
	case East:
		p.X++
	case West:
		p.X--
	}
	return p
}

// dirOf is the direction from one cell to another in the same row or
// column, or 0 if there is none.
func dirOf(from, to Point) Dir {
	switch {
	case from.Y == to.Y && to.X > from.X:
		return East
	case from.Y == to.Y && to.X < from.X:
		return West
	case from.X == to.X && to.Y > from.Y:
		return South
	case from.X == to.X && to.Y < from.Y:
		return North
	}
	return 0
}

// Box returns the box with the given ID, or nil.
func (d *Document) Box(id ID) *Box {
	if id == 0 {
		return nil
	}
	for _, s := range d.shapes {
		if b, ok := s.(*Box); ok && b.id == id {
			return b
		}
	}
	return nil
}

// boxesByID returns the boxes by their IDs, for looking up many of them:
// Box goes through the shapes each time.
func (d *Document) boxesByID() map[ID]*Box {
	out := map[ID]*Box{}
	for _, s := range d.shapes {
		if b, ok := s.(*Box); ok {
			out[b.id] = b
		}
	}
	return out
}

// touch works out how a line meets box b when it ends on the cell end and
// comes there from the cell prev next to it. It meets a side straight on if
// prev is outside the box or inside its border; a line that comes along the
// border meets nothing.
func touch(b *Box, end, prev Point) (side Dir, inside, ok bool) {
	heading := dirOf(prev, end)
	switch {
	case heading == 0 || !b.OnEdge(end):
		return 0, false, false
	case !b.Rect.Contains(prev):
		return heading.opposite(), false, true
	case b.Interior().Contains(prev):
		return heading, true, true
	}
	return 0, false, false
}

// stack returns the boxes with p on or inside them, the one on top first.
func stack(boxes []*Box, p Point) []*Box {
	type placed struct {
		box *Box
		nth int
	}
	var at []placed
	for i, b := range boxes {
		if b.Rect.Contains(p) {
			at = append(at, placed{b, i})
		}
	}
	var out []*Box
	for len(at) > 0 {
		top := 0
		for i := 1; i < len(at); i++ {
			if boxAbove(at[i].box, at[i].nth, at[top].box, at[top].nth) {
				top = i
			}
		}
		out = append(out, at[top].box)
		at = append(at[:top], at[top+1:]...)
	}
	return out
}

// join works out which box the first end of a line through pts is joined
// to, or the last end if last is set. It returns the points of the line,
// cut back to the box's border if the end was hidden inside the box, and
// the box with the side the end is on; the box is nil for an end that is
// joined to nothing. pts is not modified.
func join(pts []Point, last bool, boxes []*Box) (out []Point, b *Box, side Dir, inside bool) {
	if len(pts) < 2 {
		return pts, nil, 0, false
	}
	if last {
		out, b, side, inside = join(reversed(pts), false, boxes)
		return reversed(out), b, side, inside
	}
	end := pts[0]
	prev := end.to(dirOf(end, pts[1]))
	for _, b := range stack(boxes, end) {
		hides := hidesLine(b, &Line{Points: pts}, boxes)
		if b.OnEdge(end) {
			side, inside, ok := touch(b, end, prev)
			switch {
			case !ok:
				continue
			case !inside || !hides:
				return pts, b, side, inside
			}
			// It reaches the border from inside b, where it does not show.
		}
		if !hides {
			continue
		}
		// The line comes into b and ends in there out of sight, so it
		// looks as if it ended on the border where it comes in.
		if cut, ok := cutAtBorder(pts, b); ok {
			return cut, b, dirOf(cut[0], cut[1]), false
		}
	}
	return pts, nil, 0, false
}

// cutAtBorder returns the line through pts, which starts inside b, without
// the part before it leaves b: it then starts on b's border. It reports
// false if the line never leaves b.
func cutAtBorder(pts []Point, b *Box) ([]Point, bool) {
	for i := 1; i < len(pts); i++ {
		if b.Rect.Contains(pts[i]) {
			continue
		}
		p, d := pts[i-1], dirOf(pts[i-1], pts[i])
		for b.Rect.Contains(p.to(d)) {
			p = p.to(d)
		}
		return append([]Point{p}, pts[i:]...), true
	}
	return nil, false
}

func reversed(pts []Point) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[len(pts)-1-i] = p
	}
	return out
}

// end returns the cell of end e of the line (0 the first, 1 the last) and
// the point after it on the way to the other end.
func (l *Line) end(e int) (at, next Point) {
	if e == 0 {
		return l.Points[0], l.Points[1]
	}
	n := len(l.Points)
	return l.Points[n-1], l.Points[n-2]
}

// Joined returns the route the line would have if its free ends were joined
// to the given boxes now: an end one cell short of a border moved onto it
// (see SnapEnds) and an end hidden inside a box cut back to its border. It
// is what AttachLines would leave, without changing the line.
func (l *Line) Joined(boxes []*Box) []Point {
	pts := append([]Point(nil), l.Points...)
	for e := range l.Ends {
		if l.Ends[e].Attach.Box != 0 || len(pts) < 2 {
			continue
		}
		if n := len(pts); e == 0 {
			pts[0] = snapEnd(pts[0], pts[1], boxes)
		} else {
			pts[n-1] = snapEnd(pts[n-1], pts[n-2], boxes)
		}
		pts, _, _, _ = join(pts, e == 1, boxes)
	}
	return pts
}

// JoinEnds returns the points of a new line with both ends joined to the
// boxes they reach, as Line.Joined does for the free ends of a line.
func JoinEnds(pts []Point, boxes []*Box) []Point {
	return (&Line{Points: pts}).Joined(boxes)
}

// AttachLines attaches every free line end to the box it is joined to: one
// that lies on a box's border and meets that side straight on, and one that
// is hidden inside a box, which is cut back to the border first. It returns
// how many ends it attached. Ends that are attached already are left alone.
func (d *Document) AttachLines() int {
	boxes := d.Boxes()
	n := 0
	for _, s := range d.shapes {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		for e := range l.Ends {
			if l.Ends[e].Attach.Box != 0 {
				continue
			}
			pts, b, side, inside := join(l.Points, e == 1, boxes)
			if b == nil {
				continue
			}
			l.Points = pts
			at, _ := l.end(e)
			l.Ends[e].Attach = attachAt(b, side, inside, at)
			n++
		}
	}
	return n
}

// settle brings the attachments of l in line with its points after the
// line itself was changed. An attached end that is still on its side of
// the box, with the line still meeting the side straight on, stays attached
// where it now is. Any other comes off.
func (d *Document) settle(l *Line) {
	for e := range l.Ends {
		a := &l.Ends[e].Attach
		if a.Box == 0 {
			continue
		}
		b := d.Box(a.Box)
		at, next := l.end(e)
		if b == nil {
			*a = Attach{}
			continue
		}
		side, inside, ok := touch(b, at, at.to(dirOf(at, next)))
		switch {
		case !ok || side != a.Side || inside != a.Inside:
			*a = Attach{}
		case a.Cell(b) != at:
			*a = attachAt(b, side, inside, at)
		}
	}
}

// detach frees every line end attached to the box with the given ID.
func (d *Document) detach(id ID) {
	for _, s := range d.shapes {
		if l, ok := s.(*Line); ok {
			for e := range l.Ends {
				if l.Ends[e].Attach.Box == id {
					l.Ends[e].Attach = Attach{}
				}
			}
		}
	}
}
