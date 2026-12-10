package diagram

import "slices"

// Scaling is resizing several shapes as one. The area they take up
// together, their frame, is given another size by one of its corners, the
// opposite corner staying where it is, and every shape keeps its place in
// the frame in proportion: a box half way across is still half way across,
// and is as much wider as the frame is.
//
// Like the other changes a Drag makes, a step is worked out from how
// things were when the drag began and not from what the last step left.
// Only the frame matters, not how it got to be what it is: a frame made
// smaller and brought back has every shape exactly where it was, whatever
// the rounding to whole cells did on the way, and the lines that follow
// are on the routes they had, as they are when a box is moved away and
// back.

// scaling is what Scale keeps of the shapes as they were when it was first
// called.
type scaling struct {
	// frame is the area the shapes took up then, and now the one they are
	// in at present.
	frame, now Rect
	rects      map[*Box]Rect
	ats        map[*Text]Point
	// routes are the routes of the lines among the shapes.
	routes map[*Line][]Point
}

// scale returns where cell v of a stretch of n cells that starts at from is
// on a stretch of m cells that starts at to: the first cell on the first,
// the last on the last, and the ones between in proportion, to the nearest
// cell. A stretch of one cell is only moved.
func scale(v, from, n, to, m int) int {
	if n <= 1 {
		return to + v - from
	}
	return to + (2*(v-from)*(m-1)+n-1)/(2*(n-1))
}

// point returns where the cell p of the frame as it was is in the frame to.
func (sc *scaling) point(p Point, to Rect) Point {
	return Point{
		X: scale(p.X, sc.frame.X, sc.frame.W, to.X, to.W),
		Y: scale(p.Y, sc.frame.Y, sc.frame.H, to.Y, to.H),
	}
}

// route returns a route of the frame as it was in the frame to, without
// the points that came to lie on each other. It may be left with a single
// point.
func (sc *scaling) route(pts []Point, to Rect) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = sc.point(p, to)
	}
	out, _ = tidyPoints(out, 0)
	return out
}

// Frame returns the area that Scale keeps the shapes of the drag in: the
// one they take up together, as long as Scale has not changed it.
func (g *Drag) Frame() Rect { return g.scaling().now }

func (g *Drag) scaling() *scaling {
	if g.scaled != nil {
		return g.scaled
	}
	sc := &scaling{frame: Extent(g.shapes), rects: map[*Box]Rect{}, ats: map[*Text]Point{}, routes: map[*Line][]Point{}}
	sc.now = sc.frame
	for _, s := range g.shapes {
		switch s := s.(type) {
		case *Box:
			sc.rects[s] = s.Rect
		case *Text:
			sc.ats[s] = s.At
		case *Line:
			sc.routes[s] = slices.Clone(s.Points)
		}
	}
	g.scaled = sc
	return sc
}

// Scale moves the given corner of the frame of the shapes by dx columns
// and dy rows, the opposite corner staying where it is, and returns how
// far it went. Every shape keeps its place in the frame in proportion:
//
//   - A box has its four sides where they belong in the new frame, so it
//     is moved and changes its size. Boxes that were in line with each
//     other still are.
//   - A text starts where it belongs in the new frame, or as near to that
//     as leaves it inside the frame. It stays as long as it is.
//   - A line among the shapes that is not attached to any of the boxes has
//     its points where they belong. If it was attached to other boxes, it
//     comes off them, as it does when it is moved.
//   - Not so a line that is in a group: it stays attached to the boxes
//     that are not among the shapes, as it does when its group is moved.
//     With its other end free, it is routed again, from the route it had
//     as that would be in the new frame, so its free end is where it
//     belongs there. With both ends on such boxes it stays as it is.
//   - A line attached to one of the boxes, whether it is among the shapes
//     or not, follows: its ends are as far along their sides as they were,
//     in proportion, and it is routed again. If it is among the shapes, it
//     is routed from the route it had as that would be in the new frame,
//     so the bends of a line inside the frame stay in their places too,
//     and a free end is where it belongs in the new frame. If it is not,
//     it is routed from the route it had, and its other end stays.
//
// No box becomes smaller than 2 by 2, no line loses its length, and nothing
// leaves the canvas. A step that the shapes cannot take is cut down to the
// longest that they can. If they can take none of it, the corner goes to
// the nearest place further on where they can, if there is one: rounding
// to whole cells can leave a box without a row in a frame of one size
// while it has its two rows in the next size up and the next down, and
// the corner must not get stuck at such a size. So the corner may go
// further than it was asked to. A step both across and down is taken
// across first and then down.
//
// Any other line with an end on a box stays as it is unless one of the
// boxes comes to lie on it; then it goes round that box.
func (g *Drag) Scale(c Corner, dx, dy int) (int, int) {
	g.unforeseen()
	g.Squeezed, g.Tied = false, false
	if len(g.shapes) == 0 {
		return 0, 0
	}
	sx, _ := g.stretch(c, dx, 0)
	squeezed := g.Squeezed
	_, sy := g.stretch(c, 0, dy)
	g.Squeezed = g.Squeezed || squeezed
	return sx, sy
}

// stretch is Scale for a step that goes one way only, across or down.
func (g *Drag) stretch(c Corner, dx, dy int) (int, int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	sc := g.scaling()
	changing, picked := map[ID]bool{}, map[*Line]bool{}
	for _, s := range g.shapes {
		switch s := s.(type) {
		case *Box:
			changing[s.id] = true
		case *Line:
			picked[s] = true
		}
	}
	// The lines that follow their boxes, the ones that are scaled as they
	// are, those of them that come off boxes, and the ones that stay. The
	// tethered ones follow a box that does not change, with a free end
	// that does.
	var follow, plain, loose, still []*Line
	tethered := map[*Line]bool{}
	for _, s := range g.d.shapes {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		_, known := g.routes[l]
		attached := 0
		for _, end := range l.Ends {
			if g.d.Box(end.Attach.Box) != nil {
				attached++
			}
		}
		switch {
		case changing[l.Ends[0].Attach.Box] || changing[l.Ends[1].Attach.Box]:
			follow = append(follow, l)
		case picked[l] && attached == 1 && l.Group() != 0:
			follow, tethered[l] = append(follow, l), true
		case picked[l] && attached == 2 && l.Group() != 0:
			still = append(still, l)
		case picked[l]:
			plain = append(plain, l)
			if attached > 0 {
				loose = append(loose, l)
			}
		case known:
			still = append(still, l)
		}
	}
	if len(sc.rects)+len(sc.ats)+len(plain)+len(tethered) == 0 {
		g.Tied = true
		return 0, 0
	}
	changed := shapesOf(slices.Concat(follow, plain, still))

	// try puts the shapes in the frame with the corner n cells on, and
	// reports whether they can be there. If not, they are as they were,
	// and fits says whether it was the lines that had no room, not the
	// shapes.
	try := func(n int) (ok, fits bool) {
		to := cornered(sc.now, c, sign(dx)*n, sign(dy)*n)
		back := Remember(changed)
		g.behindNow = 0
		fits = g.place(to, plain)
		g.hints = map[*Line][]Point{}
		for _, l := range follow {
			if was, ok := sc.routes[l]; ok {
				if pts := sc.route(was, to); len(pts) >= 2 {
					g.hints[l] = pts
				} else if tethered[l] {
					fits = false // it has no length left, like a line of its own
				}
			}
		}
		if fits {
			for _, l := range loose {
				l.Ends[0].Attach, l.Ends[1].Attach = Attach{}, Attach{}
			}
			g.reset(follow)
			g.spread(follow, changing)
			g.face(follow)
			if g.neat {
				g.straighten(follow)
			}
			g.plain(still, 0, 0)
			if g.follow(follow) && g.detour(still, func(b *Box) bool { return changing[b.id] }) {
				sc.now, g.Behind = to, g.behindNow
				return true, true
			}
			g.Squeezed = true
		}
		g.place(sc.now, nil)
		back()
		return false, fits
	}

	// How far the corner was asked to go and how far it can go at all,
	// which is to the edge of the canvas or to a frame of two cells.
	const far = 2 * MaxSide
	ax, ay := sc.fit(g.d.Bounds(), c, dx, dy)
	fx, fy := sc.fit(g.d.Bounds(), c, sign(dx)*far, sign(dy)*far)
	asked, furthest := abs(ax)+abs(ay), abs(fx)+abs(fy)
	for n := asked; n > 0; n-- {
		if ok, _ := try(n); ok {
			return sign(dx) * n, sign(dy) * n
		}
	}
	for n := asked + 1; n <= furthest; n++ {
		ok, fits := try(n)
		if ok {
			return sign(dx) * n, sign(dy) * n
		}
		if fits {
			break // a line has no room, and will have none further on
		}
	}
	return 0, 0
}

// cornered returns r with the given corner moved by dx columns and dy
// rows.
func cornered(r Rect, c Corner, dx, dy int) Rect {
	if c.left() {
		r.X, r.W = r.X+dx, r.W-dx
	} else {
		r.W += dx
	}
	if c.top() {
		r.Y, r.H = r.Y+dy, r.H-dy
	} else {
		r.H += dy
	}
	return r
}

// fit cuts a step of dx columns and dy rows for the given corner of the
// frame down to one that leaves the frame on the canvas and with a cell
// between its sides, where it had one. What the shapes in it can take is
// found by trying.
func (sc *scaling) fit(canvas Rect, c Corner, dx, dy int) (int, int) {
	r := sc.now
	least := func(n int) int { return min(n, 2) }
	if c.left() {
		dx = min(max(dx, -r.X), r.W-least(sc.frame.W))
	} else {
		dx = min(max(dx, least(sc.frame.W)-r.W), canvas.W-1-r.Right())
	}
	if c.top() {
		dy = min(max(dy, -r.Y), r.H-least(sc.frame.H))
	} else {
		dy = min(max(dy, least(sc.frame.H)-r.H), canvas.H-1-r.Bottom())
	}
	if sc.frame.W == 1 {
		dx = 0 // nothing to scale across
	}
	if sc.frame.H == 1 {
		dy = 0
	}
	return dx, dy
}

// place puts the boxes and texts of the drag, and the given lines of it,
// where they belong in the frame to. It reports false, with some of them
// moved, if one of them cannot be there: a box with no room between its
// sides, a line with no length, a shape off the canvas.
func (g *Drag) place(to Rect, lines []*Line) bool {
	sc := g.scaled
	for b, was := range sc.rects {
		b.Rect = RectFromCorners(
			sc.point(Point{was.X, was.Y}, to),
			sc.point(Point{was.Right(), was.Bottom()}, to))
	}
	for t, was := range sc.ats {
		// A text does not get shorter, so in a frame made smaller it
		// starts further left than in proportion, to end inside the frame.
		size := t.Bounds()
		at := sc.point(was, to)
		at.X = max(min(at.X, to.Right()-size.W+1), to.X)
		at.Y = max(min(at.Y, to.Bottom()-size.H+1), to.Y)
		t.At = at
	}
	for _, l := range lines {
		l.Points = sc.route(sc.routes[l], to)
	}
	for b := range sc.rects {
		if g.d.check(b) != nil {
			return false
		}
	}
	for t := range sc.ats {
		if g.d.check(t) != nil {
			return false
		}
	}
	for _, l := range lines {
		if g.d.check(l) != nil {
			return false
		}
	}
	return true
}

// spread puts the ends of the lines that are attached to the boxes named
// in changing as far along their sides as they were when the drag began,
// in proportion to the length the sides have now. An end stays between
// the corners, unless it was on one, and then it stays on that.
func (g *Drag) spread(lines []*Line, changing map[ID]bool) {
	for _, l := range lines {
		for e := range l.Ends {
			a := &l.Ends[e].Attach
			b := g.d.Box(a.Box)
			if b == nil || !changing[a.Box] {
				continue
			}
			was := Box{Rect: g.scaled.rects[b]}
			n := a.length(b)
			switch held := g.held[l][e]; {
			case held.corner < 0:
				a.Offset = 0
			case held.corner > 0:
				a.Offset = n - 1
			default:
				lo, hi := span(n, n/2)
				a.Offset = min(max(scale(a.Offset, 0, a.length(&was), 0, n), lo), hi)
			}
		}
	}
}
