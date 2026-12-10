package diagram

import "slices"

// searchAlongPlain is the search as it was first written, kept to check the
// one in search.go against: Dijkstra's algorithm with nothing to guide it,
// which goes on from the cheapest place reached so far and, of two as
// cheap, from the first in the grid, until the far end is the cheapest.
// Like searchAlong it returns the best route from end a, which is attached
// to a box, to end b that makes its corners where the given columns and
// rows cross, and what it counted the route to cost.
func (c *course) searchAlongPlain(xs, ys []int) ([]Point, int) {
	a, b, d := c.a, c.b, c.d
	start, goal := a.at.to(a.out), b.at
	if b.out != 0 {
		goal = b.at.to(b.out)
	}
	mid := Point{X: (start.X + goal.X) / 2, Y: (start.Y + goal.Y) / 2}
	w, h := len(xs), len(ys)

	// What the cells cost on top of their length: the one at each crossing,
	// which depends on whether it is come to along the row (onRow) or
	// along the column (onCol), and the ones between it and the next
	// crossing to the east and to the south.
	onRow, onCol := make([]int, w*h), make([]int, w*h)
	east, south := make([]int, w*h), make([]int, w*h)
	for _, area := range c.costs {
		x0, _ := slices.BinarySearch(xs, area.in.X)
		x1, _ := slices.BinarySearch(xs, area.in.Right()+1)
		y0, _ := slices.BinarySearch(ys, area.in.Y)
		y1, _ := slices.BinarySearch(ys, area.in.Bottom()+1)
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
		x0, _ := slices.BinarySearch(xs, t.from.X)
		x1, _ := slices.BinarySearch(xs, t.to.X+1)
		y0, _ := slices.BinarySearch(ys, t.from.Y)
		y1, _ := slices.BinarySearch(ys, t.to.Y+1)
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

	// A place in the search is a crossing together with the direction it
	// was reached in, since what a step costs depends on whether it turns.
	dirs := [4]Dir{North, East, South, West}
	node := func(xi, yi, heading int) int { return (yi*w+xi)*4 + heading }
	const far = int(^uint(0) >> 1)
	spent := make([]int, w*h*4)
	from := make([]int, len(spent))
	done := make([]bool, len(spent))
	for i := range spent {
		spent[i], from[i] = far, -1
	}
	at := func(n int) Point { return Point{X: xs[n/4%w], Y: ys[n/4/w]} }
	sx, _ := slices.BinarySearch(xs, start.X)
	sy, _ := slices.BinarySearch(ys, start.Y)
	gx, _ := slices.BinarySearch(xs, goal.X)
	gy, _ := slices.BinarySearch(ys, goal.Y)
	// The way the goal is reached counts too: an attached end has one more
	// corner unless it is reached heading straight for it, and a free end
	// should point the way it did. It cannot be reached heading the way
	// the line has to leave it.
	arrive := func(n int) int {
		dir := dirs[n%4]
		switch {
		case spent[n] == far, b.out != 0 && dir == b.out:
			return far
		case b.out != 0 && dir != b.out.opposite():
			// A corner in the cell next to the box, like any other.
			total := spent[n] + costCorner
			if c.beside(goal) {
				total += costBeside
			}
			if c.headed(goal) {
				total += costHead
			}
			if upright := b.out == North || b.out == South; (upright && goal.X != mid.X) || (!upright && goal.Y != mid.Y) {
				total += costOffMiddle
			}
			return total
		case b.out == 0 && b.want != 0 && dir != b.want:
			return spent[n] + costTurned
		}
		return spent[n]
	}
	// The cells straight out from an end: in its row if it points along
	// the row, in its column otherwise.
	ahead := b.out
	if ahead == 0 {
		ahead = b.want
	}
	straight := func(p, q Point) bool {
		for _, end := range []struct {
			at  Point
			dir Dir
		}{{start, a.out}, {goal, ahead}} {
			switch end.dir {
			case East, West:
				if p.Y == end.at.Y && q.Y == end.at.Y {
					return true
				}
			case North, South:
				if p.X == end.at.X && q.X == end.at.X {
					return true
				}
			}
		}
		return false
	}
	first := node(sx, sy, slices.Index(dirs[:], a.out))
	spent[first] = 0
	todo := plainReached{{0, first}}
	arrived := far
	for len(todo) > 0 {
		// The cheapest place not yet done, and of two as cheap the first in
		// the grid, so that the same search always gives the same route.
		cur := todo.pop()[1]
		if done[cur] {
			continue
		}
		if spent[cur] > arrived {
			break // nothing left can do better than the way already found
		}
		done[cur] = true
		xi, yi, heading := cur/4%w, cur/4/w, cur%4
		if xi == gx && yi == gy {
			arrived = min(arrived, arrive(cur))
		}
		p := at(cur)
		for turn, dir := range dirs {
			if turn == (heading+2)%4 {
				continue // no turning back
			}
			nx, ny := xi, yi
			switch dir {
			case North:
				ny--
			case South:
				ny++
			case West:
				nx--
			case East:
				nx++
			}
			if nx < 0 || nx >= w || ny < 0 || ny >= h {
				continue
			}
			// The cells on the way there, and the one there.
			var extra int
			switch dir {
			case North:
				extra = south[ny*w+nx] + onCol[ny*w+nx]
			case South:
				extra = south[yi*w+xi] + onCol[ny*w+nx]
			case West:
				extra = east[ny*w+nx] + onRow[ny*w+nx]
			case East:
				extra = east[yi*w+xi] + onRow[ny*w+nx]
			}
			next := node(nx, ny, turn)
			q := at(next)
			length := abs(q.X-p.X) + abs(q.Y-p.Y)
			total := spent[cur] + length*costCell + extra
			// The cells between two crossings are straight out from an
			// end only if the step is along its row or column.
			switch {
			case straight(p, q):
			case straight(q, q):
				total += (length - 1) * costAside
			default:
				total += length * costAside
			}
			if turn != heading {
				total += costCorner
				if c.beside(p) {
					total += costBeside
				}
				if c.headed(p) {
					total += costHead
				}
				if upright := dir == North || dir == South; (upright && p.X != mid.X) || (!upright && p.Y != mid.Y) {
					total += costOffMiddle
				}
			}
			if total < spent[next] {
				spent[next], from[next] = total, cur
				todo.push([2]int{total, next})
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
	var route []Point
	if b.out != 0 {
		route = append(route, b.at)
	}
	for n := best; n >= 0; n = from[n] {
		route = append(route, at(n))
	}
	route = append(route, a.at)
	slices.Reverse(route)
	route, _ = tidyPoints(route, 0)
	if !d.routeFits(route, a, b) {
		return nil, 0
	}
	return route, bestCost
}

// plainReached holds the places a search has got to and has still to go on
// from, each as what it cost to get there and its number. It is kept as a
// heap: the cheapest is at the front, and of two as cheap the one with the
// smaller number.
type plainReached [][2]int

func (r plainReached) before(i, j int) bool {
	return r[i][0] < r[j][0] || (r[i][0] == r[j][0] && r[i][1] < r[j][1])
}

func (r *plainReached) push(x [2]int) {
	h := append(*r, x)
	for i := len(h) - 1; i > 0; {
		up := (i - 1) / 2
		if !h.before(i, up) {
			break
		}
		h[i], h[up] = h[up], h[i]
		i = up
	}
	*r = h
}

// pop takes the place at the front off.
func (r *plainReached) pop() [2]int {
	h := *r
	front, last := h[0], len(h)-1
	h[0] = h[last]
	h = h[:last]
	for i := 0; ; {
		least := i
		for _, down := range [2]int{2*i + 1, 2*i + 2} {
			if down < last && h.before(down, least) {
				least = down
			}
		}
		if least == i {
			break
		}
		h[i], h[least] = h[least], h[i]
		i = least
	}
	*r = h
	return front
}
