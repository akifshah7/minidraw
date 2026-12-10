package diagram

import (
	"math/bits"
	"slices"
	"sync"
)

// This file is the search that route.go makes for a route: the way that
// costs least through the crossings of some columns and rows.
//
// A place in the search is a crossing together with the direction it was
// reached in, since what a step costs depends on whether it turns. The
// search goes on, over and over, from the place that could still be on the
// cheapest way of all: the one for which what it cost to get there and the
// least it can cost to go on from there to the far end come to the least
// (the A* algorithm). The least it can cost to go on is counted as if
// nothing were in the way: the cells that lie between the place and the far
// end, and the corners it takes to come to the far end the right way round,
// which may be none or as many as four. A corner is worth five hundred
// cells, so it is the corners that keep the search from going on in every
// direction: a place that has turned away from the far end is left for
// later, and most often never come back to.
//
// Nothing being in the way is seldom so where many lines meet. A line into
// a box that a dozen others are attached to has to cross them, run along
// some of them and turn more often than its two ends ask for, whichever
// way it comes, and with all of that left out of the count the search goes
// on from nearly every place there is before it is sure of the best way.
// So it is first made the other way round for a while: from the far end
// back towards the near one, to the places that are the least out of the
// way of a straight course first (searchBack). For each place it gets to,
// that says what going on from there to the far end really costs, and for
// every other place it says how much more than the count that costs at the
// least, since a way from there has to come past the places that the
// search back stopped at. The search from the near end counts that in, and
// leaves alone the places that only looked as if they led somewhere.
//
// Which of the ways that cost the same is taken does not depend on the
// order the places are come to in, or on which of them the search goes on
// from. It is said by a rule: a place is come to from the place before it
// that was itself the cheapest to get to, and of two as cheap from the
// first in the grid. That is the way a search finds which goes on from the
// cheapest place reached so far and has nothing to guide it, as this one
// once did (searchAlongPlain in the tests, which
// TestSearchFindsWhatThePlainOneDoes checks it against), so a line has the
// route it always had.

// searchAlong returns the best route from end a, which is attached to a
// box, to end b that makes its corners where the given columns and rows
// cross, and what the search counted it to cost. The columns and rows are
// in order, each once, and include the ones of the cells that the two ends
// are left through.
func (c *course) searchAlong(xs, ys []int) ([]Point, int) {
	a, b, d := c.a, c.b, c.d
	start, goal := a.at.to(a.out), b.at
	if b.out != 0 {
		goal = b.at.to(b.out)
	}
	w, h := len(xs), len(ys)
	if w == 0 || h == 0 {
		return nil, 0
	}
	s := spare.take()
	defer spare.give(s)
	s.crossings(c, xs, ys, start, goal)

	// A place is numbered by its crossing and the direction it was
	// reached in, which is one of dirs.
	dirs := [4]Dir{North, East, South, West}
	step := [4]int{-w, 1, w, -1}
	node := func(xi, yi, heading int) int { return (yi*w+xi)*4 + heading }
	const far = int(^uint(0) >> 1)
	cross, spots := s.cross, s.spots
	at := func(n int) Point { return Point{X: xs[n/4%w], Y: ys[n/4/w]} }
	sx, _ := slices.BinarySearch(xs, start.X)
	sy, _ := slices.BinarySearch(ys, start.Y)
	gx, _ := slices.BinarySearch(xs, goal.X)
	gy, _ := slices.BinarySearch(ys, goal.Y)
	// The way the goal is reached counts too: an attached end has one more
	// corner unless it is reached heading straight for it, and a free end
	// should point the way it did. It cannot be reached heading the way
	// the line has to leave it. extras is what that comes to for each
	// direction, or far.
	var extras [4]int
	for heading, dir := range dirs {
		switch {
		case b.out != 0 && dir == b.out:
			extras[heading] = far
		case b.out != 0 && dir != b.out.opposite():
			// A corner in the cell next to the box, like any other.
			total := costCorner
			if c.beside(goal) {
				total += costBeside
			}
			if c.headed(goal) {
				total += costHead
			}
			mid := Point{X: (start.X + goal.X) / 2, Y: (start.Y + goal.Y) / 2}
			if upright := b.out == North || b.out == South; (upright && goal.X != mid.X) || (!upright && goal.Y != mid.Y) {
				total += costOffMiddle
			}
			extras[heading] = total
		case b.out == 0 && b.want != 0 && dir != b.want:
			extras[heading] = costTurned
		}
	}
	arrive := func(n int) int {
		spent, extra := spots[n/4].spent[n%4], extras[n%4]
		if spent == far || extra == far {
			return far
		}
		return spent + extra
	}
	// The least that the corners still to come can cost, from a place on
	// each side of the goal and heading each way: the fewest that bring
	// the line to the goal in a direction it may be reached in, with the
	// one more that arrive counts for some of them.
	var corners [9][4]int
	for side := range corners {
		for heading := range dirs {
			least := far
			for e, dir := range dirs {
				more := 0
				switch {
				case b.out != 0 && dir == b.out:
					continue
				case b.out != 0 && dir != b.out.opposite(), b.out == 0 && b.want != 0 && dir != b.want:
					more = 1 // costTurned is no less than a corner
				}
				least = min(least, fewestTurns[e][side][heading]+more)
			}
			corners[side][heading] = least * costCorner
		}
	}

	first := node(sx, sy, slices.Index(dirs[:], a.out))
	goalAt := gy*w + gx
	s.reach(first / 4)
	s.reach(goalAt)
	// What going on from a place costs over and above its cells and
	// corners: what the search back found, for a place that it got to, and
	// the least that it found for the places it stopped at for any other.
	floor := s.searchBack(w, goalAt, first, &corners, &extras)
	over := s.over
	more := func(at, heading int) int {
		if spots[at].done&(wentBack<<heading) != 0 {
			return over[at*4+heading]
		}
		return floor
	}
	spots[first/4].spent[first%4] = 0
	todo := &s.todo
	todo.none()
	if m := more(first/4, first%4); m != far {
		todo.push(place{int(spots[first/4].left) + corners[spots[first/4].side][first%4] + m, int32(first)})
	}
	arrived := far
	for todo.n > 0 {
		next := todo.pop()
		cur := int(next.node)
		here, heading := cur/4, cur%4
		spot := &spots[here]
		if spot.done&(1<<heading) != 0 {
			continue
		}
		if next.least > arrived {
			break // nothing left can do better than the way already found
		}
		spot.done |= 1 << heading
		if here == goalAt {
			arrived = min(arrived, arrive(cur))
		}
		x, spent := &cross[here], spot.spent[heading]
		for turn, cost := range x.step {
			if turn == heading^2 || cost < 0 {
				continue // no turning back, and no leaving the grid
			}
			total := spent + cost
			if turn != heading {
				total += x.turn[turn&1]
			}
			s.reach(here + step[turn])
			to := &spots[here+step[turn]]
			if total >= to.spent[turn] {
				continue
			}
			to.spent[turn] = total
			// A place that cannot do better than the way already found
			// is never gone on from, nor one that the far end cannot be
			// reached from.
			m := more(here+step[turn], turn)
			if m == far {
				continue
			}
			if least := total + int(to.left) + corners[to.side][turn] + m; least <= arrived {
				todo.push(place{least, int32((here+step[turn])*4 + turn)})
			}
		}
	}

	best, bestCost := -1, far
	for heading := range dirs {
		n := node(gx, gy, heading)
		if total := arrive(n); total < bestCost {
			best, bestCost = n, total
		}
	}
	if best < 0 {
		return nil, 0
	}
	// Back along the way that was found, from each place to the one it was
	// come to from: the cheapest to get to of the ones that it is no dearer
	// to come from than was found, and of two as cheap the first in the
	// grid. Each of those is a place the search went on from, so what it
	// cost to get there is known.
	var route []Point
	if b.out != 0 {
		route = append(route, b.at)
	}
	for n := best; ; {
		route = append(route, at(n))
		if n == first {
			break
		}
		turn := n % 4
		before := n/4 - step[turn]
		s.reach(before)
		x, spot := &cross[before], &spots[before]
		came, least := -1, far
		for heading, spent := range spot.spent {
			if heading == turn^2 || spent == far {
				continue
			}
			total := spent + x.step[turn]
			if heading != turn {
				total += x.turn[turn&1]
			}
			if total == spots[n/4].spent[turn] && spent < least {
				came, least = heading, spent
			}
		}
		if came < 0 {
			return nil, 0 // not to be: every place was come to from one
		}
		n = before*4 + came
	}
	route = append(route, a.at)
	slices.Reverse(route)
	route, _ = tidyPoints(route, 0)
	if !d.routeFits(route, a, b) {
		return nil, 0
	}
	return route, bestCost
}

// wentBack marks, in spot.done, the places that the search back from the
// far end has gone on from: one bit for each direction, above the four of
// the search itself.
const wentBack = 1 << 4

// searchBack goes back from the far end of the line, which is at crossing
// goal of a grid w columns wide, towards the place first, where the search
// begins. It finds what going on from a place to the far end costs for
// the places it gets to, which it leaves in s.over as how much more that
// is than the least the cells and corners between them can cost
// (spot.left, and corners for the side the far end lies on and the
// direction the place is reached in). extras is what reaching the far end
// in each direction costs on top.
//
// The places are taken in the order of that difference, the least first.
// A way that costs more than its cells and corners costs it somewhere, and
// taken in this order the places are the ones where it has cost the least
// so far, wherever they are. So when the search stops, every place it has
// not gone on from costs at least as much more as the next one it would
// have taken: that is the floor it returns, which is far if it has run
// out of places, when no other place leads to the far end at all.
//
// It stops when it comes to first, which settles everything, or when it
// has gone on from one place in sixteen. Going back all the way would be
// a search like the one it is there to shorten; a short way back takes in
// what the lines round the far end cost to get past, which is most of
// what there is to find.
func (s *search) searchBack(w, goal, first int, corners *[9][4]int, extras *[4]int) (floor int) {
	const far = int(^uint(0) >> 1)
	cross, spots, over := s.cross, s.spots, s.over
	step := [4]int{-w, 1, w, -1}
	least := func(at, heading int) int { return int(spots[at].left) + corners[spots[at].side][heading] }
	todo := &s.todo
	todo.none()
	for heading, extra := range extras {
		if extra != far {
			over[goal*4+heading] = extra - least(goal, heading)
			todo.push(place{over[goal*4+heading], int32(goal*4 + heading)})
		}
	}
	for left := len(spots) / 4; todo.n > 0; left-- {
		next := todo.pop()
		cur := int(next.node)
		here, heading := cur/4, cur%4
		spot := &spots[here]
		if spot.done&(wentBack<<heading) != 0 {
			continue
		}
		if left <= 0 {
			return next.least
		}
		spot.done |= wentBack << heading
		if cur == first {
			return next.least
		}
		if cross[here].step[heading^2] < 0 {
			continue // at the edge of the grid: nothing comes from outside
		}
		// The places it is come to from are all at the crossing before
		// it, one for each direction that does not turn back.
		before := here - step[heading]
		s.reach(before)
		x := &cross[before]
		total := next.least + least(here, heading)
		for was := range step {
			if was == heading^2 {
				continue
			}
			cost := total + x.step[heading]
			if was != heading {
				cost += x.turn[heading&1]
			}
			if cost -= least(before, was); cost < over[before*4+was] {
				over[before*4+was] = cost
				todo.push(place{cost, int32(before*4 + was)})
			}
		}
	}
	return far
}

// search is what one search works on, kept from one search to the next so
// that the hundreds a drawing may take do not each ask for it anew.
type search struct {
	// What the cells cost on top of their length: the one at each crossing,
	// which depends on whether it is come to along the row (onRow) or
	// along the column (onCol), and the ones between it and the next
	// crossing to the east and to the south.
	onRow, onCol, east, south []int
	// lowX and lowY say where a column or row comes among the ones of the
	// grid (see lowest), and colOut and rowOut which of those are straight
	// out from an end of the line.
	lowX, lowY     []int32
	colOut, rowOut []bool
	// cross is what the steps and corners cost at each crossing, and spots
	// what the search has found out about it.
	cross []crossing
	spots []spot
	// made says which crossings are worked out for the search that is
	// going on, which is the one numbered search: the ones that hold its
	// number (see reach). The rest is what reach goes by.
	made   []uint32
	search uint32
	c      *course
	xs, ys []int
	goal   Point
	mid    Point
	// over is what the search back from the far end found (see
	// searchBack), for each place.
	over []int
	todo reached
}

// spare holds the searches that are not at work, for the next search to
// take one. A few are kept, and none that a search over a very large grid
// has left large.
var spare searches

type searches struct {
	sync.Mutex
	free []*search
}

func (f *searches) take() *search {
	f.Lock()
	defer f.Unlock()
	if n := len(f.free); n > 0 {
		s := f.free[n-1]
		f.free = f.free[:n-1]
		return s
	}
	return new(search)
}

func (f *searches) give(s *search) {
	const few, large = 4, 1 << 16
	s.c, s.xs, s.ys = nil, nil, nil
	f.Lock()
	defer f.Unlock()
	if len(f.free) < few && cap(s.cross) <= large && cap(s.todo.places) <= 8*large {
		f.free = append(f.free, s)
	}
}

// crossing is what going on from one crossing of the grid costs.
type crossing struct {
	// step is what it costs to go on to the next crossing to the north,
	// east, south and west, for its length and for the cells on the way
	// and the one there, or -1 where the grid ends.
	step [4]int
	// turn is what a corner here costs: one that turns north or south, and
	// one that turns east or west.
	turn [2]int
}

// spot is what a search knows of the four places at one crossing, one for
// each direction it can be reached in.
type spot struct {
	// spent is what it cost to get to each place, as far as is known.
	spent [4]int
	// left is what the cells from here to the goal cost at the least, and
	// side says where the goal lies from here (see fewestTurns).
	left int32
	side uint8
	// done has a bit for each place that the search has gone on from,
	// which is when what it cost to get there is known for good, and
	// another for each that the search back has gone on from (see wentBack).
	done uint8
}

// sized returns s with n elements, which hold whatever they did.
func sized[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	return s[:n]
}

// crossings gets ready what the steps and corners of a search along the
// given columns and rows cost, which reach then works out for the crossing
// in column xi and row yi in s.cross[yi*len(xs)+xi].
func (s *search) crossings(c *course, xs, ys []int, start, goal Point) {
	a, b := c.a, c.b
	w, h := len(xs), len(ys)
	n := w * h
	s.onRow, s.onCol, s.east, s.south = sized(s.onRow, n), sized(s.onCol, n), sized(s.east, n), sized(s.south, n)
	onRow, onCol, east, south := s.onRow, s.onCol, s.east, s.south
	clear(onRow)
	clear(onCol)
	clear(east)
	clear(south)
	s.lowX, s.lowY = lowest(s.lowX, xs), lowest(s.lowY, ys)
	colOf := func(x int) int { return low(s.lowX, xs, x) }
	rowOf := func(y int) int { return low(s.lowY, ys, y) }
	for _, area := range c.costs {
		x0, x1 := colOf(area.in.X), colOf(area.in.Right()+1)
		if x0 == w || x1 == 0 {
			continue // off to one side of the grid
		}
		y0, y1 := rowOf(area.in.Y), rowOf(area.in.Bottom()+1)
		for yi := y0; yi < y1; yi++ {
			for xi := x0; xi < x1; xi++ {
				onRow[yi*w+xi] += area.each
				onCol[yi*w+xi] += area.each
			}
			for xi := max(x0-1, 0); xi < min(x1, w-1); xi++ {
				east[yi*w+xi] += between(xs[xi], xs[xi+1], area.in.X, area.in.Right()) * area.each
			}
		}
		for xi := x0; xi < x1; xi++ {
			for yi := max(y0-1, 0); yi < min(y1, h-1); yi++ {
				south[yi*w+xi] += between(ys[yi], ys[yi+1], area.in.Y, area.in.Bottom()) * area.each
			}
		}
	}

	// Another line costs the cells it is in: a lot along it, little across.
	for _, t := range c.tracks {
		x0, x1 := colOf(t.from.X), colOf(t.to.X+1)
		if x0 == w || x1 == 0 {
			continue
		}
		y0, y1 := rowOf(t.from.Y), rowOf(t.to.Y+1)
		if t.level() {
			if y0 == y1 { // between two rows: crossed by the columns
				for xi := x0; xi < x1 && y0 > 0 && y0 < h; xi++ {
					south[(y0-1)*w+xi] += costMet
				}
				continue
			}
			for xi := x0; xi < x1; xi++ {
				onRow[y0*w+xi] += costShared
				onCol[y0*w+xi] += costMet
			}
			for xi := max(x0-1, 0); xi < min(x1, w-1); xi++ {
				east[y0*w+xi] += between(xs[xi], xs[xi+1], t.from.X, t.to.X) * costShared
			}
			continue
		}
		if x0 == x1 {
			for yi := y0; yi < y1 && x0 > 0 && x0 < w; yi++ {
				east[yi*w+x0-1] += costMet
			}
			continue
		}
		for yi := y0; yi < y1; yi++ {
			onCol[yi*w+x0] += costShared
			onRow[yi*w+x0] += costMet
		}
		for yi := max(y0-1, 0); yi < min(y1, h-1); yi++ {
			south[yi*w+x0] += between(ys[yi], ys[yi+1], t.from.Y, t.to.Y) * costShared
		}
	}

	// The cells straight out from an end, which cost nothing more: the
	// ones in its row if it points along the row, in its column otherwise.
	s.colOut, s.rowOut = sized(s.colOut, w), sized(s.rowOut, h)
	colOut, rowOut := s.colOut, s.rowOut
	clear(colOut)
	clear(rowOut)
	ahead := b.out
	if ahead == 0 {
		ahead = b.want
	}
	for _, end := range []struct {
		at  Point
		dir Dir
	}{{start, a.out}, {goal, ahead}} {
		switch end.dir {
		case East, West:
			if yi, ok := slices.BinarySearch(ys, end.at.Y); ok {
				rowOut[yi] = true
			}
		case North, South:
			if xi, ok := slices.BinarySearch(xs, end.at.X); ok {
				colOut[xi] = true
			}
		}
	}
	// The crossings themselves are worked out when the search first
	// comes to them (see reach): it seldom comes to them all.
	s.c, s.xs, s.ys, s.goal = c, xs, ys, goal
	s.mid = Point{X: (start.X + goal.X) / 2, Y: (start.Y + goal.Y) / 2}
	s.cross, s.spots, s.over, s.made = sized(s.cross, n), sized(s.spots, n), sized(s.over, 4*n), sized(s.made, n)
	if s.search++; s.search == 0 {
		// Every number has been used: none may be met again.
		clear(s.made[:cap(s.made)])
		s.search = 1
	}
}

// reach makes sure that the crossing numbered i, which the search has
// come to, is worked out: what the steps and corners there cost, and that
// the search knows nothing of it yet.
func (s *search) reach(i int) {
	if s.made[i] != s.search {
		s.work(i)
	}
}

// work is reach for a crossing that the search has not come to before.
func (s *search) work(i int) {
	const far = int(^uint(0) >> 1)
	s.made[i] = s.search
	xs, ys, onRow, onCol, east, south, colOut, rowOut := s.xs, s.ys, s.onRow, s.onCol, s.east, s.south, s.colOut, s.rowOut
	w, h := len(xs), len(ys)
	xi, yi := i%w, i/w
	x, y := xs[xi], ys[yi]
	// What the cells of a step cost for being aside: none if the step is
	// along the row or column of an end, and the one it comes to does not
	// if it is in one.
	aside := func(along, onto bool, length int) int {
		switch {
		case along:
			return 0
		case onto:
			return (length - 1) * costAside
		}
		return length * costAside
	}
	at := &s.cross[i]
	at.step = [4]int{-1, -1, -1, -1}
	if yi > 0 {
		length := y - ys[yi-1]
		at.step[0] = length*costCell + south[i-w] + onCol[i-w] + aside(colOut[xi], rowOut[yi-1], length)
	}
	if xi < w-1 {
		length := xs[xi+1] - x
		at.step[1] = length*costCell + east[i] + onRow[i+1] + aside(rowOut[yi], colOut[xi+1], length)
	}
	if yi < h-1 {
		length := ys[yi+1] - y
		at.step[2] = length*costCell + south[i] + onCol[i+w] + aside(colOut[xi], rowOut[yi+1], length)
	}
	if xi > 0 {
		length := x - xs[xi-1]
		at.step[3] = length*costCell + east[i-1] + onRow[i-1] + aside(rowOut[yi], colOut[xi-1], length)
	}
	at.turn = [2]int{costCorner, costCorner}
	if x != s.mid.X {
		at.turn[0] += costOffMiddle
	}
	if y != s.mid.Y {
		at.turn[1] += costOffMiddle
	}
	// A corner right next to a box the line is attached to, or in it, and
	// one in the cell that holds an arrow head of the line.
	if p := (Point{x, y}); s.c.beside(p) {
		at.turn[0] += costBeside
		at.turn[1] += costBeside
	}
	if p := (Point{x, y}); s.c.headed(p) {
		at.turn[0] += costHead
		at.turn[1] += costHead
	}
	s.spots[i] = spot{
		spent: [4]int{far, far, far, far},
		left:  int32((abs(s.goal.X-x) + abs(s.goal.Y-y)) * costCell),
		side:  uint8(sideOf(s.goal.X-x, s.goal.Y-y)),
	}
	*(*[4]int)(s.over[i*4:]) = [4]int{far, far, far, far}
}

// lowest returns, for each number from the first of vals to the last, how
// many of vals are less than it, in table if that has the room. vals are
// in order.
func lowest(table []int32, vals []int) []int32 {
	first := vals[0]
	table = sized(table, vals[len(vals)-1]-first+1)
	i := 0
	for v := range table {
		for vals[i] < first+v {
			i++
		}
		table[v] = int32(i)
	}
	return table
}

// low returns how many of vals are less than v, which is where v comes
// among them, given what lowest made of vals.
func low(table []int32, vals []int, v int) int {
	switch first := vals[0]; {
	case v <= first:
		return 0
	case v-first >= len(table):
		return len(vals)
	default:
		return int(table[v-first])
	}
}

// sideOf numbers the nine ways one cell can lie from another that is dx
// columns and dy rows away: to the left of it, level with it or to the
// right, and above it, level with it or below.
func sideOf(dx, dy int) int {
	sign := func(v int) int {
		switch {
		case v < 0:
			return 0
		case v == 0:
			return 1
		}
		return 2
	}
	return sign(dx)*3 + sign(dy)
}

// fewestTurns is the fewest corners a line needs, with nothing in its way,
// to come to a cell heading in direction e from a cell that the first lies
// from as side says (sideOf), which it has come to heading in direction
// heading: fewestTurns[e][side][heading], the directions counted north,
// east, south, west from 0. Like a route it never turns back on itself, so
// a line that heads away from where it has to go needs two corners to come
// round. How far apart the two cells are makes no difference.
var fewestTurns = func() (out [4][9][4]int) {
	// Worked out on a small canvas with the cell to come to in the middle
	// and room on every side for the way round it.
	const size, mid, off = 11, 5, 2
	step := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for side := 0; side < 9; side++ {
		for heading := 0; heading < 4; heading++ {
			const far = 1 << 20
			var turns [size][size][4]int
			for x := range turns {
				for y := range turns[x] {
					turns[x][y] = [4]int{far, far, far, far}
				}
			}
			turns[mid-(side/3-1)*off][mid-(side%3-1)*off][heading] = 0
			for more := true; more; {
				more = false
				for x := range turns {
					for y := range turns[x] {
						for was, n := range turns[x][y] {
							for dir, by := range step {
								nx, ny := x+by[0], y+by[1]
								if dir == was^2 || nx < 0 || nx >= size || ny < 0 || ny >= size {
									continue
								}
								to := n
								if dir != was {
									to++
								}
								if to < turns[nx][ny][dir] {
									turns[nx][ny][dir], more = to, true
								}
							}
						}
					}
				}
			}
			for e := 0; e < 4; e++ {
				out[e][side][heading] = turns[mid][mid][e]
			}
		}
	}
	return out
}()

// reached holds the places a search has got to and has still to go on
// from, each with the least that a way through it can cost in all, and
// gives them back the one that can cost least first. No place put on may
// cost less than the last one taken off did, which is so in a search: a
// place costs no less than the one it was come to from.
//
// That is what lets it do without a heap that is kept in order. A cost is
// taken as a number written in bytes, and a place is filed by the highest
// byte in which its cost differs from that of the last place taken off:
// the byte is its level, and the value of that byte its tray on the level.
// The places that differ in the lowest byte only are on level 0, each tray
// of which holds one cost, and the cheapest place is in the first tray in
// use there. When level 0 is empty, the cheapest is in the first tray in
// use of the lowest level that has any, and the places of that tray are
// filed again by the cheapest of them, which puts them all on lower
// levels. So a place is filed again a few times at the most, however far
// apart the costs are, and nothing is ever searched but the marks that
// say which trays are in use.
type reached struct {
	n    int
	last int
	// places are all the places put on, each with the one after it in its
	// tray, counted from 1, and trays the first place of each tray.
	places []filed
	trays  [bits.UintSize / 8][256]int32
	inUse  [bits.UintSize / 8][4]uint64
}

type place struct {
	least int
	node  int32
}

type filed struct {
	place
	next int32
}

// none takes every place off.
func (r *reached) none() {
	r.places = r.places[:0]
	clear(r.trays[:])
	clear(r.inUse[:])
	r.n, r.last = 0, 0
}

func (r *reached) push(p place) {
	r.places = append(r.places, filed{place: p})
	r.file(int32(len(r.places)))
	r.n++
}

// file puts a place, by its number, in the tray that its cost and the cost
// of the last place taken off give it.
func (r *reached) file(n int32) {
	p := &r.places[n-1]
	// Not to be, and it would be lost in a tray that is not looked in.
	p.least = max(p.least, r.last)
	level, i := 0, p.least&255
	if differ := uint(p.least ^ r.last); differ > 255 {
		level = (bits.Len(differ) - 1) / 8
		i = p.least >> (8 * level) & 255
	}
	p.next, r.trays[level][i] = r.trays[level][i], n
	r.inUse[level][i>>6] |= 1 << (i & 63)
}

// first returns the first tray in use on a level, and -1 if there is none.
func (r *reached) first(level int) int {
	// No tray before the one of the last place taken off is in use.
	for word := r.last >> (8*level + 6) & 3; word < 4; word++ {
		if marks := r.inUse[level][word]; marks != 0 {
			return word*64 + bits.TrailingZeros64(marks)
		}
	}
	return -1
}

// pop takes off a place that costs least, of the ones there are.
func (r *reached) pop() place {
	i := r.first(0)
	if i < 0 {
		level := 1
		for i = r.first(level); i < 0; i = r.first(level) {
			level++
		}
		all := r.trays[level][i]
		r.trays[level][i] = 0
		r.inUse[level][i>>6] &^= 1 << (i & 63)
		r.last = r.places[all-1].least
		for n := all; n != 0; n = r.places[n-1].next {
			r.last = min(r.last, r.places[n-1].least)
		}
		for n := all; n != 0; {
			next := r.places[n-1].next
			r.file(n)
			n = next
		}
		i = r.first(0)
	}
	p := &r.places[r.trays[0][i]-1]
	if r.trays[0][i] = p.next; p.next == 0 {
		r.inUse[0][i>>6] &^= 1 << (i & 63)
	}
	r.n--
	r.last = p.least
	return p.place
}
