package diagram

import (
	"slices"
	"strings"
)

// This file changes shapes that are already in a document: finding the one
// at a cell, moving them, changing their size, and adding copies of them.
// Every change keeps the document valid: shapes stay on the canvas, a box
// stays at least 2 by 2, and a line stays a path of straight segments.

// Pick returns the shapes at p, the one to pick first at the front. What
// shows in the cell comes before what is hidden there:
//
//   - free text with a character in the cell, the latest first, since text
//     is always drawn on top;
//   - boxes whose border shows in the cell, from the one on top down (see
//     BoxAt): on a box's border the box is meant, also where a line joins it;
//   - lines that show in the cell, the latest first. Where lines only
//     cross, the one going down is the one that shows (see Cell.Crossing),
//     so those going down come before those going across;
//   - boxes the cell is inside of, from the one on top down: an inner box
//     before the box around it, otherwise the later before the earlier;
//   - lines that pass through the cell hidden behind a box, the latest first.
func (d *Document) Pick(p Point) []Shape {
	boxes := d.Boxes()
	var texts, shown, hidden, borders, insides []Shape
	type placed struct {
		box *Box
		nth int
	}
	var at []placed
	nth := 0
	for _, s := range d.shapes {
		if _, ok := s.(*Box); ok {
			nth++
		}
		if !s.Contains(p) {
			continue
		}
		switch s := s.(type) {
		case *Text:
			texts = append(texts, s)
		case *Line:
			if lineHiddenAt(s, p, boxes) {
				hidden = append(hidden, s)
			} else {
				shown = append(shown, s)
			}
		case *Box:
			at = append(at, placed{s, nth - 1})
		}
	}

	var out []Shape
	latestFirst := func(shapes []Shape) {
		for i := len(shapes) - 1; i >= 0; i-- {
			out = append(out, shapes[i])
		}
	}
	for len(at) > 0 {
		top := 0
		for i := 1; i < len(at); i++ {
			if boxAbove(at[i].box, at[i].nth, at[top].box, at[top].nth) {
				top = i
			}
		}
		if b := at[top]; borderShowsAt(b.box, b.nth, p, boxes) {
			borders = append(borders, b.box)
		} else {
			insides = append(insides, b.box)
		}
		at = append(at[:top], at[top+1:]...)
	}
	latestFirst(texts)
	out = append(out, borders...)
	if len(shown) > 1 {
		r := NewRaster(Rect{X: p.X, Y: p.Y, W: 1, H: 1})
		r.DrawAll(d)
		if r.At(p).Crossing() {
			// Latest first within each kind, and the ones going down last
			// here, which is first in the end.
			slices.SortStableFunc(shown, func(a, b Shape) int {
				return goesDown(a.(*Line), p) - goesDown(b.(*Line), p)
			})
		}
	}
	latestFirst(shown)
	out = append(out, insides...)
	latestFirst(hidden)
	return out
}

// goesDown returns 1 if l passes through p along its column, coming from
// the cell above and going on to the cell below or the other way round,
// and 0 if not.
func goesDown(l *Line, p Point) int {
	for i := 1; i < len(l.Points); i++ {
		a, b := l.Points[i-1], l.Points[i]
		if a.X == p.X && b.X == p.X && min(a.Y, b.Y) < p.Y && p.Y < max(a.Y, b.Y) {
			return 1
		}
	}
	return 0
}

// borderShowsAt reports whether p is on the border of b, the nth box, and
// not inside a box that hides b there.
func borderShowsAt(b *Box, nth int, p Point, boxes []*Box) bool {
	if !b.OnEdge(p) {
		return false
	}
	for _, c := range covers(b, nth, boxes) {
		if c.Interior().Contains(p) {
			return false
		}
	}
	return true
}

// lineHiddenAt reports whether l, which passes through p, is hidden there
// behind one of the boxes.
func lineHiddenAt(l *Line, p Point, boxes []*Box) bool {
	for _, b := range covers(l, 0, boxes) {
		if b.Interior().Contains(p) {
			return true
		}
	}
	return false
}

// Midpoints returns the cell in the middle of each straight stretch of s:
// the four sides of a box, the parts of a line between its points. They are
// where a mark can be put on a shape without covering its corners or ends.
// Where the middle is behind a box that hides the shape, it is the nearest
// cell of that stretch clear of the box instead, or failing that on the
// box's border, where the shape still shows. A stretch that does not show
// at all has none, and a text has no stretches.
func (d *Document) Midpoints(s Shape) []Point {
	boxes := d.Boxes()
	var ends [][2]Point
	var covering []*Box
	switch s := s.(type) {
	case *Box:
		x0, y0, x1, y1 := s.Rect.X, s.Rect.Y, s.Rect.Right(), s.Rect.Bottom()
		ends = [][2]Point{
			{{x0, y0}, {x1, y0}}, {{x1, y0}, {x1, y1}}, {{x0, y1}, {x1, y1}}, {{x0, y0}, {x0, y1}},
		}
		covering = covers(s, slices.Index(boxes, s), boxes)
	case *Line:
		for i := 1; i < len(s.Points); i++ {
			ends = append(ends, [2]Point{s.Points[i-1], s.Points[i]})
		}
		covering = covers(s, 0, boxes)
	}
	// clear reports whether p is outside every covering box; shows, whether
	// it is at least not inside one.
	clear := func(p Point) bool {
		for _, c := range covering {
			if c.Rect.Contains(p) {
				return false
			}
		}
		return true
	}
	shows := func(p Point) bool {
		for _, c := range covering {
			if c.Interior().Contains(p) {
				return false
			}
		}
		return true
	}

	var out []Point
	for _, e := range ends {
		a, b := e[0], e[1]
		n := abs(b.X-a.X) + abs(b.Y-a.Y) + 1
		// nearest returns the cell nearest the middle that ok accepts,
		// trying them outwards: the middle, one after, one before, two...
		nearest := func(ok func(Point) bool) (Point, bool) {
			mid := (n - 1) / 2
			for step := 0; step < 2*n; step++ {
				i := mid + (step+1)/2
				if step%2 == 0 {
					i = mid - step/2
				}
				if i < 0 || i >= n {
					continue
				}
				if p := (Point{X: a.X + sign(b.X-a.X)*i, Y: a.Y + sign(b.Y-a.Y)*i}); ok(p) {
					return p, true
				}
			}
			return Point{}, false
		}
		p, found := nearest(clear)
		if !found {
			p, found = nearest(shows)
		}
		if found && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// Within returns the shapes that lie wholly inside area, bottom first.
func (d *Document) Within(area Rect) []Shape {
	var out []Shape
	for _, s := range d.shapes {
		if area.ContainsRect(extent(s)) {
			out = append(out, s)
		}
	}
	return out
}

// extent is the bounds of s, never empty: a text without characters still
// has the cell it starts in.
func extent(s Shape) Rect {
	r := s.Bounds()
	r.W, r.H = max(r.W, 1), max(r.H, 1)
	return r
}

// Remember returns a function that puts the given shapes back the way they
// are now: place, size, route, and what the ends of a line carry. It is for
// changes that can be cancelled.
func Remember(shapes []Shape) (restore func()) {
	var undo []func()
	for _, s := range shapes {
		switch s := s.(type) {
		case *Box:
			rect := s.Rect
			undo = append(undo, func() { s.Rect = rect })
		case *Line:
			pts, ends := append([]Point(nil), s.Points...), s.Ends
			undo = append(undo, func() { s.Points, s.Ends = append([]Point(nil), pts...), ends })
		case *Text:
			at := s.At
			undo = append(undo, func() { s.At = at })
		}
	}
	return func() {
		for _, f := range undo {
			f()
		}
	}
}

// MoveShapes moves the shapes together by dx columns and dy rows, or as far
// that way as they can all go without one of them leaving the canvas, so
// that they keep their places relative to each other. Lines attached to
// boxes that move follow them (see Drag.Move). It returns how far the shapes
// went.
func (d *Document) MoveShapes(shapes []Shape, dx, dy int) (int, int) {
	return d.Drag(shapes).Move(dx, dy)
}

// within cuts a step of dx columns and dy rows down to what the shapes can
// take together without one of them leaving the canvas.
func (d *Document) within(shapes []Shape, dx, dy int) (int, int) {
	if len(shapes) == 0 {
		return 0, 0
	}
	return d.fit(Extent(shapes), dx, dy)
}

// fit cuts a step of dx columns and dy rows down to what leaves area, an
// area of the canvas, on the canvas.
func (d *Document) fit(area Rect, dx, dy int) (int, int) {
	dx = min(max(dx, -area.X), d.w-1-area.Right())
	dy = min(max(dy, -area.Y), d.h-1-area.Bottom())
	return dx, dy
}

// Extent is the smallest rectangle holding all of the shapes. It is empty
// if there are none.
func Extent(shapes []Shape) Rect {
	if len(shapes) == 0 {
		return Rect{}
	}
	all := extent(shapes[0])
	for _, s := range shapes[1:] {
		r := extent(s)
		all = RectFromCorners(
			Point{min(all.X, r.X), min(all.Y, r.Y)},
			Point{max(all.Right(), r.Right()), max(all.Bottom(), r.Bottom())},
		)
	}
	return all
}

// shift moves the shapes by dx columns and dy rows, wherever that takes
// them.
func shift(shapes []Shape, dx, dy int) {
	for _, s := range shapes {
		switch s := s.(type) {
		case *Box:
			s.Rect.X, s.Rect.Y = s.Rect.X+dx, s.Rect.Y+dy
		case *Line:
			for i := range s.Points {
				s.Points[i].X, s.Points[i].Y = s.Points[i].X+dx, s.Points[i].Y+dy
			}
		case *Text:
			s.At.X, s.At.Y = s.At.X+dx, s.At.Y+dy
		}
	}
}

// Clone returns a copy of s that is in no document and has no ID yet. The
// copy of a line still names the boxes the line is attached to; Paste makes
// that the copies of those boxes, if they are pasted with it. In the same
// way the copy still names the groups that s is in, which Paste makes
// groups of the copies. A copy is not locked: it is made to be put
// somewhere.
func Clone(s Shape) Shape {
	in := membership{groups: slices.Clone(s.member().groups)}
	switch s := s.(type) {
	case *Box:
		origin := s.id
		if origin == 0 {
			origin = s.origin
		}
		return &Box{membership: in, Rect: s.Rect, Label: s.Label, Style: s.Style, origin: origin}
	case *Line:
		return &Line{membership: in, Points: append([]Point(nil), s.Points...), Ends: s.Ends}
	case *Text:
		return &Text{membership: in, At: s.At, Content: s.Content}
	}
	return nil
}

// pasteStep is how far copies go, and go again, to get out from on top of
// shapes they would hide: about the same distance across and down on screen.
var pasteStep = Point{X: 2, Y: 1}

// Paste adds copies of the shapes to the document and returns the copies,
// which are drawn on top of everything else, in the order given. The shapes
// themselves are left alone and need not be in the document.
//
// The copies keep their places relative to each other, so a line that ends
// on a box copied with it ends on the copy of that box, and is attached to
// the copy if it was attached to the box. An end attached to a box that is
// not copied with it is free in the copy. The copies are grouped as the
// shapes are, in groups of their own: a group that is copied with all it
// has in it gives a group of the copies, groups inside it included. Of a
// group that only one member is copied of, nothing is left in the copy.
// Together they go where the top
// left corner of their extent is at the cell at, with two exceptions:
//
//   - where they would not all be on the canvas there, they go as near to it
//     as they can be;
//   - where one of them would lie exactly on a shape just like it, which
//     would leave two shapes looking like one, they all go one step down and
//     right, or as many steps as it takes (up and left at the canvas's far
//     corner). Pasting twice in one place, or pasting where the originals
//     are, gives a row of copies instead of a pile.
//
// Nothing is added if a shape is not valid or they cannot all fit.
func (d *Document) Paste(shapes []Shape, at Point) ([]Shape, error) {
	if len(shapes) == 0 {
		return nil, nil
	}
	copies := make([]Shape, len(shapes))
	for i, s := range shapes {
		copies[i] = Clone(s)
	}
	all := Extent(copies)
	if all.W > d.w || all.H > d.h {
		return nil, ErrOutside
	}
	shift(copies, at.X-all.X, at.Y-all.Y)
	dx, dy := d.within(copies, 0, 0) // onto the canvas
	shift(copies, dx, dy)
	for _, s := range copies {
		if err := d.check(s); err != nil {
			return nil, err
		}
	}

	back := Remember(copies)
	for _, dir := range []int{1, -1} {
		for d.onTwin(copies) {
			dx, dy := d.within(copies, dir*pasteStep.X, dir*pasteStep.Y)
			if dx == 0 && dy == 0 {
				break
			}
			shift(copies, dx, dy)
		}
		if !d.onTwin(copies) {
			break
		}
		back()
	}

	// Lines attached to boxes that were copied with them are attached to
	// the copies; the IDs they hold are those of the boxes copied.
	copied := map[ID]ID{}
	for _, s := range copies {
		switch s := s.(type) {
		case *Box:
			s.id = d.newID()
			if s.origin != 0 {
				copied[s.origin] = s.id
			}
			s.origin = 0
		case *Line:
			s.id = d.newID()
		case *Text:
			s.id = d.newID()
		}
	}
	for _, s := range copies {
		if l, ok := s.(*Line); ok {
			for e := range l.Ends {
				a := &l.Ends[e].Attach
				if id, ok := copied[a.Box]; ok {
					a.Box = id
				} else {
					*a = Attach{}
				}
			}
		}
	}
	// The groups of the copies are new groups, numbered in the order of
	// the ones they are copies of, so that the same paste always gives
	// the same numbers.
	tidyGroups(copies)
	var groups []ID
	for g := range members(copies) {
		groups = append(groups, g)
	}
	slices.Sort(groups)
	regrouped := map[ID]ID{}
	for _, g := range groups {
		regrouped[g] = d.newID()
	}
	for _, s := range copies {
		m := s.member()
		for i, g := range m.groups {
			m.groups[i] = regrouped[g]
		}
	}
	d.shapes = append(d.shapes, copies...)
	return copies, nil
}

// check reports whether s, where it is now, could be a shape of this
// document.
func (d *Document) check(s Shape) error {
	switch s := s.(type) {
	case *Box:
		if s.Rect.W < 2 || s.Rect.H < 2 {
			return ErrBoxSize
		}
		if !d.Bounds().ContainsRect(s.Rect) {
			return ErrOutside
		}
	case *Line:
		return d.checkLine(s.Points)
	case *Text:
		if strings.TrimSpace(s.Content) == "" {
			return ErrEmptyText
		}
		return d.CheckText(s.At, s.Content)
	default:
		return ErrOutside
	}
	return nil
}

// onTwin reports whether one of the shapes lies exactly on a shape of the
// document that looks just like it.
func (d *Document) onTwin(shapes []Shape) bool {
	for _, s := range shapes {
		for _, o := range d.shapes {
			if alike(s, o) {
				return true
			}
		}
	}
	return false
}

// alike reports whether a on top of b would leave the two looking like one
// shape: boxes of the same place and size, whatever their labels, since the
// upper one hides the lower; lines with the same route; texts with the same
// words in the same place.
func alike(a, b Shape) bool {
	switch a := a.(type) {
	case *Box:
		b, ok := b.(*Box)
		return ok && a.Rect == b.Rect
	case *Line:
		b, ok := b.(*Line)
		return ok && slices.Equal(a.Points, b.Points)
	case *Text:
		b, ok := b.(*Text)
		return ok && a.At == b.At && a.Content == b.Content
	}
	return false
}

// Corner names a corner of a box, clockwise from the top left.
type Corner int

const (
	TopLeft Corner = iota
	TopRight
	BottomRight
	BottomLeft
)

// Next is the corner after c going clockwise.
func (c Corner) Next() Corner { return (c + 1) % 4 }

func (c Corner) left() bool { return c == TopLeft || c == BottomLeft }
func (c Corner) top() bool  { return c == TopLeft || c == TopRight }

// Corner returns the cell of the given corner of the box.
func (b *Box) Corner(c Corner) Point {
	p := Point{X: b.Rect.Right(), Y: b.Rect.Bottom()}
	if c.left() {
		p.X = b.Rect.X
	}
	if c.top() {
		p.Y = b.Rect.Y
	}
	return p
}

// ResizeBoxes moves the given corner of every one of the boxes by dx columns
// and dy rows, the opposite corner staying where it is. The step is cut down
// to what all of them can take: none becomes smaller than 2 by 2 or leaves
// the canvas, so boxes resized together change by the same amount. Lines
// attached to the boxes follow (see Drag.Resize). It returns how far the
// corners went.
func (d *Document) ResizeBoxes(boxes []*Box, c Corner, dx, dy int) (int, int) {
	shapes := make([]Shape, len(boxes))
	for i, b := range boxes {
		shapes[i] = b
	}
	return d.Drag(shapes).Resize(boxes, c, dx, dy)
}

// fitResize cuts a step of dx columns and dy rows for the given corner of
// the boxes down to what all of them can take.
func (d *Document) fitResize(boxes []*Box, c Corner, dx, dy int) (int, int) {
	for _, b := range boxes {
		r := b.Rect
		if c.left() {
			dx = min(max(dx, -r.X), r.W-2)
		} else {
			dx = min(max(dx, -(r.W-2)), d.w-1-r.Right())
		}
		if c.top() {
			dy = min(max(dy, -r.Y), r.H-2)
		} else {
			dy = min(max(dy, -(r.H-2)), d.h-1-r.Bottom())
		}
	}
	return dx, dy
}

// resize moves the given corner of every one of the boxes by dx columns and
// dy rows, whatever that makes of them.
func resize(boxes []*Box, c Corner, dx, dy int) {
	for _, b := range boxes {
		if c.left() {
			b.Rect.X, b.Rect.W = b.Rect.X+dx, b.Rect.W-dx
		} else {
			b.Rect.W += dx
		}
		if c.top() {
			b.Rect.Y, b.Rect.H = b.Rect.Y+dy, b.Rect.H-dy
		} else {
			b.Rect.H += dy
		}
	}
}

// MoveLinePoint moves point i of the line, an end or a corner, by dx columns
// and dy rows, and returns where that point is in l.Points afterwards. The
// rest of the line follows so that every segment stays straight:
//
//   - a segment that the point moves along gets longer or shorter;
//   - a segment that the point moves across is carried along, which moves
//     the point at its other end the same way;
//   - the end of a straight line moved off the line's row or column gives
//     the line a corner, as if it had been drawn to there;
//   - a segment shrunk to nothing goes, and with it the corner it led to.
//
// A step that cannot be taken in full is cut down to the longest that can.
// If none can, because the point would leave the canvas or the line would
// be left without length, the line is unchanged and the error says why.
//
// An end attached to a box slides along the side it is on when it is moved
// that way, as far as the last cell before the corner, and the line is
// routed again from where the end now is. Moved any other way it comes off
// the box, as does an end that another point's move takes off its side.
func (d *Document) MoveLinePoint(l *Line, i, dx, dy int) (int, error) {
	if i < 0 || i >= len(l.Points) {
		return i, ErrLineShape
	}
	if at, slid, err := d.slideEnd(l, i, dx, dy); slid {
		return at, err
	}
	var firstErr error
	for n := max(abs(dx), abs(dy)); n >= 1; n-- {
		pts, at := movePoint(l.Points, i, min(max(dx, -n), n), min(max(dy, -n), n))
		err := d.checkLine(pts)
		if err == nil {
			l.Points = pts
			d.settle(l)
			return at, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return i, firstErr
}

// slideEnd moves point i of the line along the side of the box it is
// attached to, if it is an attached end and dx, dy is a move along that
// side; slid is false if it is not, and nothing is changed. The end stops
// at the last cell before the corner.
func (d *Document) slideEnd(l *Line, i, dx, dy int) (at int, slid bool, err error) {
	e := 0
	switch i {
	case 0:
	case len(l.Points) - 1:
		e = 1
	default:
		return i, false, nil
	}
	a := l.Ends[e].Attach
	b := d.Box(a.Box)
	if b == nil {
		return i, false, nil
	}
	along, across := dx, dy
	if a.Side == East || a.Side == West {
		along, across = dy, dx
	}
	if along == 0 || across != 0 {
		return i, false, nil
	}
	n := a.length(b)
	pos := min(max(a.Offset, 0), n-1)
	lo, hi := span(n, pos)
	to := min(max(pos+along, lo), hi)
	if to == pos {
		return i, true, ErrSideEnd
	}
	l.Ends[e].Attach.Offset = to
	pts, ok := d.rerouteVia(l, l.Points)
	if !ok {
		l.Ends[e].Attach = a
		return i, true, ErrOutside
	}
	l.Points = pts
	return e * (len(pts) - 1), true, nil
}

// movePoint returns the points of a line with point i moved by dx, dy and
// the rest following, and the new index of the moved point. The result may
// not be a valid line; pts is not modified.
func movePoint(pts []Point, i, dx, dy int) ([]Point, int) {
	out := append([]Point(nil), pts...)
	out[i].X, out[i].Y = out[i].X+dx, out[i].Y+dy
	if len(pts) == 2 {
		// A straight line: the other end stays, and a corner appears where
		// the old direction, kept from the fixed end, meets the moved end.
		fixed, moved := out[1-i], out[i]
		if moved.X != fixed.X && moved.Y != fixed.Y {
			corner := Point{X: fixed.X, Y: moved.Y}
			if pts[0].Y == pts[1].Y {
				corner = Point{X: moved.X, Y: fixed.Y}
			}
			if i == 0 {
				return []Point{moved, corner, fixed}, 0
			}
			return []Point{fixed, corner, moved}, 2
		}
		return out, i
	}
	// The neighbour at the other end of a segment goes along with any
	// movement across that segment.
	for _, j := range []int{i - 1, i + 1} {
		if j < 0 || j >= len(pts) {
			continue
		}
		if pts[i].Y == pts[j].Y {
			out[j].Y += dy
		} else {
			out[j].X += dx
		}
	}
	return tidyPoints(out, i)
}

// tidyPoints removes points that no longer do anything: one that sits on
// the point before it, and one that lies between its neighbours on a
// straight stretch. keep is the index of a point to follow; its new index
// is returned, which is the nearest point left if it was removed itself.
func tidyPoints(pts []Point, keep int) ([]Point, int) {
	var out []Point
	at := 0
	for i, p := range pts {
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
		if i == keep {
			at = len(out) - 1
		}
	}
	for i := 1; i < len(out)-1; {
		a, b, c := out[i-1], out[i], out[i+1]
		through := (a.Y == b.Y && b.Y == c.Y && (a.X < b.X) == (b.X < c.X)) ||
			(a.X == b.X && b.X == c.X && (a.Y < b.Y) == (b.Y < c.Y))
		if !through {
			i++
			continue
		}
		out = append(out[:i], out[i+1:]...)
		switch {
		case at > i:
			at--
		case at == i && abs(b.X-a.X)+abs(b.Y-a.Y) <= abs(c.X-b.X)+abs(c.Y-b.Y):
			at-- // it was nearer the point before it
		}
	}
	return out, at
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
