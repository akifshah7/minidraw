package diagram

import (
	"math/rand"
	"runtime"
	"slices"
	"testing"
)

// searchesAlike checks that the search and the plain one it took the place
// of find the same route at the same cost along the given columns and rows.
func searchesAlike(t *testing.T, c *course, xs, ys []int, where func() string) bool {
	t.Helper()
	got, cost := c.searchAlong(xs, ys)
	want, least := c.searchAlongPlain(xs, ys)
	if !slices.Equal(got, want) || cost != least {
		t.Fatalf("%v costs %d, and the plain search finds %v, which costs %d\n%s", got, cost, want, least, where())
	}
	return got != nil
}

// every returns the numbers from 0 up to n.
func every(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// The search is guided towards the far end and takes the places it has
// reached in another order than a search with nothing to guide it, and it
// still finds the very route that one finds, not just one as cheap: random
// boxes, lines to keep apart from and cells to keep off, with a line from
// any side of one box to any side of another or to a free end, searched
// along the rows and columns a route is looked for on, along few of them
// and along every one of the canvas.
func TestSearchFindsWhatThePlainOneDoes(t *testing.T) {
	rng := rand.New(rand.NewSource(41))
	sides := []Dir{North, East, South, West}
	searched := 0
	for tries := 0; tries < 3000; tries++ {
		d := New(24+rng.Intn(40), 12+rng.Intn(20))
		var boxes []*Box
		for i := 3 + rng.Intn(8); i > 0; i-- {
			w, h := 2+rng.Intn(8), 2+rng.Intn(5)
			if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
				boxes = append(boxes, b)
			}
		}
		var apart []keep
		for i := rng.Intn(6); i > 0; i-- {
			p, q := Point{rng.Intn(d.w), rng.Intn(d.h)}, Point{rng.Intn(d.w), rng.Intn(d.h)}
			if p.X != q.X && p.Y != q.Y {
				apart = append(apart, keep{pts: []Point{p, {q.X, p.Y}, q}})
			}
		}
		for i := rng.Intn(4); i > 0; i-- {
			p := Point{rng.Intn(d.w), rng.Intn(d.h)}
			apart = append(apart, keep{[]Point{p}, []int{costShared, costByHead}[rng.Intn(2)]})
		}
		a, b := boxes[0], boxes[1]
		from := Attach{Box: a.id, Side: sides[rng.Intn(4)]}
		from.Offset = rng.Intn(from.length(a))
		to := Attach{Box: b.id, Side: sides[rng.Intn(4)]}
		to.Offset = rng.Intn(to.length(b))
		start, goal := from.Cell(a).to(from.Out()), to.Cell(b).to(to.Out())
		if !d.Bounds().Contains(start) || !d.Bounds().Contains(goal) {
			continue
		}
		l := mustLine(t, d, from.Cell(a), start)
		l.Ends[0].Attach, l.Ends[1].Attach = from, to
		l.Ends[rng.Intn(2)].Arrow = rng.Intn(2) == 0
		if rng.Intn(4) == 0 {
			// A free end, wherever the first try of a line put it.
			l.Ends[1].Attach = Attach{}
		}
		c := d.course(l, l.Points, apart...)
		if c.a.out == 0 {
			continue
		}
		beside := c.tracks
		for _, p := range c.stops {
			beside = append(beside, track{p, p})
		}
		where := func() string { return draw(d) }
		xs, ys := c.grid(c.walls, beside)
		found := searchesAlike(t, c, xs, ys, where)
		xs, ys = c.grid(nil, nil)
		searchesAlike(t, c, xs, ys, where)
		searchesAlike(t, c, every(d.w), every(d.h), where)
		if found {
			searched++
		}
	}
	if searched < 1500 {
		t.Errorf("only %d searches: the test is not trying much", searched)
	}
}

// The same in a crowded drawing, where a route costs many times what it
// would with nothing in its way, and what guides the search says least:
// boxes in rows with connectors between them, as a description opens.
func TestSearchFindsWhatThePlainOneDoesInACrowd(t *testing.T) {
	rng := rand.New(rand.NewSource(43))
	sides := []Dir{North, East, South, West}
	searched := 0
	for tries := 0; tries < 6; tries++ {
		d := New(150, 60)
		var boxes []*Box
		for y := 2; y+3 < d.h; y += 7 + rng.Intn(3) {
			for x := 2 + rng.Intn(6); x+12 < d.w; {
				w := 6 + rng.Intn(8)
				boxes = append(boxes, mustBox(t, d, x, y, w, 3+rng.Intn(2), ""))
				x += w + 4 + rng.Intn(4)
			}
		}
		for i := 0; i < 60; i++ {
			a, b := boxes[rng.Intn(len(boxes))], boxes[rng.Intn(len(boxes))]
			if a != b {
				d.Connect(a, b, true)
			}
		}
		none := func(*Line) bool { return false }
		for i := 0; i < 25; i++ {
			a, b := boxes[rng.Intn(len(boxes))], boxes[rng.Intn(len(boxes))]
			if a == b {
				continue
			}
			from := Attach{Box: a.id, Side: sides[rng.Intn(4)]}
			from.Offset = rng.Intn(from.length(a))
			to := Attach{Box: b.id, Side: sides[rng.Intn(4)]}
			to.Offset = rng.Intn(to.length(b))
			start, goal := from.Cell(a).to(from.Out()), to.Cell(b).to(to.Out())
			l := &Line{Points: []Point{from.Cell(a), start}}
			l.Ends[0].Attach, l.Ends[1].Attach = from, to
			l.Ends[1].Arrow = true
			c := d.course(l, []Point{from.Cell(a), to.Cell(b)}, d.apart(l, nil, none, none)...)
			if c.a.out == 0 || !d.Bounds().Contains(start) || !d.Bounds().Contains(goal) {
				continue
			}
			// The boxes near the two ends, as a route is first looked
			// for, then all of them, with more and more of the lines.
			var near []*Box
			reach := union(RectFromCorners(start, goal), union(a.Rect, b.Rect))
			for _, x := range c.walls {
				if x.Rect.Overlaps(grown(grown(reach))) {
					near = append(near, x)
				}
			}
			where := func() string { return draw(d) }
			for _, round := range [][]*Box{near, c.walls} {
				for _, lines := range []int{0, len(c.tracks) / 8, len(c.tracks)} {
					xs, ys := c.grid(round, c.tracks[:lines])
					if searchesAlike(t, c, xs, ys, where) {
						searched++
					}
				}
			}
		}
	}
	if searched < 500 {
		t.Errorf("only %d searches: the test is not trying much", searched)
	}
}

// What guides the search has to be the least that the corners still to
// come can cost, and has to fall by no more than a step costs, or the
// search could pass the best route by. fewestTurns is worked out for cells
// two apart: it is the same however far apart they are, and going one step
// on, with a corner or without, never saves more than that corner.
func TestFewestTurns(t *testing.T) {
	const size, mid = 21, 10
	step := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	// turns[x][y][heading] is the fewest corners from each cell of a
	// canvas, come to with each heading, to its middle heading e.
	for e := 0; e < 4; e++ {
		const far = 1 << 20
		var turns [size][size][4]int
		for x := range turns {
			for y := range turns[x] {
				turns[x][y] = [4]int{far, far, far, far}
			}
		}
		turns[mid][mid][e] = 0
		// Backwards from the middle: a place is one step before the
		// places it can go on to.
		for more := true; more; {
			more = false
			for x := range turns {
				for y := range turns[x] {
					for heading := range step {
						for dir, by := range step {
							nx, ny := x+by[0], y+by[1]
							if dir == heading^2 || nx < 0 || nx >= size || ny < 0 || ny >= size {
								continue
							}
							n := turns[nx][ny][dir]
							if dir != heading {
								n++
							}
							if n < turns[x][y][heading] {
								turns[x][y][heading], more = n, true
							}
						}
					}
				}
			}
		}
		for dx := -4; dx <= 4; dx++ {
			for dy := -4; dy <= 4; dy++ {
				for heading := range step {
					// The middle lies dx, dy from the cell.
					if got, want := fewestTurns[e][sideOf(dx, dy)][heading], turns[mid-dx][mid-dy][heading]; got != want {
						t.Errorf("heading %d to a cell %d,%d away, to come there heading %d: %d corners, and it takes %d", heading, dx, dy, e, got, want)
					}
					for dir, by := range step {
						if dir == heading^2 {
							continue
						}
						turned := 0
						if dir != heading {
							turned = 1
						}
						if here, on := fewestTurns[e][sideOf(dx, dy)][heading], fewestTurns[e][sideOf(dx-by[0], dy-by[1])][dir]; here > on+turned {
							t.Errorf("heading %d to a cell %d,%d away: %d corners, and after a step heading %d only %d", heading, dx, dy, here, dir, on)
						}
					}
				}
			}
		}
	}
}

// Places come off in the order of what they cost, whatever order they were
// put on in and however far apart their costs are, as long as none is put
// on that costs less than the last one taken off.
func TestReachedGivesTheCheapestFirst(t *testing.T) {
	rng := rand.New(rand.NewSource(47))
	for tries := 0; tries < 200; tries++ {
		var r reached
		r.none()
		var on []int
		last, node := 0, int32(0)
		spread := []int{3, 300, 70000, 1 << 28}[rng.Intn(4)]
		for steps := 0; steps < 400; steps++ {
			if len(on) == 0 || rng.Intn(5) < 3 {
				cost := last + rng.Intn(spread)
				if rng.Intn(3) == 0 {
					cost = last
				}
				r.push(place{cost, node})
				on = append(on, cost)
				node++
				continue
			}
			slices.Sort(on)
			p := r.pop()
			if p.least != on[0] {
				t.Fatalf("try %d: took off a place that costs %d, and the cheapest costs %d", tries, p.least, on[0])
			}
			last, on = p.least, on[1:]
		}
		if r.n != len(on) {
			t.Fatalf("try %d: %d places counted and %d on", tries, r.n, len(on))
		}
	}
}

// Connect routes the pairs of sides side by side where the machine has the
// processors for it, and one after the other where it has one: the
// connectors are the same.
func TestConnectIsTheSameOnOneProcessor(t *testing.T) {
	build := func() []byte {
		rng := rand.New(rand.NewSource(53))
		d := New(120, 50)
		var boxes []*Box
		for y := 2; y+3 < d.h; y += 8 {
			for x := 2 + rng.Intn(6); x+12 < d.w; {
				w := 6 + rng.Intn(8)
				boxes = append(boxes, mustBox(t, d, x, y, w, 3, ""))
				x += w + 4 + rng.Intn(4)
			}
		}
		for i := 0; i < 80; i++ {
			a, b := boxes[rng.Intn(len(boxes))], boxes[rng.Intn(len(boxes))]
			if a != b {
				if _, err := d.Connect(a, b, true); err != nil {
					t.Fatal(err)
				}
			}
		}
		return d.Encode()
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	side := build()
	runtime.GOMAXPROCS(1)
	if one := build(); string(one) != string(side) {
		t.Errorf("on one processor:\n%s\non four:\n%s", one, side)
	}
}
