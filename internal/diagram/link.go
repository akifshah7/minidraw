package diagram

import (
	"errors"
	"runtime"
	"slices"
	"sync"
)

// Errors returned when two boxes cannot be connected.
var (
	ErrConnectSelf    = errors.New("a connector goes from one box to another")
	ErrConnectOverlap = errors.New("the boxes overlap, so that no side of one faces the other")
	ErrConnectNoWay   = errors.New("there is no way from the one box to the other")
)

// costSeat is what it costs a new connector to have an end on a cell of
// the border of its box that is busy: one that another line is attached
// to, or that has another line running past right beside it. Two lines on
// one cell look like one that branches, and an arrow head in a cell that
// another line runs through looks like the end of that line. It is worth
// going out through another side and round, which is two corners more,
// and not worth much more than that.
const costSeat = 3 * costCorner

// Connect adds a connector from one box of the document to another: a
// line that is attached to both, as one drawn from the border of the one
// to the border of the other is. head puts an arrow head on its end, at
// the box it goes to.
//
// Nothing says where on the boxes the line is to be, so it is put where
// its route is best, as routes are counted (route.go). The sides of the
// one box are tried with the sides of the other, all but a side that
// looks straight away from the other box, and the line takes the pair
// with the best route: straight across where the boxes are level, with
// one corner where there is a clear way, out through another side and
// round whatever is in between otherwise. On its side an end sits where
// the ends of a line that follows its box do (seat): where the line is
// straight if it can be, in the middle if not, and off the cells that are
// busy. A side with no other cell left counts for less (costSeat). The
// route keeps apart from the lines that are there, which stay as they
// are.
//
// The pairs are tried from the one that could do best, going by how far
// apart its two cells are and the corners that sides so placed need at
// the least, and no further than the first that could not do better than
// the best route found. Where the machine has more than one processor
// they are routed side by side, which changes how long it takes and
// nothing else: the line is the one that trying them in turn gives.
func (d *Document) Connect(from, to *Box, head bool) (*Line, error) {
	switch {
	case from == to:
		return nil, ErrConnectSelf
	case from.Rect.Overlaps(to.Rect):
		return nil, ErrConnectOverlap
	}
	boxes := [2]*Box{from, to}
	l := &Line{}
	l.Ends[1].Arrow = head
	asIs := func(m *Line) []Point { return m.Points }
	none := func(*Line) bool { return false }
	off := keeping(d.apart(l, nil, none, none))
	busy := d.busy(boxes[:])

	// Every pair of sides, with the ends where they would sit and the
	// least a route between them could cost: its length and its corners
	// if nothing were in the way.
	type pair struct {
		ends  [2]End
		least int
	}
	var pairs []pair
	sides := [4]Dir{East, West, South, North}
	for _, a := range sides {
		for _, b := range sides {
			if faces(a.opposite(), from.Rect, to.Rect) || faces(b.opposite(), to.Rect, from.Rect) {
				continue // a side that looks away from the other box
			}
			for e, side := range [2]Dir{a, b} {
				at := Attach{Box: boxes[e].id, Side: side}
				at.Offset = at.length(boxes[e]) / 2
				l.Ends[e].Attach = at
			}
			d.seat([]lineEnd{{l, 0}, {l, 1}}, asIs, asIs, busy)
			p, q := l.Ends[0].Attach.Cell(from), l.Ends[1].Attach.Cell(to)
			least := (abs(q.X-p.X) + abs(q.Y-p.Y)) * costCell
			switch {
			case a == b:
				least += 2 * costCorner // out and back the same way
			case a != b.opposite():
				least += costCorner
			case dirOf(p, q) != a:
				least += 2 * costCorner // not straight ahead
			}
			for _, at := range [2]Point{p, q} {
				if busy[at] {
					least += costSeat
				}
			}
			pairs = append(pairs, pair{l.Ends, least})
		}
	}
	slices.SortStableFunc(pairs, func(x, y pair) int { return x.least - y.least })

	// The route of a pair, and what it costs with its ends where they
	// are. No pair's route depends on another's, so the pairs can be
	// routed side by side, each on a line of its own to try its ends on.
	type found struct {
		pts   []Point
		total int
	}
	route := func(p pair) found {
		tried := *l
		tried.Ends = p.ends
		hint := []Point{tried.Ends[0].Attach.Cell(from), tried.Ends[1].Attach.Cell(to)}
		c := d.courseOff(&tried, hint, off)
		pts := c.route()
		if pts == nil {
			return found{} // a side with the edge of the canvas beside it
		}
		total := c.score(pts)
		for _, at := range hint {
			if busy[at] {
				total += costSeat
			}
		}
		return found{pts, total}
	}
	// beaten reports whether pair i need not be routed: one before it has
	// a route that costs no more than the least that i could.
	routed, routes := make([]bool, len(pairs)), make([]found, len(pairs))
	beaten := func(i int) bool {
		for j := range i {
			if routed[j] && routes[j].pts != nil && routes[j].total <= pairs[i].least {
				return true
			}
		}
		return false
	}
	if hands := min(runtime.GOMAXPROCS(0), len(pairs)); hands > 1 {
		var all sync.WaitGroup
		var mu sync.Mutex
		next := 0
		for range hands {
			all.Add(1)
			go func() {
				defer all.Done()
				for {
					mu.Lock()
					i := next
					next++
					skip := i < len(pairs) && beaten(i)
					mu.Unlock()
					if i >= len(pairs) {
						return
					}
					if skip {
						continue
					}
					r := route(pairs[i])
					mu.Lock()
					routed[i], routes[i] = true, r
					mu.Unlock()
				}
			}()
		}
		all.Wait()
	}

	// The pairs in their order, as if they had been routed one by one.
	var best []Point
	var ends [2]End
	cost := 0
	for i, p := range pairs {
		if best != nil && p.least >= cost {
			break // nor can any of the pairs after it do better
		}
		if !routed[i] {
			routed[i], routes[i] = true, route(p)
		}
		if r := routes[i]; r.pts != nil && (best == nil || r.total < cost) {
			best, ends, cost = r.pts, p.ends, r.total
		}
	}
	if best == nil {
		return nil, ErrConnectNoWay
	}
	l.id, l.Points, l.Ends = d.newID(), best, ends
	d.shapes = append(d.shapes, l)
	return l, nil
}

// ConnectStraight adds a connector from one box to another as Connect
// does, but only if it can be a straight line with nothing in its way and
// an end on no cell that is busy, and reports whether it did. It is for
// giving the lines that can be straight their places before the lines
// that have to go round, which would otherwise take a side from them: a
// box three rows high has one cell on its left and one on its right.
func (d *Document) ConnectStraight(from, to *Box, head bool) (*Line, bool) {
	if from == to || from.Rect.Overlaps(to.Rect) {
		return nil, false
	}
	boxes := [2]*Box{from, to}
	l := &Line{}
	l.Ends[1].Arrow = head
	asIs := func(m *Line) []Point { return m.Points }
	busy := d.busy(boxes[:])
	for _, side := range [4]Dir{East, West, South, North} {
		if !faces(side, from.Rect, to.Rect) {
			continue
		}
		for e, side := range [2]Dir{side, side.opposite()} {
			at := Attach{Box: boxes[e].id, Side: side}
			at.Offset = at.length(boxes[e]) / 2
			l.Ends[e].Attach = at
		}
		d.seat([]lineEnd{{l, 0}, {l, 1}}, asIs, asIs, busy)
		pts := []Point{l.Ends[0].Attach.Cell(from), l.Ends[1].Attach.Cell(to)}
		if dirOf(pts[0], pts[1]) != side || busy[pts[0]] || busy[pts[1]] || d.course(l, pts).behind(pts) > 0 {
			continue
		}
		l.id, l.Points = d.newID(), pts
		d.shapes = append(d.shapes, l)
		return l, true
	}
	return nil, false
}

// busy returns the cells of the borders of the given boxes that a new line
// does better not to end on: the ones that lines are attached to, and the
// ones with a line running through the cell right outside them, which is
// where the new line would leave its box and have its arrow head.
func (d *Document) busy(boxes []*Box) map[Point]bool {
	out := map[Point]bool{}
	byID := d.boxesByID()
	for _, s := range d.shapes {
		m, ok := s.(*Line)
		if !ok {
			continue
		}
		for _, end := range m.Ends {
			if b := byID[end.Attach.Box]; b != nil {
				out[end.Attach.Cell(b)] = true
			}
		}
		for _, b := range boxes {
			near := grown(b.Rect)
			for i := 1; i < len(m.Points); i++ {
				p, q := m.Points[i-1], m.Points[i]
				run := RectFromCorners(p, q)
				if !run.Overlaps(near) {
					continue
				}
				// The cells of this part that are right outside the box,
				// each beside the cell of the border it is level with.
				for x := max(run.X, near.X); x <= min(run.Right(), near.Right()); x++ {
					for y := max(run.Y, near.Y); y <= min(run.Bottom(), near.Bottom()); y++ {
						at := Point{min(max(x, b.Rect.X), b.Rect.Right()), min(max(y, b.Rect.Y), b.Rect.Bottom())}
						if !b.Rect.Contains(Point{x, y}) {
							out[at] = true
						}
					}
				}
			}
		}
	}
	return out
}
