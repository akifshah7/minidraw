package diagram

import "slices"

// This file works out the route of a line whose ends are attached to boxes,
// after a box has moved or changed size.
//
// The line keeps the route it had, with its ends brought to where they now
// belong, as long as that route is as good as any. Otherwise it gets the
// best route there is. How good a route is, is counted the same way for
// both (course.score): it should not pass behind a box, neither one the
// line is attached to nor any other that would hide it, then have few
// corners, then not run along another line, then be short and keep a cell
// away from the boxes it passes.
//
// Passing behind a box only costs a great deal; it is not ruled out. A line
// with no way round therefore still has a route, the one with the fewest
// cells out of sight.

// What a route costs. A corner is worth a long way round, and a cell behind
// a box is worth a hundred corners.
const (
	costCell   = 4
	costCorner = 2000
	// costTurned is for a free end left pointing another way than it did:
	// more than a corner, so that the end keeps its direction where one
	// more corner is all it takes.
	costTurned = 3000
	costCross  = 200000
	// costBeside is for a corner in a cell right next to a box the line is
	// attached to. It is worth a few cells of length, which makes a line
	// step one cell further out before it turns to run along a box, where
	// there is room.
	costBeside = 12
	// costNear is for a cell right next to a box in the way. It does the
	// same for those boxes: a line passes them a cell off where it can.
	costNear = 4
	// costShared is for a cell that another line runs along the same way.
	// Two lines in the same cells look like one that branches, so it is
	// worth some way round, though not as much as a cell behind a box.
	costShared = 600
	// costMet is for a cell where the line crosses another. Crossing is
	// fair, and this only picks the route with fewer crossings among ones
	// that are otherwise as good.
	costMet = 8
	// costHead is for a corner in the cell that holds the line's own arrow
	// head, the one next to its box. The head hides the corner, so the
	// arrow looks stuck on the side of its line. It is worth any way that
	// has no more corners, and not worth two more corners.
	costHead = 3000
	// costByHead is for the cell behind another line's arrow head, the
	// second one out from its box. A line that crosses there leaves the
	// head cut off from its own line, so it crosses a cell further on
	// where that is no longer a way.
	costByHead = 40
	// costAside is for a cell that is not straight out from either end of
	// the line. It is the least of them all, and keeps the way round a box
	// short: the line leaves its course late and comes back to it early.
	costAside = 1
	// costOffMiddle sets apart routes that are otherwise as good as each
	// other: a part of the route does better half way between the two ends
	// than right beside a box.
	costOffMiddle = 2
)

// anchor is one end of a line as the routing sees it.
type anchor struct {
	at Point
	// out is the direction the line has to leave the cell in, for an end
	// attached to a box, and 0 for a free end.
	out Dir
	// box is the box the end is attached to from outside, which the route
	// should stay out of, or nil.
	box *Box
	// want is the direction a free end pointed in, and should still.
	want Dir
	// arrow is set if the end has an arrow head.
	arrow bool
}

// headed reports whether a corner of the line in cell p would be in the
// cell that holds the arrow head of this end.
func (a anchor) headed(p Point) bool {
	return a.arrow && a.out != 0 && p == a.at.to(a.out)
}

// anchors returns the two ends of l for routing: an attached end on the
// cell of its box where it belongs now, and a free end where hint has it.
func (d *Document) anchors(l *Line, hint []Point) (ends [2]anchor) {
	n := len(hint)
	for e := range ends {
		at, next := hint[0], hint[1]
		if e == 1 {
			at, next = hint[n-1], hint[n-2]
		}
		a := l.Ends[e].Attach
		b := d.Box(a.Box)
		if b == nil {
			ends[e] = anchor{at: at, want: dirOf(next, at)}
			continue
		}
		ends[e] = anchor{at: a.Cell(b), out: a.Out(), arrow: l.Ends[e].Arrow}
		if !a.Inside {
			ends[e].box = b
		}
	}
	return ends
}

// course is what the route of a line is worked out against: its two ends
// and the boxes it has to keep clear of.
type course struct {
	d    *Document
	a, b anchor
	// walls are the boxes in the way: every box that would hide the line
	// where it ran through, other than the ones it is attached to.
	walls []*Box
	// tucked is set when the boxes at the two ends touch or overlap so
	// that an end has no free cell to leave through. Nothing can keep such
	// a line in sight, and the route that hides least of it may be one all
	// the way round both boxes. It takes the short way instead, behind its
	// own boxes, which then cost it nothing.
	tucked bool
	// costs is where a cell costs more than its length, and how much.
	costs []cost
	// tracks are the straight parts of the other lines that this one
	// should not run along.
	tracks []track
	// stops are the single cells that are kept free for the other lines.
	stops []Point
}

// keep is something that a route should keep off: the route of another
// line, which it should not run along, or a single cell, with what a route
// through that cell costs.
type keep struct {
	pts  []Point
	each int
}

// track is a straight part of a line, from its left or top end to its
// other end.
type track struct{ from, to Point }

// level reports whether the track runs along a row.
func (t track) level() bool { return t.from.Y == t.to.Y }

// tracksOf returns the straight parts of a line through pts.
func tracksOf(pts []Point) []track {
	var out []track
	for i := 1; i < len(pts); i++ {
		r := RectFromCorners(pts[i-1], pts[i])
		out = append(out, track{Point{r.X, r.Y}, Point{r.Right(), r.Bottom()}})
	}
	return out
}

// runTogether reports whether the lines through a and b have two cells or
// more in a row in common, as lines drawn to branch from each other do,
// and lines that only cross do not.
func runTogether(a, b []Point) bool {
	return tracksTogether(tracksOf(a), tracksOf(b))
}

// tracksTogether is runTogether for two lines by their straight parts.
func tracksTogether(a, b []track) bool {
	for _, s := range a {
		for _, t := range b {
			if s.level() != t.level() {
				continue
			}
			var n int
			if s.level() && s.from.Y == t.from.Y {
				n = min(s.to.X, t.to.X) - max(s.from.X, t.from.X) + 1
			} else if !s.level() && s.from.X == t.from.X {
				n = min(s.to.Y, t.to.Y) - max(s.from.Y, t.from.Y) + 1
			}
			if n >= 2 {
				return true
			}
		}
	}
	return false
}

// cost is what every cell of a route in the given area costs on top of its
// length.
type cost struct {
	in   Rect
	each int
}

// course returns what a route for l has to be worked out against now, with
// its free ends where hint has them. apart holds what it should keep apart
// from (see Document.apart).
//
// A box is in the way of the line if it would hide it (cover.go). A box
// with an attached end of the line inside it does not, which is what lets a
// box in a container be joined to one outside; and a box that a free end
// lies in cannot be kept out of.
func (d *Document) course(l *Line, hint []Point, apart ...keep) *course {
	return d.courseOff(l, hint, keeping(apart))
}

// kept is what a route keeps apart from as a course counts it: what the
// single cells cost, which cells those are, and the straight parts of the
// lines. It is not changed once made, so the courses of the routes that
// are tried for one line can all have the same.
type kept struct {
	costs  []cost
	stops  []Point
	tracks []track
}

// keeping returns apart as a course counts it.
func keeping(apart []keep) *kept {
	cells, parts := 0, 0
	for _, k := range apart {
		if len(k.pts) == 1 {
			cells++
		}
		parts += max(len(k.pts)-1, 0)
	}
	off := &kept{}
	if cells > 0 {
		off.costs, off.stops = make([]cost, 0, cells), make([]Point, 0, cells)
	}
	if parts > 0 {
		off.tracks = make([]track, 0, parts)
	}
	for _, k := range apart {
		if len(k.pts) == 1 {
			off.costs = append(off.costs, cost{Rect{X: k.pts[0].X, Y: k.pts[0].Y, W: 1, H: 1}, k.each})
			off.stops = append(off.stops, k.pts[0])
		}
		for i := 1; i < len(k.pts); i++ {
			r := RectFromCorners(k.pts[i-1], k.pts[i])
			off.tracks = append(off.tracks, track{Point{r.X, r.Y}, Point{r.Right(), r.Bottom()}})
		}
	}
	return off
}

// inTheWay returns the boxes among boxes that are in the way of l, whose
// ends are ends: every one that would hide the line where it ran through.
func inTheWay(l *Line, ends [2]anchor, boxes []*Box) []*Box {
	walls := make([]*Box, 0, len(boxes))
	for _, x := range boxes {
		if x.id == l.Ends[0].Attach.Box || x.id == l.Ends[1].Attach.Box {
			continue
		}
		open := false
		for _, end := range ends {
			if end.out != 0 {
				open = open || x.Interior().Contains(end.at)
			} else {
				open = open || x.Rect.Contains(end.at)
			}
		}
		if !open {
			walls = append(walls, x)
		}
	}
	return walls
}

// walls returns the boxes in the way of l on the route hint, as its course
// has them, for what needs to know no more of the course than that.
func (d *Document) walls(l *Line, hint []Point) []*Box {
	return inTheWay(l, d.anchors(l, hint), d.Boxes())
}

// courseOff is course for a line that keeps apart from what off holds.
func (d *Document) courseOff(l *Line, hint []Point, off *kept) *course {
	ends := d.anchors(l, hint)
	boxes := d.Boxes()
	c := &course{d: d, a: ends[0], b: ends[1], stops: off.stops, tracks: off.tracks}
	c.costs = append(make([]cost, 0, len(off.costs)+2+2*len(boxes)), off.costs...)
	c.walls = inTheWay(l, ends, boxes)
	a, b := c.a, c.b
	if a.box != nil && b.box != nil && a.box != b.box {
		c.tucked = b.box.Rect.Contains(a.at.to(a.out)) || a.box.Rect.Contains(b.at.to(b.out))
	}
	for _, box := range []*Box{a.box, b.box} {
		if box != nil && !c.tucked {
			c.costs = append(c.costs, cost{box.Rect, costCross})
		}
	}
	for _, x := range c.walls {
		c.costs = append(c.costs, cost{x.Rect, costCross - costNear}, cost{grown(x.Rect), costNear})
	}
	return c
}

// reroute returns the route for l now that the boxes are where they are,
// given the route it had before, and the routes of the other lines that it
// should not run along. It reports false if there is none, which is when
// the cell an attached end has to leave through is off the canvas. Neither
// l nor hint is modified.
func (d *Document) reroute(l *Line, hint []Point, apart ...keep) ([]Point, bool) {
	if len(hint) < 2 {
		return hint, false
	}
	c := d.course(l, hint, apart...)
	a, b := c.a, c.b
	if a.out == 0 && b.out == 0 {
		return hint, true
	}

	// A free end that the box has come over, or right up to, is pushed
	// along in front of it: the line is never shorter than the one cell
	// beside the box.
	for e, free := range [2]anchor{a, b} {
		fixed := [2]anchor{a, b}[1-e]
		if free.out != 0 || (free.at != fixed.at && (fixed.box == nil || !fixed.box.Rect.Contains(free.at))) {
			continue
		}
		stub := fixed.at.to(fixed.out)
		if !d.Bounds().Contains(stub) {
			return nil, false
		}
		if e == 0 {
			return []Point{stub, fixed.at}, true
		}
		return []Point{fixed.at, stub}, true
	}

	kept := pinned(hint, a.at, b.at)
	if !d.routeFits(kept, a, b) {
		kept = nil
	}
	best := c.route()
	if kept != nil && (best == nil || c.score(kept) <= c.score(best)) {
		best = kept
	}
	return best, best != nil
}

// rerouteVia is reroute for a line that other lines may end on. A cell
// where another line ends on this one is a junction, and the junction
// stays where it is: the route still passes through it. What is routed
// again is only the part from each end that is attached to a box to the
// junction nearest to it; between its first and last junction the line is
// left as it is.
//
// If that gives no line, because a box has come onto a junction or the
// parts would run back over each other, the line is routed as a whole and
// leaves its junctions behind. So it is if that hides less of it behind
// boxes.
func (d *Document) rerouteVia(l *Line, hint []Point, apart ...keep) ([]Point, bool) {
	if len(hint) < 2 {
		return hint, false
	}
	joints := d.joints(l, hint)
	if len(joints) == 0 {
		return d.reroute(l, hint, apart...)
	}
	head, rest := cut(hint, joints[0])
	middle, tail := cut(rest, joints[len(joints)-1])
	whole := func() ([]Point, bool) { return d.reroute(l, hint, apart...) }

	out := head
	if d.Box(l.Ends[0].Attach.Box) != nil {
		part := &Line{Points: head, Ends: [2]End{0: l.Ends[0]}}
		pts, ok := d.reroute(part, head, apart...)
		if !ok || pts[len(pts)-1] != joints[0] {
			return whole()
		}
		out = pts
	}
	out = append(append([]Point(nil), out...), middle[1:]...)
	if d.Box(l.Ends[1].Attach.Box) != nil {
		part := &Line{Points: tail, Ends: [2]End{1: l.Ends[1]}}
		pts, ok := d.reroute(part, tail, apart...)
		if !ok || pts[0] != joints[len(joints)-1] {
			return whole()
		}
		tail = pts
	}
	out = append(out, tail[1:]...)
	out, _ = tidyPoints(out, 0)
	ends := d.anchors(l, hint)
	if !d.routeFits(out, ends[0], ends[1]) || overItself(out) {
		return whole()
	}
	if n := d.behind(l, out); n > 0 {
		if pts, ok := whole(); ok && d.behind(l, pts) < n {
			return pts, true
		}
	}
	return out, true
}

// joints returns the cells of the route on, a route of l, where another
// line ends on it coming from the side: its junctions, in order along the
// route. The two ends of the route are not among them.
func (d *Document) joints(l *Line, on []Point) []Point {
	type joint struct {
		at       Point
		part, in int
	}
	var found []joint
	for _, s := range d.shapes {
		m, ok := s.(*Line)
		if !ok || m == l || len(m.Points) < 2 {
			continue
		}
		for e, end := range m.Ends {
			at, next := m.end(e)
			if at == on[0] || at == on[len(on)-1] || !passes(on, at) || d.Box(end.Attach.Box) != nil || passes(on, at.to(dirOf(at, next))) {
				continue
			}
			for i := 1; i < len(on); i++ {
				if RectFromCorners(on[i-1], on[i]).Contains(at) {
					found = append(found, joint{at, i, abs(at.X-on[i-1].X) + abs(at.Y-on[i-1].Y)})
					break
				}
			}
		}
	}
	slices.SortStableFunc(found, func(a, b joint) int {
		if a.part != b.part {
			return a.part - b.part
		}
		return a.in - b.in
	})
	var out []Point
	for _, j := range found {
		if len(out) == 0 || out[len(out)-1] != j.at {
			out = append(out, j.at)
		}
	}
	return out
}

// cut returns the route pts in two parts, up to its cell p and from p on.
// Each part has p as an end; a part is p alone if p is an end of pts.
func cut(pts []Point, p Point) (head, tail []Point) {
	for i := 1; i < len(pts); i++ {
		if RectFromCorners(pts[i-1], pts[i]).Contains(p) {
			head = append(append(head, pts[:i]...), p)
			tail = append(append(tail, p), pts[i:]...)
			break
		}
	}
	head, _ = tidyPoints(head, 0)
	tail, _ = tidyPoints(tail, 0)
	return head, tail
}

// overItself reports whether two parts of the line through pts that do not
// follow each other lie on the same cells for two cells or more.
func overItself(pts []Point) bool {
	for i := 1; i < len(pts); i++ {
		for j := i + 2; j < len(pts); j++ {
			if runTogether(pts[i-1:i+1], pts[j-1:j+1]) {
				return true
			}
		}
	}
	return false
}

// behind counts the cells of route, a route for l, that are behind boxes in
// its way.
func (d *Document) behind(l *Line, route []Point) int {
	if len(route) < 2 {
		return 0
	}
	n := 0
	for _, x := range d.walls(l, route) {
		n += cellsBehind(route, x.Rect)
	}
	return n
}

// apart returns what a route for l should keep apart from, l being on the
// route on so far. That is the route of every other line, which it should
// not run along, and some cells each on its own:
//
//   - the cell next to every box where another line is attached: that
//     line has to leave its box through it, and its arrow head is there;
//   - the cell after that, if there is an arrow head, which costs less;
//   - the cell that a free end of another line is on. A line passing
//     through it would look joined to that end. An end that is on the
//     route of l already is joined to it, and does not count.
//
// The lines that together returns true for are left out: l may share cells
// with them. Of the ones that waiting returns true for, which have no route
// yet, only the cells of their ends count.
func (d *Document) apart(l *Line, on []Point, together, waiting func(*Line) bool) []keep {
	boxes := d.boxesByID()
	// A line is kept apart from as itself and from four cells at the most,
	// which are all in one slice.
	out := make([]keep, 0, 5*len(d.shapes))
	cells := make([]Point, 0, 4*len(d.shapes))
	cell := func(p Point, each int) {
		cells = append(cells, p)
		out = append(out, keep{cells[len(cells)-1:], each})
	}
	for _, s := range d.shapes {
		m, ok := s.(*Line)
		if !ok || m == l || len(m.Points) < 2 || together(m) {
			continue
		}
		if !waiting(m) {
			out = append(out, keep{pts: m.Points})
		}
		for e, end := range m.Ends {
			if b := boxes[end.Attach.Box]; b != nil {
				exit := end.Attach.Cell(b).to(end.Attach.Out())
				cell(exit, costShared)
				if end.Arrow {
					cell(exit.to(end.Attach.Out()), costByHead)
				}
				continue
			}
			if at, _ := m.end(e); !passes(on, at) {
				cell(at, costShared)
			}
		}
	}
	return out
}

// passes reports whether the line through pts has p as one of its cells.
func passes(pts []Point, p Point) bool {
	for i := 1; i < len(pts); i++ {
		if RectFromCorners(pts[i-1], pts[i]).Contains(p) {
			return true
		}
	}
	return false
}

// pinned returns the route through hint with its ends moved to from and to
// and everything in between left where it is, as far as that can be: the
// first and last parts go along with their ends, which makes the parts next
// to them longer or shorter. It returns nil if that does not give a line.
func pinned(hint []Point, from, to Point) []Point {
	n := len(hint)
	out := append([]Point(nil), hint...)
	out[0], out[n-1] = from, to
	if n >= 3 {
		if hint[0].Y == hint[1].Y {
			out[1].Y = from.Y
		} else {
			out[1].X = from.X
		}
		if hint[n-1].Y == hint[n-2].Y {
			out[n-2].Y = to.Y
		} else {
			out[n-2].X = to.X
		}
	}
	for i := 1; i < n; i++ {
		if out[i].X != out[i-1].X && out[i].Y != out[i-1].Y {
			return nil
		}
	}
	out, _ = tidyPoints(out, 0)
	if len(out) < 2 {
		return nil
	}
	return out
}

// routeFits reports whether route is a line on the canvas that leaves its
// attached ends the way they have to be left and never doubles back on
// itself.
func (d *Document) routeFits(route []Point, a, b anchor) bool {
	n := len(route)
	if n < 2 || d.checkLine(route) != nil {
		return false
	}
	for i := 2; i < n; i++ {
		if dirOf(route[i-2], route[i-1]) == dirOf(route[i], route[i-1]) {
			return false
		}
	}
	if a.out != 0 && dirOf(route[0], route[1]) != a.out {
		return false
	}
	if b.out != 0 && dirOf(route[n-1], route[n-2]) != b.out {
		return false
	}
	return true
}

// score is what a route costs; less is better.
func (c *course) score(route []Point) int {
	a, b := c.a, c.b
	n := len(route)
	total := (n - 2) * costCorner
	// Only what lies where the route goes can cost it anything, which is
	// little of all there is on a large drawing.
	reach := extentOf(route)
	costs, tracks := make([]cost, 0, 16), make([]track, 0, 16)
	for _, w := range c.costs {
		if w.in.Overlaps(reach) {
			costs = append(costs, w)
		}
	}
	for _, t := range c.tracks {
		if t.within(reach) {
			tracks = append(tracks, t)
		}
	}
	for i := 1; i < n; i++ {
		p, q := route[i-1], route[i]
		total += (abs(q.X-p.X)+abs(q.Y-p.Y))*costCell + run(costs, tracks, p, q)
		if i > 1 && c.beside(p) {
			total += costBeside
		}
		if i > 1 && c.headed(p) {
			total += costHead
		}
	}
	// The last cell was counted, the first was not, and neither should be:
	// they are on the borders of their boxes by right.
	for _, box := range []*Box{a.box, b.box} {
		if box != nil && !c.tucked && box.Rect.Contains(route[n-1]) {
			total -= costCross
		}
	}
	if a.out == 0 && a.want != 0 && dirOf(route[1], route[0]) != a.want {
		total += costTurned
	}
	if b.out == 0 && b.want != 0 && dirOf(route[n-2], route[n-1]) != b.want {
		total += costTurned
	}
	return total
}

// extentOf returns the smallest area that holds the route.
func extentOf(route []Point) Rect {
	lo, hi := route[0], route[0]
	for _, p := range route[1:] {
		lo, hi = Point{min(lo.X, p.X), min(lo.Y, p.Y)}, Point{max(hi.X, p.X), max(hi.Y, p.Y)}
	}
	return RectFromCorners(lo, hi)
}

// within reports whether the track has a cell in the area r.
func (t track) within(r Rect) bool {
	return t.from.X <= r.Right() && t.to.X >= r.X && t.from.Y <= r.Bottom() && t.to.Y >= r.Y
}

// run is what the cells of the straight part of a route from p to q, not
// counting p, cost on top of their length, given what cells cost more
// than that and the straight parts of the other lines.
func run(costs []cost, tracks []track, p, q Point) int {
	total := 0
	for _, w := range costs {
		total += cellsIn(p, q, w.in) * w.each
	}
	for _, t := range tracks {
		in := Rect{X: t.from.X, Y: t.from.Y, W: t.to.X - t.from.X + 1, H: t.to.Y - t.from.Y + 1}
		if t.level() == (p.Y == q.Y) {
			total += cellsIn(p, q, in) * costShared
		} else {
			total += cellsIn(p, q, in) * costMet
		}
	}
	return total
}

// behind counts the cells of route that are behind boxes in the way.
func (c *course) behind(route []Point) int {
	n := 0
	for _, x := range c.walls {
		n += cellsBehind(route, x.Rect)
	}
	return n
}

// cellsBehind counts the cells of route that are in r.
func cellsBehind(route []Point, r Rect) int {
	n := 0
	if r.Contains(route[0]) {
		n++
	}
	for i := 1; i < len(route); i++ {
		n += cellsIn(route[i-1], route[i], r)
	}
	return n
}

// beside reports whether p is right next to a box the line is attached to,
// or in it, which is where a corner costs more. It does not for a line
// that is tucked behind those boxes.
func (c *course) beside(p Point) bool {
	return !c.tucked && (c.a.beside(p) || c.b.beside(p))
}

// headed reports whether a corner in cell p would be in the cell that holds
// an arrow head of the line. A line that is tucked behind its boxes shows
// no head.
func (c *course) headed(p Point) bool {
	return !c.tucked && (c.a.headed(p) || c.b.headed(p))
}

// GoRound routes again every line with an end on a box that passes behind
// one of the given boxes, which is for a box that has been put where it is
// without regard to the lines there: a new one. A line that one of the
// boxes hides part of goes round it if there is a way. It returns how many
// lines it changed.
func (d *Document) GoRound(boxes []*Box) int {
	changed := 0
	for _, s := range d.shapes {
		l, ok := s.(*Line)
		if !ok || len(l.Points) < 2 || (d.Box(l.Ends[0].Attach.Box) == nil && d.Box(l.Ends[1].Attach.Box) == nil) {
			continue
		}
		hit := false
		for _, x := range d.walls(l, l.Points) {
			hit = hit || (slices.Contains(boxes, x) && cellsBehind(l.Points, x.Rect) > 0)
		}
		if !hit {
			continue
		}
		// It may go on running along the lines it runs along now.
		apart := d.apart(l, l.Points,
			func(m *Line) bool { return runTogether(l.Points, m.Points) },
			func(*Line) bool { return false })
		if pts, ok := d.rerouteVia(l, l.Points, apart...); ok && !slices.Equal(pts, l.Points) {
			l.Points = pts
			changed++
		}
	}
	return changed
}

// beside reports whether p is right next to the box that a is attached to,
// or in it.
func (a anchor) beside(p Point) bool {
	if a.box == nil {
		return false
	}
	return grown(a.box.Rect).Contains(p)
}

// grown is r with the cells right next to it.
func grown(r Rect) Rect {
	return Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
}

// cellsIn counts the cells of the straight part from p to q that are in r,
// not counting p itself.
func cellsIn(p, q Point, r Rect) int {
	if p.Y == q.Y {
		if p.Y < r.Y || p.Y > r.Bottom() {
			return 0
		}
		return overlap(p.X, q.X, r.X, r.Right())
	}
	if p.X < r.X || p.X > r.Right() {
		return 0
	}
	return overlap(p.Y, q.Y, r.Y, r.Bottom())
}

// overlap counts the whole numbers from p to q, without p, that are from lo
// to hi.
func overlap(p, q, lo, hi int) int {
	first, last := p+1, q
	if q < p {
		first, last = q, p-1
	}
	return max(min(last, hi)-max(first, lo)+1, 0)
}

// route returns the best route from end a to end b, or nil if there is
// none. At least one of the two is attached to a box.
//
// A search is the quicker the fewer boxes and lines it has to find ways
// round, so it is made with few of them first: the boxes near the two ends,
// which is where the route nearly always is, and no lines. Then it is made
// again with what the route found turns out to need: the boxes near it, if
// it reaches further than was looked at; all the boxes there are, if it
// passes behind one; and the lines that it runs along, to find a way beside
// them, and the cells kept free for other lines that it passes through, to
// find a way past them. That is repeated until a route needs nothing more. Every search
// counts all the boxes and lines for what a route costs; what grows is only
// where it may turn.
func (c *course) route() []Point {
	a, b := c.a, c.b
	reach := RectFromCorners(a.at, b.at)
	for _, box := range []*Box{a.box, b.box} {
		if box != nil {
			reach = union(reach, box.Rect)
		}
	}
	// The boxes in the way that are near what has been looked at so far.
	near := func() []*Box {
		var out []*Box
		for _, x := range c.walls {
			if x.Rect.Overlaps(grown(grown(reach))) {
				out = append(out, x)
			}
		}
		return out
	}
	round := near()
	var beside []track
	var route []Point
	// The tries are counted so that many lines side by side, each of which
	// takes one more, cannot hold up a key for long.
	for try := 0; ; try++ {
		found := c.search(round, beside)
		if found == nil {
			return route
		}
		route = found
		more := false
		if len(round) < len(c.walls) {
			if c.behind(route) > 0 {
				round, more = c.walls, true
			} else {
				for _, p := range route {
					reach = union(reach, Rect{X: p.X, Y: p.Y, W: 1, H: 1})
				}
				if wider := near(); len(wider) > len(round) {
					round, more = wider, true
				}
			}
		}
		over := extentOf(route)
		for _, t := range c.tracks {
			if t.within(over) && c.runsAlong(route, t) && !slices.Contains(beside, t) {
				beside, more = append(beside, t), true
			}
		}
		for _, p := range c.stops {
			if t := (track{p, p}); over.Contains(p) && passes(route, p) && !slices.Contains(beside, t) {
				beside, more = append(beside, t), true
			}
		}
		if !more || try == 8 {
			return route
		}
	}
}

// runsAlong reports whether route has a cell of the given part of another
// line in common with it, going the same way.
func (c *course) runsAlong(route []Point, t track) bool {
	in := Rect{X: t.from.X, Y: t.from.Y, W: t.to.X - t.from.X + 1, H: t.to.Y - t.from.Y + 1}
	for i := 1; i < len(route); i++ {
		p, q := route[i-1], route[i]
		if (p.Y == q.Y) == t.level() && (in.Contains(p) || cellsIn(p, q, in) > 0) {
			return true
		}
	}
	return false
}

// union is the smallest rectangle that holds both a and b.
func union(a, b Rect) Rect {
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return Rect{X: x, Y: y, W: max(a.Right(), b.Right()) - x + 1, H: max(a.Bottom(), b.Bottom()) - y + 1}
}

// search returns the best route from end a to end b that there is along
// the rows and columns that the given boxes and parts of lines account for,
// or nil if there is none. They are the ones that the route may have to go
// round or keep off; the others count for what a route costs all the same.
//
// An attached end is left through the cell next to it on the way out, so
// what is looked for is a way from that cell of the one end to that cell of
// the other, or to the other end itself if that is free. It is looked for
// along some rows and columns only: the ones the two cells are in and the
// ones next to them, the ones half way between the two cells, and the ones
// one and two cells outside every box that counts, which are the two at the
// ends and the given ones, and the ones on either side of the given parts
// of lines. The best route makes its corners where those cross: a route
// that turns anywhere else can be pushed sideways onto them without getting
// worse.
//
// The way through the crossings is found by searchAlong (search.go). A
// cell behind a box costs far more than any way round, so the route goes
// behind one only where there is no way round, and then behind as little
// as it can.
func (c *course) search(round []*Box, beside []track) []Point {
	a, b := c.a, c.b
	if a.out == 0 {
		turned := *c
		turned.a, turned.b = b, a
		return reversedOrNil(turned.search(round, beside))
	}
	d := c.d
	canvas := d.Bounds()
	start, goal := a.at.to(a.out), b.at
	if b.out != 0 {
		goal = b.at.to(b.out)
	}
	if !canvas.Contains(start) || !canvas.Contains(goal) {
		return nil
	}
	// Two ends that face each other in one row or column, with nothing in
	// between: straight across.
	if b.out == a.out.opposite() && dirOf(a.at, b.at) == a.out && c.behind([]Point{a.at, b.at}) == 0 {
		return []Point{a.at, b.at}
	}

	route, _ := c.searchAlong(c.grid(round, beside))
	return route
}

// grid returns the columns and rows that a search looks along, given the
// boxes and parts of lines that it should find ways round.
func (c *course) grid(round []*Box, beside []track) (xs, ys []int) {
	a, b := c.a, c.b
	start, goal := a.at.to(a.out), b.at
	if b.out != 0 {
		goal = b.at.to(b.out)
	}
	mid := Point{X: (start.X + goal.X) / 2, Y: (start.Y + goal.Y) / 2}
	xs = []int{mid.X, start.X - 1, start.X, start.X + 1, goal.X - 1, goal.X, goal.X + 1}
	ys = []int{mid.Y, start.Y - 1, start.Y, start.Y + 1, goal.Y - 1, goal.Y, goal.Y + 1}
	for _, box := range append([]*Box{a.box, b.box}, round...) {
		if box != nil {
			r := box.Rect
			xs = append(xs, r.X-2, r.X-1, r.Right()+1, r.Right()+2)
			ys = append(ys, r.Y-2, r.Y-1, r.Bottom()+1, r.Bottom()+2)
		}
	}
	// Beside another line, and past its two ends.
	for _, t := range beside {
		if t.level() {
			xs, ys = append(xs, t.from.X-1, t.to.X+1), append(ys, t.from.Y-1, t.from.Y+1)
		} else {
			xs, ys = append(xs, t.from.X-1, t.from.X+1), append(ys, t.from.Y-1, t.to.Y+1)
		}
	}
	canvas := c.d.Bounds()
	return gridLines(xs, canvas.W), gridLines(ys, canvas.H)
}

// between counts the whole numbers between p and q, which is the larger,
// that are from lo to hi.
func between(p, q, lo, hi int) int {
	return max(min(q-1, hi)-max(p+1, lo)+1, 0)
}

// gridLines returns the rows or columns to search along: those of vals that
// are on a canvas of the given size, in order, each once.
func gridLines(vals []int, size int) []int {
	slices.Sort(vals)
	vals = slices.Compact(vals)
	return slices.DeleteFunc(vals, func(v int) bool { return v < 0 || v >= size })
}

func reversedOrNil(pts []Point) []Point {
	if pts == nil {
		return nil
	}
	return reversed(pts)
}
