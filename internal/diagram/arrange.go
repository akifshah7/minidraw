package diagram

// Part is some of the shapes of a document, and how far Arrange is to take
// them: DX columns and DY rows.
type Part struct {
	Shapes []Shape
	DX, DY int
}

// Arrange moves several sets of shapes at once, each by its own distance
// from where it was when the drag began, and returns how far each went. It
// is Move for shapes that do not all go the same way, and what it does to
// the lines is the same, whether a line is among the shapes or not:
//
//   - A line with every attached end on boxes that go the same way goes
//     along as it is, if its ends are both attached or it is in the part
//     that those boxes are in.
//   - Any other line with an end on a box that moves stays attached and
//     is routed again, from the route it had when the drag began. A free
//     end stays where it is, unless the line is in a part: then it goes
//     with that part.
//   - A line in a part with an end on a box that does not move and the
//     other free is routed again too, its free end going with the part.
//     With both ends on boxes that do not move it stays as it is. Arrange
//     takes no line off its box.
//   - A line in a part that has no end on a box goes with the part.
//   - Any other line with an end on a box stays as it is unless a box
//     that moves comes to lie on it; then it goes round that box.
//
// All the parts are moved before any line is routed, so where the shapes
// end up is all that counts, as it is for Move.
//
// One thing is not as in Move, where an end stays on the cell of its side
// that it was put on. A line that ran straight from one box to another
// when the drag began is straight afterwards too, if the two sides still
// face each other and have a row or column in common: its ends slide along
// their sides to one (see straighten). Shapes are arranged to look tidy,
// and a row of boxes with a step in every line between them does not.
//
// A part that cannot go all the way goes as far as it can, a cell less at
// a time: when a shape of it would leave the canvas, or a line attached to
// one of its boxes would have no cell left to leave the box through, which
// sets Squeezed. If that does not help, nothing is moved, and Arrange
// reports false.
//
// Arrange is for a drag that makes no other change.
func (g *Drag) Arrange(parts []Part) (went []Point, ok bool) {
	g.unforeseen()
	g.Squeezed, g.Tied = false, false
	went = make([]Point, len(parts))
	for i, p := range parts {
		went[i] = Point{p.DX, p.DY}
	}
	for {
		g.restore()
		stuck, ok := g.arrange(parts, went)
		if ok {
			return went, true
		}
		backed := false
		for i := range stuck {
			if went[i] != (Point{}) {
				went[i].X, went[i].Y = went[i].X-sign(went[i].X), went[i].Y-sign(went[i].Y)
				backed = true
			}
		}
		if !backed {
			g.restore()
			return make([]Point, len(parts)), false
		}
	}
}

// arrange is one try of Arrange: every part i is taken by[i] from where it
// is. If that cannot be, it reports false, with the shapes changed, and
// the parts that are in the way of it.
func (g *Drag) arrange(parts []Part, by []Point) (stuck map[int]bool, ok bool) {
	stuck = map[int]bool{}
	canvas := g.d.Bounds()
	inPart, own := map[ID]int{}, map[*Line]int{}
	for i, p := range parts {
		for _, s := range p.Shapes {
			switch s := s.(type) {
			case *Box:
				inPart[s.id] = i
			case *Line:
				own[s] = i
				continue
			}
			shift([]Shape{s}, by[i].X, by[i].Y)
			if !canvas.ContainsRect(extent(s)) {
				stuck[i] = true
			}
		}
	}
	if len(stuck) > 0 {
		return stuck, false
	}
	// How far the box with the given ID goes.
	moved := func(id ID) Point {
		if i, ok := inPart[id]; ok {
			return by[i]
		}
		return Point{}
	}
	// blame names the parts that have to give way for l to have a route.
	blame := func(l *Line) {
		if i, ok := own[l]; ok {
			stuck[i] = true
		}
		for _, end := range l.Ends {
			if i, ok := inPart[end.Attach.Box]; ok && g.d.Box(end.Attach.Box) != nil {
				stuck[i] = true
			}
		}
	}

	// The lines that are routed again, the ones that go along as they are,
	// each as far as its boxes, and the ones that stay.
	var follow, along, still []*Line
	far := map[*Line]Point{}
	g.hints = map[*Line][]Point{}
	for _, s := range g.d.shapes {
		l, isLine := s.(*Line)
		if !isLine {
			continue
		}
		i, picked := own[l]
		var mine Point
		if picked {
			mine = by[i]
		}
		was, known := g.routes[l]
		if !known {
			// It has no end on a box.
			if picked {
				shift([]Shape{l}, mine.X, mine.Y)
				if g.d.checkLine(l.Points) != nil {
					stuck[i] = true
				}
			}
			continue
		}
		free, moving, same := 0, false, true
		var boxes Point // how far the boxes at its ends go, if all the same
		for e, end := range l.Ends {
			if g.d.Box(end.Attach.Box) == nil {
				free++
				continue
			}
			m := moved(end.Attach.Box)
			moving = moving || m != (Point{})
			if e == 0 || free > 0 {
				boxes = m
			} else if m != boxes {
				same = false
			}
		}
		switch {
		case !moving && picked && free > 0 && mine != (Point{}):
			follow = append(follow, l)
			g.hints[l] = shifted(was, mine.X, mine.Y)
		case !moving:
			still = append(still, l)
		case same && (free == 0 || (picked && mine == boxes)):
			along, far[l] = append(along, l), boxes
		default:
			follow = append(follow, l)
			if picked && free > 0 {
				g.hints[l] = shifted(was, mine.X, mine.Y)
			}
		}
	}
	if len(stuck) > 0 {
		return stuck, false
	}

	g.behindNow = 0
	for _, l := range along {
		l.Points = shifted(g.routes[l], far[l].X, far[l].Y)
		if g.d.checkLine(l.Points) != nil {
			blame(l)
			return stuck, false
		}
	}
	g.plain(still, 0, 0)
	g.reset(follow)
	g.face(follow)
	g.straighten(follow)
	if !g.follow(follow) {
		g.Squeezed = true
		blame(g.stuck)
		return stuck, false
	}
	for _, l := range along {
		if !g.detour([]*Line{l}, func(b *Box) bool { return moved(b.id) != far[l] }) {
			blame(l)
			return stuck, false
		}
	}
	if !g.detour(still, func(b *Box) bool { return moved(b.id) != (Point{}) }) {
		blame(g.stuck)
		return stuck, false
	}
	g.Behind = g.behindNow
	return nil, true
}

// straighten slides the ends of the lines that were straight when the drag
// began, and no longer can be with their ends where they are, to where
// they can: a row that both sides have, for a line between a box and one
// beside it, or a column, for one above the other. Of the rows the ends
// could share it is the one that they have to slide least for, and of
// those the one nearest the middle of what the two sides have in common.
// A cell that another line is attached to is left to that line, and a
// line whose boxes have no such row is left with the step it has.
func (g *Drag) straighten(lines []*Line) {
	taken := map[Point]int{}
	for _, s := range g.d.shapes {
		if m, ok := s.(*Line); ok {
			for _, end := range m.Ends {
				if b := g.d.Box(end.Attach.Box); b != nil {
					taken[end.Attach.Cell(b)]++
				}
			}
		}
	}
	for _, l := range lines {
		a, b := &l.Ends[0].Attach, &l.Ends[1].Attach
		from, to := g.d.Box(a.Box), g.d.Box(b.Box)
		if len(g.routes[l]) != 2 || from == nil || to == nil || from == to || a.Inside || b.Inside {
			continue
		}
		if a.Side != b.Side.opposite() || !faces(a.Side, from.Rect, to.Rect) {
			continue
		}
		// Along the sides: where each starts, and the stretch of it that
		// an end may be on.
		start, far := from.Rect.Y, to.Rect.Y
		if a.Side == North || a.Side == South {
			start, far = from.Rect.X, to.Rect.X
		}
		lo, hi := span(a.length(from), a.length(from)/2)
		flo, fhi := span(b.length(to), b.length(to)/2)
		first, last := max(start+lo, far+flo), min(start+hi, far+fhi)
		at, fat := start+a.Offset, far+b.Offset
		if at == fat {
			continue
		}
		was, fwas := a.Cell(from), b.Cell(to)
		best, cost := 0, -1
		for v := first; v <= last; v++ {
			a.Offset, b.Offset = v-start, v-far
			p, q := a.Cell(from), b.Cell(to)
			if (p != was && taken[p] > 0) || (q != fwas && taken[q] > 0) {
				continue
			}
			// Sliding counts first, and being off the middle after it.
			if c := (abs(v-at)+abs(v-fat))*4*(last-first+1) + abs(2*v-first-last); cost < 0 || c < cost {
				best, cost = v, c
			}
		}
		if cost < 0 {
			a.Offset, b.Offset = at-start, fat-far
			continue
		}
		a.Offset, b.Offset = best-start, best-far
		taken[was]--
		taken[fwas]--
		taken[a.Cell(from)]++
		taken[b.Cell(to)]++
	}
}
