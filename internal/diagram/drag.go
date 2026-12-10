package diagram

import (
	"maps"
	"runtime"
	"slices"
	"sync/atomic"
)

// Drag is a change to the place or size of shapes that is made in steps and
// can be taken back: the editor's move and resize. The lines attached to
// the boxes that change follow them at every step.
//
// A line that follows is routed from the route it had when the drag began,
// not from the one the last step left it with. Where the boxes end up is
// therefore all that matters, not how they got there: a box taken away and
// brought back has its lines exactly as they were.
type Drag struct {
	d       *Document
	shapes  []Shape
	restore func()
	// lines are the lines that had an end attached to a box at the start,
	// which are the ones a change to a box can change.
	lines []*Line
	// routes holds the route every one of them had then.
	routes map[*Line][]Point
	// held says where their attached ends were.
	held map[*Line][2]heldEnd
	// together holds the lines that each of them ran along then, for two
	// cells or more: lines drawn to branch from each other, which may go
	// on sharing cells. From any other line a line is kept apart.
	together map[*Line]map[*Line]bool
	// dx and dy are how far Move has taken the shapes so far.
	dx, dy int
	// Behind is how many of the lines that the last step taken has routed
	// pass behind a box: lines that have no way round.
	Behind int
	// behindNow counts them for the step being tried.
	behindNow int
	// Squeezed is set by a step that was cut short because a line attached
	// to a box had no cell left to leave it through, at the canvas edge.
	Squeezed bool
	// Tied is set by a step that had nothing to take anywhere: the shapes
	// are all lines of a group that boxes outside it hold at both ends.
	Tied bool
	// stuck is the line that the last step to fail had no route for.
	stuck *Line
	// neat makes Scale keep straight lines straight, as Arrange does (see
	// straighten). It is set for the shapes that Tidy resizes.
	neat bool
	// scaled is what Scale goes by, once it has been called.
	scaled *scaling
	// hints holds, for the lines that Scale takes along, the route each
	// had when the drag began as it is in the frame the shapes have now.
	// Such a line is routed from that instead of from its old route.
	hints map[*Line][]Point
	// rerouted are the lines that the step being tried has taken round a
	// box (see detour).
	rerouted []*Line
	// ahead is where the steps that are worked out before they are asked
	// for are kept, and nil for a drag that has none (see Ahead).
	ahead *ahead
	// halt is set on a drag that works out a step ahead. Once what it
	// points to is set, the step is no longer wanted, and is not made.
	halt *atomic.Bool
}

// heldEnd is where an attached end of a line was when a drag began: how it
// was attached, its cell, which corner of its side that was, if it was one
// (-1 the first, 1 the last), and whether its side faced the other end of
// the line.
type heldEnd struct {
	attach Attach
	cell   Point
	corner int
	faced  bool
}

// Drag starts a change to the given shapes, which are shapes of the
// document.
func (d *Document) Drag(shapes []Shape) *Drag {
	g := &Drag{d: d, shapes: shapes, routes: map[*Line][]Point{}, held: map[*Line][2]heldEnd{}, together: map[*Line]map[*Line]bool{}}
	touched := append([]Shape(nil), shapes...)
	// Every line with the area it takes up and its straight parts, worked
	// out once: each is looked at with every other.
	type laid struct {
		l     *Line
		area  Rect
		parts []track
	}
	var all []laid
	for _, s := range d.shapes {
		if l, ok := s.(*Line); ok {
			all = append(all, laid{l, l.Bounds(), tracksOf(l.Points)})
		}
	}
	for _, mine := range all {
		l := mine.l
		if d.Box(l.Ends[0].Attach.Box) == nil && d.Box(l.Ends[1].Attach.Box) == nil {
			continue
		}
		g.lines = append(g.lines, l)
		g.routes[l] = append([]Point(nil), l.Points...)
		g.together[l] = map[*Line]bool{}
		// Two lines that run together have cells in common, so only the
		// ones whose areas meet are looked at part by part.
		for _, other := range all {
			if other.l != l && mine.area.Overlaps(other.area) && tracksTogether(mine.parts, other.parts) {
				g.together[l][other.l] = true
			}
		}
		var held [2]heldEnd
		for e, end := range l.Ends {
			if b := d.Box(end.Attach.Box); b != nil {
				held[e].attach = end.Attach
				held[e].cell = end.Attach.Cell(b)
				held[e].faced = faces(end.Attach.Side, b.Rect, d.toward(l, e, l.Points))
				switch end.Attach.Offset {
				case 0:
					held[e].corner = -1
				case end.Attach.length(b) - 1:
					held[e].corner = 1
				}
			}
		}
		g.held[l] = held
		touched = append(touched, l)
	}
	g.restore = Remember(touched)
	return g
}

// Cancel puts the shapes, and the lines that followed them, back the way
// they were when the drag began.
func (g *Drag) Cancel() {
	g.unforeseen()
	g.restore()
}

// Mark returns a function that puts the shapes, the lines that follow
// them and the drag itself back the way they are now, so that a step taken
// afterwards is as if it had not been taken. It is for a step that is of
// use only if it goes all the way. Taking the same step back again would
// not do: where the shapes started is as the user drew it, which is not
// always how a step leaves the lines of shapes that are in that place.
func (g *Drag) Mark() (back func()) {
	shapes := Remember(append(slices.Clone(g.shapes), shapesOf(g.lines)...))
	dx, dy, behind, scaled := g.dx, g.dy, g.Behind, g.scaled
	var frame Rect
	if scaled != nil {
		frame = scaled.now
	}
	return func() {
		shapes()
		g.dx, g.dy, g.Behind, g.scaled = dx, dy, behind, scaled
		if scaled != nil {
			scaled.now = frame
		}
	}
}

// Move moves the shapes together by dx columns and dy rows, or as far that
// way as they can all go, and returns how far they went. No shape leaves
// the canvas, and they keep their places relative to each other.
//
// Lines attached to boxes that move:
//
//   - A line with an end on a box that moves and the other on a box that
//     does not stays attached to both and is routed again, whether or not
//     it is one of the shapes.
//   - So is a line with one end on a box that moves and the other free; the
//     free end stays where it is. If the line is one of the shapes, it goes
//     along whole instead.
//   - A line with both ends on boxes that move goes along as it is.
//   - A line that is one of the shapes, with no end on a box that moves,
//     is moved on its own: it comes off the boxes it is attached to. That
//     is how a line is taken off its boxes.
//   - Not so a line that is in a group: it is moved because its group is,
//     and stays attached like any other line. With one end on a box that
//     does not move and the other free, it is routed again, and its free
//     end goes along with the shapes. With both ends on boxes that do not
//     move it stays as it is.
//
// A line that is routed again has its ends turned to the sides of their
// boxes that face each other, where a box has gone past the other (see
// face).
//
// Any other line with an end on a box stays as it is unless a box that
// moves lies on it; then it goes round that box for as long as the box is
// in its way. The same holds for a line that goes along as it is and is
// taken across a box that does not move.
func (g *Drag) Move(dx, dy int) (int, int) {
	g.Squeezed, g.Tied = false, false
	m := g.sort()
	area := g.extent(m)
	if area.Empty() {
		g.Tied = true
		return 0, 0
	}
	dx, dy = g.d.fit(area, dx, dy)
	for n := max(abs(dx), abs(dy)); n > 0; n-- {
		sx, sy := min(max(dx, -n), n), min(max(dy, -n), n)
		if g.step(m, sx, sy) {
			return sx, sy
		}
		g.Squeezed = true
	}
	return 0, 0
}

// roles is what a move does with the shapes and the lines of the drawing.
type roles struct {
	// moving names the boxes that are moved, and rigid holds everything
	// that goes along as it is: the shapes of the drag but for the lines
	// that are routed again, and the lines that are taken along with their
	// boxes.
	moving map[ID]bool
	rigid  []Shape
	// The lines that are routed again, those of them that have a free end
	// which goes along, the ones that come off their boxes, the ones that
	// go along as they are and the ones that stay.
	follow, tethered, loose, along, still []*Line
	// changed are the lines that a step may leave different, and at says
	// where among the shapes of the drawing each line is.
	changed []Shape
	at      map[*Line]int
}

// sort says what a move does with each shape, as the drawing is now.
func (g *Drag) sort() *roles {
	m := &roles{moving: map[ID]bool{}, at: map[*Line]int{}}
	picked := map[*Line]bool{}
	for _, s := range g.shapes {
		switch s := s.(type) {
		case *Box:
			m.moving[s.id] = true
			m.rigid = append(m.rigid, s)
		case *Line:
			picked[s] = true
		default:
			m.rigid = append(m.rigid, s)
		}
	}
	for i, s := range g.d.shapes {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		m.at[l] = i
		moves, stays, free := 0, 0, 0
		for _, end := range l.Ends {
			switch {
			case g.d.Box(end.Attach.Box) == nil:
				free++
			case m.moving[end.Attach.Box]:
				moves++
			default:
				stays++
			}
		}
		_, known := g.routes[l]
		switch {
		case moves == 0 && !picked[l]:
			if stays > 0 && known {
				m.still = append(m.still, l)
			}
		case moves == 0 && stays > 0 && l.Group() != 0:
			if free > 0 {
				m.follow, m.tethered = append(m.follow, l), append(m.tethered, l)
			} else if known {
				m.still = append(m.still, l)
			}
		case moves == 0:
			m.rigid = append(m.rigid, l)
			if stays > 0 {
				m.loose = append(m.loose, l)
			}
		case stays > 0, free > 0 && !picked[l]:
			m.follow = append(m.follow, l)
		default:
			m.rigid = append(m.rigid, l)
			if known {
				m.along = append(m.along, l)
			}
		}
	}
	m.changed = shapesOf(slices.Concat(m.follow, m.along, m.still, m.loose))
	return m
}

// extent returns the area that has to stay on the canvas when the shapes
// are moved, which is empty if there is nothing to move.
func (g *Drag) extent(m *roles) Rect {
	// How far the shapes can go is a matter of where they are, not of the
	// way round a box that a line among them is taking just now.
	detours := Remember(shapesOf(m.along))
	g.plain(m.along, g.dx, g.dy)
	area := Extent(m.rigid)
	for _, l := range m.tethered {
		// The free end has to stay on the canvas too.
		p := g.d.freeEnd(l, shifted(g.routes[l], g.dx, g.dy))
		if cell := (Rect{X: p.X, Y: p.Y, W: 1, H: 1}); area.Empty() {
			area = cell
		} else {
			area = union(area, cell)
		}
	}
	detours()
	return area
}

// step takes the shapes sx columns and sy rows further, which is a way
// they can go without leaving the canvas, and reports whether it could:
// every line that follows has a route there. If that was worked out ahead
// (see Ahead), it is not worked out again.
func (g *Drag) step(m *roles, sx, sy int) bool {
	to := [2]int{g.dx + sx, g.dy + sy}
	if o := g.foreseen(to); o != nil {
		return g.take(m, o, sx, sy)
	}
	ok := g.try(m, sx, sy)
	g.learned(to, m, ok)
	return ok
}

// try is step for a step that has to be worked out. What it leaves, and
// whether there is a way, depends on where the step ends and not on where
// it began: a step that fails leaves everything as it was, and one that
// does not leaves each line that it changes with a route worked out from
// the one it had when the drag began.
func (g *Drag) try(m *roles, sx, sy int) bool {
	if g.halt != nil && g.halt.Load() {
		return false // worked out ahead, and no longer wanted
	}
	back := Remember(m.changed)
	g.behindNow, g.rerouted = 0, g.rerouted[:0]
	shift(m.rigid, sx, sy)
	// The lines that come off their boxes do so before the others are
	// routed, which keep apart from where a line leaves its box.
	g.letGo(m)
	g.plain(m.along, g.dx+sx, g.dy+sy)
	g.plain(m.still, 0, 0)
	g.tether(m, g.dx+sx, g.dy+sy)
	g.reset(m.follow)
	g.face(m.follow)
	stays := func(b *Box) bool { return !m.moving[b.id] }
	moves := func(b *Box) bool { return m.moving[b.id] }
	if g.follow(m.follow) && g.detour(m.along, stays) && g.detour(m.still, moves) {
		g.dx, g.dy, g.Behind = g.dx+sx, g.dy+sy, g.behindNow
		return true
	}
	shift(m.rigid, -sx, -sy)
	back()
	return false
}

// letGo takes the lines that come off their boxes off them.
func (g *Drag) letGo(m *roles) {
	for _, l := range m.loose {
		for e := range l.Ends {
			if !m.moving[l.Ends[e].Attach.Box] {
				l.Ends[e].Attach = Attach{}
			}
		}
	}
}

// tether sets the routes that the lines with a free end which goes along
// are routed from, for the shapes x columns and y rows from where they
// were when the drag began.
func (g *Drag) tether(m *roles, x, y int) {
	g.hints = map[*Line][]Point{}
	for _, l := range m.tethered {
		g.hints[l] = shifted(g.routes[l], x, y)
	}
}

// Resize moves the given corner of every one of the boxes, which are among
// the shapes of the drag, by dx columns and dy rows, the opposite corner
// staying where it is, and returns how far the corners went. The step is
// cut down to what all of them can take: none becomes smaller than 2 by 2
// or leaves the canvas, so boxes resized together change by the same
// amount.
//
// Every line attached to one of the boxes follows. Its end stays on the
// same side, unless that no longer faces the other end of the line (see
// face), and on the cell it was on when the drag began for as long as
// that cell is on the side between the corners; otherwise on the nearest
// cell that is, so a corner coming closer pushes the end along in front of
// it. A straight line into a box therefore stays straight while the box
// grows around it. An end that was on a corner stays on that corner unless
// the corner moves away from it. The line is routed again from where the
// end is.
//
// Any other line with an end on a box stays as it is unless one of the
// boxes lies on it; then it goes round that box.
func (g *Drag) Resize(boxes []*Box, c Corner, dx, dy int) (int, int) {
	g.unforeseen()
	g.Squeezed = false
	if len(boxes) == 0 {
		return 0, 0
	}
	changing := map[ID]bool{}
	for _, b := range boxes {
		changing[b.id] = true
	}
	var follow, still []*Line
	for _, s := range g.d.shapes {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		if _, known := g.routes[l]; changing[l.Ends[0].Attach.Box] || changing[l.Ends[1].Attach.Box] {
			follow = append(follow, l)
		} else if known {
			still = append(still, l)
		}
	}

	routed := shapesOf(slices.Concat(follow, still))
	dx, dy = g.d.fitResize(boxes, c, dx, dy)
	for n := max(abs(dx), abs(dy)); n > 0; n-- {
		sx, sy := min(max(dx, -n), n), min(max(dy, -n), n)
		back := Remember(routed)
		g.behindNow = 0
		resize(boxes, c, sx, sy)
		g.reset(follow)
		g.hold(follow, changing)
		g.face(follow)
		g.plain(still, 0, 0)
		if g.follow(follow) && g.detour(still, func(b *Box) bool { return changing[b.id] }) {
			g.Behind = g.behindNow
			return sx, sy
		}
		resize(boxes, c, -sx, -sy)
		back()
		g.Squeezed = true
	}
	return 0, 0
}

// hold puts the ends of the lines that are attached to the boxes named in
// changing where they belong on their sides now that the boxes have another
// size: as near as can be to where they were when the drag began.
func (g *Drag) hold(lines []*Line, changing map[ID]bool) {
	for _, l := range lines {
		for e := range l.Ends {
			a := &l.Ends[e].Attach
			b := g.d.Box(a.Box)
			if b == nil || !changing[a.Box] {
				continue
			}
			was, ok := g.held[l]
			if !ok {
				was[e] = heldEnd{cell: a.Cell(b)}
			}
			n, at := a.length(b), was[e].cell.Y-b.Rect.Y
			if a.Side == North || a.Side == South {
				at = was[e].cell.X - b.Rect.X
			}
			switch lo, hi := span(n, n/2); {
			case at >= lo && at <= hi:
				a.Offset = at
			case was[e].corner < 0 && at <= 0:
				a.Offset = 0
			case was[e].corner > 0 && at >= n-1:
				a.Offset = n - 1
			default:
				a.Offset = min(max(at, lo), hi)
			}
		}
	}
}

// reset attaches the ends of the lines the way they were attached when the
// drag began.
func (g *Drag) reset(lines []*Line) {
	for _, l := range lines {
		for e := range l.Ends {
			if was := g.held[l][e]; was.attach.Box != 0 {
				l.Ends[e].Attach = was.attach
			}
		}
	}
}

// face turns the ends of the lines to the sides of their boxes that face
// the other end of the line, where the side an end is on no longer does: a
// box that has gone past the box at the other end of a line has the line on
// its other side.
//
// An end stays on its side for as long as that side faces the other end,
// which is the box there, or the cell of an end that is free. If it never
// did, the line was drawn to go round and is left to. Otherwise the end
// goes to the side that does face the other end; of two that do, to the one
// that has more room in front of it. On its new side it is level with the
// other end where that is between the corners of the side, and in the
// middle of the side otherwise, or as near to that as it can be without
// taking a cell that another line is attached to.
func (g *Drag) face(lines []*Line) {
	var turned []lineEnd
	for _, l := range lines {
		for e := range l.Ends {
			a := &l.Ends[e].Attach
			b := g.d.Box(a.Box)
			if b == nil || a.Inside || a.Box == l.Ends[1-e].Attach.Box || !g.held[l][e].faced {
				continue
			}
			to := g.d.toward(l, e, g.hint(l))
			if faces(a.Side, b.Rect, to) {
				continue
			}
			best := facing(b.Rect, to, a.Side.opposite())
			if best == 0 {
				continue // the boxes overlap: no side faces the other end
			}
			a.Side = best
			a.Offset = a.length(b) / 2
			turned = append(turned, lineEnd{l, e})
		}
	}
	g.d.seat(turned, func(m *Line) []Point {
		if was, ok := g.routes[m]; ok {
			return was
		}
		return m.Points
	}, g.hint, nil)
}

// lineEnd names one end of a line.
type lineEnd struct {
	l *Line
	e int
}

// facing returns the side of box r that faces the area to, or 0 if none
// does, which is when the two overlap. Of two sides that do, it is the one
// with more room in front of it, a row counting for two columns since a
// cell is about twice as tall as wide, and of two with as much room the
// side first, if it is one of them.
func facing(r, to Rect, first Dir) Dir {
	best, room := Dir(0), -1
	for _, side := range []Dir{first, East, West, South, North} {
		if !faces(side, r, to) {
			continue
		}
		var free int
		switch side {
		case East:
			free = to.X - r.Right()
		case West:
			free = r.X - to.Right()
		case South:
			free = 2 * (to.Y - r.Bottom())
		case North:
			free = 2 * (r.Y - to.Bottom())
		}
		if free > room {
			best, room = side, free
		}
	}
	return best
}

// seat gives each of the ends in turned, which has just been put on a side
// of its box, its cell on that side: level with the other end where that
// is between the corners of the side, and in the middle of the side
// otherwise, or as near to that as it can be without taking a cell that
// another line is attached to. Two ends of one line on sides that face
// each other go where the line between them is straight, if the sides
// have a row or column in common.
//
// routeOf is the route to go by for which way another line leaves its
// box, and hint the route of a line of turned whose other end is free,
// which says where that end is. busy is nil, or holds the cells of the
// borders that are not to be taken: every one that a line is attached to,
// and whatever others there are reasons to pass over. With those given,
// the only lines looked at are the ones on the boxes of turned, for which
// way they go.
func (d *Document) seat(turned []lineEnd, routeOf, hint func(*Line) []Point, busy map[Point]bool) {
	if len(turned) == 0 {
		return
	}
	waiting := map[lineEnd]bool{}
	for _, t := range turned {
		waiting[t] = true
	}

	// The cells that lines are attached to, without the ends still to be
	// given one, and which way along each side of a box the lines on it
	// go on the whole: 1 for right or down, -1 for left or up. An end that
	// finds its cell taken goes to the other side of it, where it does not
	// have to cross the line that is there.
	type side struct {
		box ID
		dir Dir
	}
	taken, lean := maps.Clone(busy), map[side]int{}
	if taken == nil {
		taken = map[Point]bool{}
	}
	take := func(m *Line, e int) {
		a := m.Ends[e].Attach
		b := d.Box(a.Box)
		at := a.Cell(b)
		taken[at] = true
		to := d.toward(m, e, routeOf(m))
		switch upright := a.Side == North || a.Side == South; {
		case a.Inside:
		case upright && to.X > at.X, !upright && to.Y > at.Y:
			lean[side{a.Box, a.Side}]++
		case upright && to.Right() < at.X, !upright && to.Bottom() < at.Y:
			lean[side{a.Box, a.Side}]--
		}
	}
	mine := map[ID]bool{}
	for _, t := range turned {
		mine[t.l.Ends[t.e].Attach.Box] = true
	}
	for _, s := range d.shapes {
		if m, ok := s.(*Line); ok {
			for e, at := range m.Ends {
				if busy != nil && !mine[at.Attach.Box] {
					continue
				}
				if d.Box(at.Attach.Box) != nil && !waiting[lineEnd{m, e}] {
					take(m, e)
				}
			}
		}
	}
	for _, t := range turned {
		if !waiting[t] {
			continue // given a cell along with its other end
		}
		a := &t.l.Ends[t.e].Attach
		b := d.Box(a.Box)
		n := a.length(b)
		lo, hi := span(n, n/2)
		upright := a.Side == North || a.Side == South
		base := b.Rect.Y
		if upright {
			base = b.Rect.X
		}

		// Both ends of a line that have turned to face each other go
		// where the line between them is straight, if their sides have a
		// row or column in common.
		far := lineEnd{t.l, 1 - t.e}
		fa := &far.l.Ends[far.e].Attach
		if fb := d.Box(fa.Box); waiting[far] && fa.Side == a.Side.opposite() {
			fn := fa.length(fb)
			flo, fhi := span(fn, fn/2)
			fbase := fb.Rect.Y
			if upright {
				fbase = fb.Rect.X
			}
			from, to := max(base+lo, fbase+flo), min(base+hi, fbase+fhi)
			middle, placed := (from+to)/2, false
			step := 1
			if lean[side{a.Box, a.Side}]+lean[side{fa.Box, fa.Side}] > 0 {
				step = -1
			}
		straight:
			for away := 0; away <= to-from; away++ {
				for _, at := range [2]int{middle + away*step, middle - away*step} {
					a.Offset, fa.Offset = at-base, at-fbase
					if at >= from && at <= to && !taken[a.Cell(b)] && !taken[fa.Cell(fb)] {
						placed = true
						break straight
					}
				}
			}
			if placed {
				take(t.l, t.e)
				take(far.l, far.e)
				delete(waiting, t)
				delete(waiting, far)
				continue
			}
			a.Offset, fa.Offset = n/2, fn/2
		}

		// Where the other end is, along this side.
		other := d.toward(t.l, t.e, hint(t.l))
		if fb := d.Box(fa.Box); fb != nil {
			p := fa.Cell(fb)
			other = Rect{X: p.X, Y: p.Y, W: 1, H: 1}
		}
		level := other.Y - base
		if upright {
			level = other.X - base
		}
		first := min(max(n/2, lo), hi)
		if level >= lo && level <= hi {
			first = level
		}
		a.Offset = first
		step := 1
		if lean[side{a.Box, a.Side}] > 0 {
			step = -1
		}
	search:
		for away := 0; away < n; away++ {
			for _, at := range [2]int{first + away*step, first - away*step} {
				a.Offset = at
				if at >= lo && at <= hi && !taken[a.Cell(b)] {
					break search
				}
				a.Offset = first
			}
		}
		take(t.l, t.e)
		delete(waiting, t)
	}
}

// giveWay moves each attached end of l that has no way out of its box to a
// cell that has one. hint is the route to go by for where a free end of l
// is.
//
// An attached end leaves its box through the cell next to it, straight out
// from the side. A box in the line's way that lies on that cell, as one
// does that the box at the end has been put right against, leaves the line
// no route in sight from there, however much room there is round the two
// boxes. Such an end gives way. It goes to the nearest cell of its side
// that the line can leave through, the one towards the other end of the
// line of two that are as near. If the side has none it goes to another
// side, as near to the middle of that as it can be: the side next to its
// own that is nearer the other end of the line, then the other one next to
// it, then the far side.
//
// The end is never put on a corner, on a cell that another line is
// attached to, or where the cell beside the box is off the canvas or in
// the box at the other end of the line. An end whose box has no such cell
// stays where it is, and so does an end attached from inside, and one that
// has only the box at the other end of the line on its way out (see
// course.tucked).
func (d *Document) giveWay(l *Line, hint []Point) {
	if len(hint) < 2 {
		return
	}
	var walls []*Box
	shut := func(p Point) bool {
		for _, x := range walls {
			if x.Rect.Contains(p) {
				return true
			}
		}
		return false
	}
	for e := range l.Ends {
		a := &l.Ends[e].Attach
		b := d.Box(a.Box)
		if b == nil || a.Inside {
			continue
		}
		if walls == nil {
			if walls = d.walls(l, hint); len(walls) == 0 {
				return
			}
		}
		at := a.Cell(b)
		if !shut(at.to(a.Side)) {
			continue
		}
		taken := map[Point]bool{}
		for _, s := range d.shapes {
			if m, ok := s.(*Line); ok {
				for f, end := range m.Ends {
					if end.Attach.Box == a.Box && (m != l || f != e) {
						taken[end.Attach.Cell(b)] = true
					}
				}
			}
		}
		far := d.Box(l.Ends[1-e].Attach.Box)
		// seat puts the end on the cell of the given side that is nearest
		// to offset want and has a way out, the lower of two that are as
		// near if low is set, and reports whether there is one.
		seat := func(side Dir, want int, low bool) bool {
			c := Attach{Box: a.Box, Side: side}
			n := c.length(b)
			for away := 0; away < n; away++ {
				both := [2]int{want + away, want - away}
				if low {
					both = [2]int{want - away, want + away}
				}
				for _, c.Offset = range both {
					if c.Offset < 1 || c.Offset > n-2 || taken[c.Cell(b)] {
						continue
					}
					out := c.Cell(b).to(side)
					if d.Bounds().Contains(out) && !shut(out) && (far == nil || !far.Rect.Contains(out)) {
						*a = c
						return true
					}
				}
			}
			return false
		}
		to := d.toward(l, e, hint)
		// Whether the other end of the line is to the left of the end,
		// and whether it is above it.
		left, above := 2*to.X+to.W <= 2*at.X, 2*to.Y+to.H <= 2*at.Y
		sides := [4]Dir{a.Side, East, West, a.Side.opposite()}
		switch upright := a.Side == North || a.Side == South; {
		case upright && left:
			sides[1], sides[2] = West, East
		case !upright && above:
			sides[1], sides[2] = North, South
		case !upright:
			sides[1], sides[2] = South, North
		}
		for i, side := range sides {
			want := a.Offset
			if i > 0 {
				want = Attach{Side: side}.length(b) / 2
			}
			low := above
			if side == North || side == South {
				low = left
			}
			if seat(side, want, low) {
				break
			}
		}
	}
}

// toward returns what end e of l has in front of it at the far end of the
// line: the box that the other end is attached to, or just the cell that
// end is on if it is free, in which case it is where the route pts has it,
// or attached from inside its box.
func (d *Document) toward(l *Line, e int, pts []Point) Rect {
	other := l.Ends[1-e].Attach
	b := d.Box(other.Box)
	if b != nil && !other.Inside {
		return b.Rect
	}
	p := pts[0]
	if e == 0 {
		p = pts[len(pts)-1]
	}
	if b != nil {
		p = other.Cell(b)
	}
	return Rect{X: p.X, Y: p.Y, W: 1, H: 1}
}

// faces reports whether the given side of box r faces the area to: all of
// it lies beyond that side.
func faces(side Dir, r, to Rect) bool {
	switch side {
	case East:
		return to.X > r.Right()
	case West:
		return to.Right() < r.X
	case South:
		return to.Y > r.Bottom()
	case North:
		return to.Bottom() < r.Y
	}
	return false
}

// follow routes the lines again for where their boxes are now, one after
// the other, each keeping apart from the ones before it. It reports false,
// with some of the lines changed, if one of them has no route.
func (g *Drag) follow(lines []*Line) bool {
	// The ones still to come have no route to keep apart from yet. They
	// are put where they were when the drag began, so that their free
	// ends, which do count, are where they belong whatever the last step
	// did.
	waiting := map[*Line]bool{}
	for _, l := range lines {
		waiting[l] = true
		if was := g.hint(l); was != nil {
			l.Points = append([]Point(nil), was...)
		}
	}
	// Every end has its cell before the first line is routed, since a
	// line keeps apart from where the others leave their boxes.
	for _, l := range lines {
		g.d.giveWay(l, l.Points)
	}
	for _, l := range lines {
		if g.halt != nil {
			if g.halt.Load() {
				return false // worked out ahead, and no longer wanted
			}
			// What is worked out ahead gives way to what is asked for
			// now, a key or the screen, which may have no processor of
			// its own.
			runtime.Gosched()
		}
		hint := g.hint(l)
		if hint == nil {
			hint = l.Points
		}
		delete(waiting, l)
		pts, ok := g.d.rerouteVia(l, hint, g.apart(l, hint, waiting)...)
		if !ok {
			g.stuck = l
			return false
		}
		g.put(l, pts)
	}
	return true
}

// hint returns the route that l is routed again from: the one it had when
// the drag began, or that route as the shapes have taken it along, if it
// is one of them and has a free end that goes with them, or nil if the
// drag knows of none. A free end of the line is where this route has it.
func (g *Drag) hint(l *Line) []Point {
	if pts, ok := g.hints[l]; ok {
		return pts
	}
	return g.routes[l]
}

// apart returns what a route for l, which is on the route on so far,
// should keep apart from (see Document.apart): the other lines, but for
// the ones it ran along when the drag began. The ones that are waiting for a route themselves count only
// for where they leave their boxes.
func (g *Drag) apart(l *Line, on []Point, waiting map[*Line]bool) []keep {
	return g.d.apart(l, on,
		func(m *Line) bool { return g.together[l][m] },
		func(m *Line) bool { return waiting[m] })
}

// put gives l the route it has been found, and counts it if that route
// passes behind a box.
func (g *Drag) put(l *Line, route []Point) {
	l.Points = route
	if g.d.behind(l, route) > 0 {
		g.behindNow++
	}
}

// plain puts each of the lines on the route it had when the drag began,
// taken along by dx columns and dy rows, with its ends attached the way
// they were then: an end that an earlier step has made give way to a box
// (see giveWay) is back on its cell.
func (g *Drag) plain(lines []*Line, dx, dy int) {
	for _, l := range lines {
		l.Points = shifted(g.routes[l], dx, dy)
	}
	g.reset(lines)
}

// shifted returns a copy of the route pts that is dx columns and dy rows
// further on.
func shifted(pts []Point, dx, dy int) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = Point{p.X + dx, p.Y + dy}
	}
	return out
}

// freeEnd returns the end of the route pts of l that is free, l being a
// line with its other end on a box.
func (d *Document) freeEnd(l *Line, pts []Point) Point {
	if d.Box(l.Ends[0].Attach.Box) != nil {
		return pts[len(pts)-1]
	}
	return pts[0]
}

// detour routes again each of the lines that passes behind one of the
// boxes that across returns true for, so that it goes round. They are the
// boxes that the drag takes across the line, or the line across them; what
// a line was drawn behind and stays behind is left alone. It reports
// false, with some of the lines changed, if one of them has no route.
func (g *Drag) detour(lines []*Line, across func(*Box) bool) bool {
	if len(lines) == 0 {
		return true
	}
	var boxes []*Box
	for _, x := range g.d.Boxes() {
		if across(x) {
			boxes = append(boxes, x)
		}
	}
	for _, l := range lines {
		// Few lines pass behind one of the boxes at all, and only for
		// those does it matter whether the box is in the line's way.
		hit := false
		var walls []*Box
		for _, x := range boxes {
			if hit || cellsBehind(l.Points, x.Rect) == 0 {
				continue
			}
			if walls == nil {
				walls = g.d.walls(l, l.Points)
			}
			hit = slices.Contains(walls, x)
		}
		if !hit {
			continue
		}
		g.rerouted = append(g.rerouted, l)
		g.d.giveWay(l, l.Points)
		pts, ok := g.d.rerouteVia(l, l.Points, g.apart(l, l.Points, nil)...)
		if !ok {
			g.stuck = l
			return false
		}
		g.put(l, pts)
	}
	return true
}

func shapesOf(lines []*Line) []Shape {
	out := make([]Shape, len(lines))
	for i, l := range lines {
		out[i] = l
	}
	return out
}
