package diagram

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// across puts boxes a and b on a canvas with a straight line from the one
// to the other, and box x above the middle of it:
//
//	                ┌─────┐
//	                │  x  │
//	                └─────┘
//	┌─────┐                         ┌─────┐
//	│  a  ├────────────────────────►│  b  │
//	└─────┘                         └─────┘
func across(t *testing.T) (d *Document, a, b, x *Box, line *Line) {
	t.Helper()
	d = New(44, 12)
	a = mustBox(t, d, 2, 5, 7, 3, "a")
	b = mustBox(t, d, 34, 5, 7, 3, "b")
	x = mustBox(t, d, 18, 0, 7, 3, "x")
	line = mustLine(t, d, Point{8, 6}, Point{34, 6})
	line.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	return d, a, b, x, line
}

func TestLineGoesRoundABoxInItsWay(t *testing.T) {
	d := New(44, 12)
	mustBox(t, d, 2, 2, 7, 3, "a")
	mustBox(t, d, 18, 2, 7, 3, "x")
	b := mustBox(t, d, 34, 7, 7, 3, "b")
	line := mustLine(t, d, Point{8, 3}, Point{12, 3}, Point{12, 8}, Point{34, 8})
	line.Ends[1].Arrow = true
	d.AttachLines()
	before := state(d)

	// Level with a, the straight line to b would run behind x.
	g := d.Drag([]Shape{b})
	g.Move(0, -5)
	wantDrawn(t, d, `


  ┌─────┐         ┌─────┐         ┌─────┐
  │  a  ├───────┐ │  x  │ ┌──────►│  b  │
  └─────┘       │ └─────┘ │       └─────┘
                │         │
                └─────────┘
`)
	if g.Behind != 0 {
		t.Errorf("Behind = %d with the line round the box", g.Behind)
	}
	// One row further up, the way over the top is the shorter one.
	g.Move(0, -1)
	wantDrawn(t, d, `
                ┌─────────┐
                │         │       ┌─────┐
  ┌─────┐       │ ┌─────┐ └──────►│  b  │
  │  a  ├───────┘ │  x  │         └─────┘
  └─────┘         └─────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(0, 6)
	if got := state(d); got != before {
		t.Errorf("moved back:\n%s\nwant\n%s", got, before)
	}
}

// A line that a box is moved onto goes round the box for as long as the
// box is there, and no longer.
func TestLineMakesWayForAMovedBox(t *testing.T) {
	d, _, _, x, line := across(t)
	before := state(d)
	straight := []Point{{8, 6}, {34, 6}}

	g := d.Drag([]Shape{x})
	g.Move(0, 3) // right above the line: not in its way
	if !slices.Equal(line.Points, straight) {
		t.Errorf("with the box above it the line is %v", line.Points)
	}
	g.Move(0, 2)
	wantDrawn(t, d, `





  ┌─────┐         ┌─────┐         ┌─────┐
  │  a  ├───────┐ │  x  │ ┌──────►│  b  │
  └─────┘       │ └─────┘ │       └─────┘
                │         │
                └─────────┘
`)
	g.Move(0, 1)
	wantDrawn(t, d, `




                ┌─────────┐
  ┌─────┐       │         │       ┌─────┐
  │  a  ├───────┘ ┌─────┐ └──────►│  b  │
  └─────┘         │  x  │         └─────┘
                  └─────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(0, 2) // past it
	if !slices.Equal(line.Points, straight) {
		t.Errorf("with the box below it the line is %v", line.Points)
	}
	g.Move(0, -3)
	g.Cancel()
	if got := state(d); got != before {
		t.Errorf("Cancel left\n%s\nwant\n%s", got, before)
	}
}

func TestLineMakesWayForAResizedBox(t *testing.T) {
	d, _, _, x, line := across(t)
	g := d.Drag([]Shape{x})
	g.Resize([]*Box{x}, BottomRight, 0, 5)
	wantDrawn(t, d, `
                  ┌─────┐
                  │     │
                  │     │
                  │  x  │
                  │     │
  ┌─────┐         │     │         ┌─────┐
  │  a  ├───────┐ │     │ ┌──────►│  b  │
  └─────┘       │ └─────┘ │       └─────┘
                │         │
                └─────────┘
`)
	g.Resize([]*Box{x}, BottomRight, 0, -5)
	if want := []Point{{8, 6}, {34, 6}}; !slices.Equal(line.Points, want) {
		t.Errorf("with the box small again the line is %v, want %v", line.Points, want)
	}
}

// A box from the top of the canvas to the bottom leaves no way round. The
// line then goes behind it, the short way, and the drag says so.
func TestLineWithNoWayRound(t *testing.T) {
	d, _, _, x, line := across(t)
	g := d.Drag([]Shape{x})
	g.Resize([]*Box{x}, BottomRight, 0, 9)
	wantDrawn(t, d, `
                  ┌─────┐
                  │     │
                  │     │
                  │     │
                  │     │
  ┌─────┐         │  x  │         ┌─────┐
  │  a  ├─────────┤     ├────────►│  b  │
  └─────┘         │     │         └─────┘
                  │     │
                  │     │
                  │     │
                  └─────┘
`)
	if g.Behind != 1 {
		t.Errorf("Behind = %d, want 1", g.Behind)
	}
	if got := d.behind(line, line.Points); got != 7 {
		t.Errorf("%d cells of the line are behind the box, want its width, 7", got)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	// One row of room is a way round.
	g.Resize([]*Box{x}, BottomRight, 0, -1)
	wantDrawn(t, d, `
                  ┌─────┐
                  │     │
                  │     │
                  │     │
                  │     │
  ┌─────┐         │  x  │         ┌─────┐
  │  a  ├───────┐ │     │ ┌──────►│  b  │
  └─────┘       │ │     │ │       └─────┘
                │ │     │ │
                │ │     │ │
                │ └─────┘ │
                └─────────┘
`)
	if g.Behind != 0 {
		t.Errorf("Behind = %d with the line round the box", g.Behind)
	}
}

// Boxes and the line between them, moved together, keep the line as it is
// except where that takes it across a box that stays.
func TestLineTakenAcrossABox(t *testing.T) {
	d := New(44, 14)
	a := mustBox(t, d, 2, 1, 7, 3, "a")
	b := mustBox(t, d, 20, 1, 7, 3, "b")
	mustBox(t, d, 12, 7, 5, 3, "x")
	line := mustLine(t, d, Point{8, 2}, Point{20, 2})
	line.Ends[1].Arrow = true
	d.AttachLines()

	g := d.Drag([]Shape{a, b, line})
	g.Move(0, 6)
	wantDrawn(t, d, `







  ┌─────┐   ┌───┐   ┌─────┐
  │  a  ├─┐ │ x │ ┌►│  b  │
  └─────┘ │ └───┘ │ └─────┘
          │       │
          └───────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(0, 4)
	if want := []Point{{8, 12}, {20, 12}}; !slices.Equal(line.Points, want) {
		t.Errorf("past the box the line is %v, want %v", line.Points, want)
	}
}

// A box that holds the box at one end of a line is not in the line's way:
// the line shows inside it. The other boxes in there are.
func TestLineOutOfAContainer(t *testing.T) {
	d := New(30, 12)
	mustBox(t, d, 1, 1, 14, 9, "vpc")
	mustBox(t, d, 3, 4, 5, 3, "a")
	c := mustBox(t, d, 10, 2, 4, 3, "c")
	b := mustBox(t, d, 22, 7, 6, 3, "b")
	line := mustLine(t, d, Point{7, 5}, Point{18, 5}, Point{18, 8}, Point{22, 8})
	line.Ends[1].Arrow = true
	d.AttachLines()

	g := d.Drag([]Shape{b})
	g.Move(0, -3)
	wantDrawn(t, d, `

 ┌────────────┐
 │ vpc    ┌──┐│
 │        │c ││
 │ ┌───┐  └──┘│       ┌────┐
 │ │ a ├──────┼──────►│ b  │
 │ └───┘      │       └────┘
 │            │
 │            │
 └────────────┘
`)
	g.Cancel()

	g = d.Drag([]Shape{c})
	g.Move(0, 2)
	wantDrawn(t, d, `

 ┌────────────┐
 │ vpc        │
 │            │
 │ ┌───┐  ┌──┐│
 │ │ a ├─┐│c ││
 │ └───┘ │└──┘│
 │       │    │       ┌────┐
 │       └────┼──────►│ b  │
 └────────────┘       └────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// Two boxes pushed together leave the line between them no cell to show
// in. It stays between them, out of sight, and does not go round.
func TestLineBetweenBoxesThatTouch(t *testing.T) {
	d := New(40, 14)
	a := mustBox(t, d, 2, 3, 9, 7, "a")
	b := mustBox(t, d, 16, 3, 9, 7, "b")
	line := mustLine(t, d, Point{10, 5}, Point{13, 5}, Point{13, 7}, Point{16, 7})
	line.Ends[0].Arrow, line.Ends[1].Arrow = true, true
	d.AttachLines()
	before := state(d)

	g := d.Drag([]Shape{b})
	g.Move(-4, 0)
	wantDrawn(t, d, `



  ┌───────┐ ┌───────┐
  │       │ │       │
  │       │◄│       │
  │   a   │││   b   │
  │       │►│       │
  │       │ │       │
  └───────┘ └───────┘
`)
	g.Move(-1, 0)
	wantDrawn(t, d, `



  ┌───────┐┌───────┐
  │       ││       │
  │       ││       │
  │   a   ├┤   b   │
  │       ││       │
  │       ││       │
  └───────┘└───────┘
`)
	for moved := 5; moved < 14; moved++ {
		if err := checkAttached(d); err != nil {
			t.Fatal(err)
		}
		both := Extent([]Shape{a, b})
		if !both.ContainsRect(line.Bounds()) {
			t.Errorf("moved %d: the line %v leaves the boxes, which are %+v together", moved, line.Points, both)
		}
		if n := len(line.Points) - 2; n > 4 {
			t.Errorf("moved %d: the line %v has %d corners", moved, line.Points, n)
		}
		g.Move(-1, 0)
	}
	g.Move(14, 0)
	if got := state(d); got != before {
		t.Errorf("moved apart again:\n%s\nwant\n%s", got, before)
	}
}

// A new box put on a line between two others: the line goes round it.
func TestGoRound(t *testing.T) {
	d, _, _, _, line := across(t)
	free := mustLine(t, d, Point{12, 9}, Point{30, 9})
	in := mustBox(t, d, 19, 5, 5, 6, "new")
	if n := d.GoRound([]*Box{in}); n != 1 {
		t.Errorf("GoRound changed %d lines, want 1", n)
	}
	// The line with no end on a box is not one to route.
	wantDrawn(t, d, `
                  ┌─────┐
                  │  x  │
                  └─────┘

                 ┌───────┐
  ┌─────┐        │ ┌───┐ │        ┌─────┐
  │  a  ├────────┘ │   │ └───────►│  b  │
  └─────┘          │new│          └─────┘
                   │   │
            ───────┤   ├───────
                   └───┘
`)
	if want := []Point{{12, 9}, {30, 9}}; !slices.Equal(free.Points, want) {
		t.Errorf("the free line is %v, want %v", free.Points, want)
	}
	if n := d.GoRound([]*Box{in}); n != 0 {
		t.Errorf("GoRound again changed %d lines", n)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	if got := d.behind(line, line.Points); got != 0 {
		t.Errorf("%d cells of the line are still behind a box", got)
	}
}

// fewestBehind works out, cell by cell, the fewest cells that any way from
// one cell to another has behind the given boxes, the first cell included.
func fewestBehind(d *Document, from, to Point, boxes []Rect) int {
	cells := func(p Point) int {
		n := 0
		for _, r := range boxes {
			if r.Contains(p) {
				n++
			}
		}
		return n
	}
	const far = 1 << 30
	best := make([]int, d.w*d.h)
	for i := range best {
		best[i] = far
	}
	best[from.Y*d.w+from.X] = cells(from)
	for changed := true; changed; {
		changed = false
		for y := 0; y < d.h; y++ {
			for x := 0; x < d.w; x++ {
				p := Point{x, y}
				for _, q := range []Point{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
					if !d.Bounds().Contains(q) {
						continue
					}
					if n := best[q.Y*d.w+q.X] + cells(p); n < best[y*d.w+x] {
						best[y*d.w+x], changed = n, true
					}
				}
			}
		}
	}
	return best[to.Y*d.w+to.X]
}

// Random boxes with a line between two of them: the line never has more of
// it behind boxes than it must, which a search of every cell of the canvas
// tells. So it goes round wherever there is a way round.
func TestRoutesGoRoundWhereTheyCan(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	sides := []Dir{North, East, South, West}
	round, blocked := 0, 0
	for tries := 0; tries < 600; tries++ {
		d := New(30+rng.Intn(30), 14+rng.Intn(14))
		var boxes []*Box
		if rng.Intn(2) == 0 {
			// One from the top of the canvas to the bottom, or all but:
			// what is on its two sides has no way round it, or a narrow
			// one.
			w := 2 + rng.Intn(4)
			mustBox(t, d, 8+rng.Intn(d.w-16-w), 0, w, d.h-rng.Intn(3), "")
		}
		walls := d.Boxes()
		for i := 3 + rng.Intn(6); i > 0; i-- {
			w, h := 2+rng.Intn(9), 2+rng.Intn(5)
			r := Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}
			if slices.ContainsFunc(walls, func(b *Box) bool { return grown(b.Rect).Overlaps(r) }) {
				continue
			}
			// Apart, so that what is behind a box is behind one box only.
			if slices.ContainsFunc(boxes, func(b *Box) bool { return grown(b.Rect).Overlaps(r) }) {
				continue
			}
			boxes = append(boxes, mustBox(t, d, r.X, r.Y, r.W, r.H, ""))
		}
		if len(boxes) < 3 {
			continue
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
		pts, ok := d.reroute(l, l.Points)
		if !ok {
			t.Fatalf("no route from %+v on %+v to %+v on %+v", from, a.Rect, to, b.Rect)
		}
		l.Points = pts
		where := fmt.Sprintf("try %d, %v:\n%s", tries, pts, draw(d))
		if err := checkAttached(d); err != nil {
			t.Fatalf("%v\n%s", err, where)
		}

		var all []Rect
		for _, box := range d.Boxes() {
			all = append(all, box.Rect)
		}
		// The two ends are on their boxes, which is not behind them.
		got := -2
		for _, r := range all {
			got += cellsBehind(pts, r)
		}
		want := fewestBehind(d, start, goal, all)
		if got != want {
			t.Fatalf("%d cells of the line are behind boxes, and %d is the fewest there can be\n%s", got, want, where)
		}
		if want == 0 {
			round++
		} else {
			blocked++
		}
		if n := len(pts) - 2; want == 0 && n > 8 {
			t.Errorf("%d corners\n%s", n, where)
		}
	}
	if round < 300 || blocked < 10 {
		t.Errorf("%d lines with a way round and %d without: the test is not trying much", round, blocked)
	}
}

// The rows and columns a search looks along are enough: looking along
// every row and column of the canvas finds nothing better. It also shows
// that what the cells between two crossings are counted to cost is what
// they cost one by one.
func TestSearchLooksAlongEnoughRows(t *testing.T) {
	rng := rand.New(rand.NewSource(23))
	sides := []Dir{North, East, South, West}
	searched := 0
	for tries := 0; tries < 2000; tries++ {
		d := New(24+rng.Intn(30), 12+rng.Intn(14))
		var boxes []*Box
		for i := 3 + rng.Intn(5); i > 0; i-- {
			w, h := 2+rng.Intn(8), 2+rng.Intn(5)
			if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
				boxes = append(boxes, b)
			}
		}
		// Lines to keep apart from, anywhere, and single cells to keep
		// off.
		var apart []keep
		for i := rng.Intn(4); i > 0; i-- {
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
		// Not two boxes that touch: the line between them is one that
		// takes the short way out of sight, and may turn in a cell that
		// no box accounts for.
		if grown(a.Rect).Overlaps(b.Rect) {
			continue
		}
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
		if rng.Intn(4) == 0 {
			// A free end, wherever the first try of a line put it.
			l.Ends[1].Attach = Attach{}
		}
		c := d.course(l, l.Points, apart...)
		if c.a.out == 0 || c.a.at == c.b.at {
			continue
		}
		beside := c.tracks
		for _, p := range c.stops {
			beside = append(beside, track{p, p})
		}
		route, cost := c.searchAlong(c.grid(c.walls, beside))
		var xs, ys []int
		for x := 0; x < d.w; x++ {
			xs = append(xs, x)
		}
		for y := 0; y < d.h; y++ {
			ys = append(ys, y)
		}
		all, least := c.searchAlong(xs, ys)
		if (route == nil) != (all == nil) || cost != least {
			t.Fatalf("try %d: %v costs %d, and along every row and column %v costs %d\n%s", tries, route, cost, all, least, draw(d))
		}
		if route != nil {
			searched++
		}
	}
	if searched < 1000 {
		t.Errorf("only %d searches: the test is not trying much", searched)
	}
}

// hub puts a box in the middle of four others, with a line from it or to
// it for each of them:
//
//	                        ┌───────┐
//	                        │ auth  │
//	                        └───────┘
//	                            ▲
//	                            │
//	┌───────┐               ┌───┴───┐               ┌───────┐
//	│  web  ├──────────────►│  api  ├──────────────►│  db   │
//	└───────┘               └───┬───┘               └───────┘
//	                            │
//	                            ▼
//	                        ┌───────┐
//	                        │  log  │
//	                        └───────┘
func hub(t *testing.T) (d *Document, api *Box, lines []*Line) {
	t.Helper()
	d = New(76, 24)
	mustBox(t, d, 2, 9, 9, 5, "web")
	api = mustBox(t, d, 26, 9, 9, 5, "api")
	mustBox(t, d, 50, 9, 9, 5, "db")
	mustBox(t, d, 26, 1, 9, 5, "auth")
	mustBox(t, d, 26, 17, 9, 5, "log")
	for _, pts := range [][]Point{
		{{10, 11}, {26, 11}},
		{{34, 11}, {50, 11}},
		{{30, 9}, {30, 5}},
		{{30, 13}, {30, 17}},
	} {
		l := mustLine(t, d, pts...)
		l.Ends[1].Arrow = true
		lines = append(lines, l)
	}
	if n := d.AttachLines(); n != 8 {
		t.Fatalf("AttachLines attached %d ends, want 8", n)
	}
	return d, api, lines
}

// The lines of a box that is moved among other boxes go round the boxes
// and keep apart from each other: no two of them run along the same cells,
// and none turns in the cell where another meets its box. Each is on sides
// of its boxes that face each other, between the corners, and comes to its
// arrow head straight.
func TestLinesKeepApart(t *testing.T) {
	for _, to := range [][2]int{{-24, 8}, {24, 8}, {-24, -8}, {38, 0}, {-12, 8}, {12, -8}, {0, -3}, {5, -1}, {-9, 4}, {24, -8}, {38, 8}, {40, -6}} {
		d, api, lines := hub(t)
		g := d.Drag([]Shape{api})
		if dx, dy := g.Move(to[0], to[1]); dx != to[0] || dy != to[1] {
			t.Fatalf("moved by %d,%d, want %v", dx, dy, to)
		}
		where := fmt.Sprintf("api moved by %v:\n%s", to, draw(d))
		if err := checkAttached(d); err != nil {
			t.Fatalf("%v\n%s", err, where)
		}
		if g.Behind != 0 {
			t.Errorf("%d lines pass behind a box\n%s", g.Behind, where)
		}
		for i, l := range lines {
			if n := d.behind(l, l.Points); n != 0 {
				t.Errorf("line %d has %d cells behind a box\n%s", i, n, where)
			}
			// The arrow head is on the cell before the box, and the line
			// comes to that cell straight: it turns no nearer than the
			// cell before it.
			if n := len(l.Points); n > 2 && abs(l.Points[n-1].X-l.Points[n-2].X)+abs(l.Points[n-1].Y-l.Points[n-2].Y) < 2 {
				t.Errorf("line %d turns in the cell of its arrow head\n%s", i, where)
			}
			// Each end is on a side of its box that faces the other box.
			for e, end := range l.Ends {
				b, far := d.Box(end.Attach.Box), d.Box(l.Ends[1-e].Attach.Box)
				if !faces(end.Attach.Side, b.Rect, far.Rect) {
					t.Errorf("line %d: end %d is on a side that does not face the other box\n%s", i, e, where)
				}
				if o := end.Attach.Offset; o == 0 || o == end.Attach.length(b)-1 {
					t.Errorf("line %d: end %d is on a corner of its box\n%s", i, e, where)
				}
			}
			for j, m := range lines {
				if i == j {
					continue
				}
				if i < j && runTogether(l.Points, m.Points) {
					t.Errorf("lines %d and %d run along each other\n%s", i, j, where)
				}
				if i < j && (l.Points[0] == m.Points[0] || l.Points[len(l.Points)-1] == m.Points[len(m.Points)-1]) {
					t.Errorf("lines %d and %d are on the same cell of a box\n%s", i, j, where)
				}
				// The cells next to the boxes at the ends of m, where its
				// arrow head is, are its own.
				n := len(m.Points)
				for _, out := range []Point{m.Points[0].to(dirOf(m.Points[0], m.Points[1])), m.Points[n-1].to(dirOf(m.Points[n-1], m.Points[n-2]))} {
					if cellsBehind(l.Points, Rect{out.X, out.Y, 1, 1}) != 0 {
						t.Errorf("line %d passes %v, where line %d leaves its box\n%s", i, out, j, where)
					}
				}
				// So is the cell behind its arrow head: a line that crossed
				// there would cut the head off from its line.
				if back := m.Points[n-1].to(dirOf(m.Points[n-1], m.Points[n-2])).to(dirOf(m.Points[n-1], m.Points[n-2])); passes(l.Points, back) {
					t.Errorf("line %d passes %v, right behind the arrow head of line %d\n%s", i, back, j, where)
				}
			}
		}
	}
}

// Lines that were drawn to share cells, as two that leave a box together
// and part further on, may go on sharing them.
func TestLinesDrawnTogetherStayTogether(t *testing.T) {
	d := New(40, 12)
	a := mustBox(t, d, 2, 4, 7, 3, "a")
	mustBox(t, d, 24, 1, 7, 3, "b")
	mustBox(t, d, 24, 7, 7, 3, "c")
	up := mustLine(t, d, Point{8, 5}, Point{16, 5}, Point{16, 2}, Point{24, 2})
	down := mustLine(t, d, Point{8, 5}, Point{16, 5}, Point{16, 8}, Point{24, 8})
	up.Ends[1].Arrow, down.Ends[1].Arrow = true, true
	if n := d.AttachLines(); n != 4 {
		t.Fatalf("AttachLines attached %d ends, want 4", n)
	}

	g := d.Drag([]Shape{a})
	g.Move(3, 0)
	wantDrawn(t, d, `

                        ┌─────┐
                ┌──────►│  b  │
                │       └─────┘
     ┌─────┐    │
     │  a  ├────┤
     └─────┘    │
                │       ┌─────┐
                └──────►│  c  │
                        └─────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// A box that goes past the box at the other end of its line has the line
// on its other side, and so has the other box. Back where it was, it has
// the line as it was.
func TestLineTurnsToTheSideThatFaces(t *testing.T) {
	d := New(60, 20)
	api, db, line := joined(t, d)
	d.MoveShapes([]Shape{api, db}, 14, 6) // api at 16,7 and db at 34,7
	before := state(d)
	sides := func() [2]Dir { return [2]Dir{line.Ends[0].Attach.Side, line.Ends[1].Attach.Side} }

	g := d.Drag([]Shape{db})
	for _, tt := range []struct {
		dx, dy int
		want   [2]Dir
		pts    []Point
	}{
		{0, 0, [2]Dir{East, West}, []Point{{26, 9}, {34, 9}}},
		// Up and to the right, the sides still face each other.
		{2, -4, [2]Dir{East, West}, []Point{{26, 9}, {31, 9}, {31, 5}, {36, 5}}},
		// Above: the top of the one and the bottom of the other.
		{-16, -2, [2]Dir{North, South}, []Point{{23, 7}, {23, 5}}},
		// Past it on the left, a row down.
		{-18, 7, [2]Dir{West, East}, []Point{{16, 9}, {12, 9}}},
		// Below.
		{14, 6, [2]Dir{South, North}, []Point{{21, 11}, {21, 14}}},
		// And back.
		{18, -7, [2]Dir{East, West}, []Point{{26, 9}, {34, 9}}},
	} {
		if dx, dy := g.Move(tt.dx, tt.dy); dx != tt.dx || dy != tt.dy {
			t.Fatalf("moved by %d,%d, want %d,%d", dx, dy, tt.dx, tt.dy)
		}
		if err := checkAttached(d); err != nil {
			t.Fatal(err)
		}
		if got := sides(); got != tt.want || !slices.Equal(line.Points, tt.pts) {
			t.Errorf("db at %d,%d: the line is on sides %v by way of %v, want %v by way of %v\n%s", db.Rect.X, db.Rect.Y, got, line.Points, tt.want, tt.pts, draw(d))
		}
	}
	if got := state(d); got != before {
		t.Errorf("back where it was:\n%s\nwant\n%s", got, before)
	}
}

// A line that was drawn to the far side of a box stays there: it never
// faced the other box. So does a line across the inside of a box.
func TestLineDrawnRoundStaysRound(t *testing.T) {
	d := New(60, 20)
	api := mustBox(t, d, 2, 2, 11, 5, "api")
	db := mustBox(t, d, 24, 2, 11, 5, "db")
	round := mustLine(t, d, Point{12, 3}, Point{18, 3}, Point{18, 0}, Point{38, 0}, Point{38, 4}, Point{34, 4})
	divider := mustLine(t, d, Point{24, 5}, Point{34, 5})
	if n := d.AttachLines(); n != 4 {
		t.Fatalf("AttachLines attached %d ends, want 4", n)
	}
	g := d.Drag([]Shape{db})
	g.Move(0, 8)
	if err := checkAttached(d); err != nil {
		t.Fatal(err)
	}
	if got := round.Ends[1].Attach; got.Side != East || got.Box != db.id {
		t.Errorf("the far end is attached %+v, want it on the east side still\n%s", got, draw(d))
	}
	if got := round.Ends[0].Attach.Side; got != East {
		t.Errorf("the near end is on side %v, want east, which faces the box still\n%s", got, draw(d))
	}
	if a := divider.Ends; a[0].Attach.Side != West || a[1].Attach.Side != East || !a[0].Attach.Inside {
		t.Errorf("the divider is attached %+v\n%s", a, draw(d))
	}
	_ = api
}

// A line from a box to nowhere turns to the side that faces its free end,
// which stays where it is, and is level with it there. The line beside it
// is on that side already and stays; its far end, on a box that has not
// moved, turns to the side that faces the box that has.
func TestLineTurnsToFaceItsFreeEnd(t *testing.T) {
	d := New(60, 24)
	api := mustBox(t, d, 20, 9, 11, 5, "api")
	mustBox(t, d, 40, 16, 11, 5, "db")
	out := mustLine(t, d, Point{30, 11}, Point{38, 11})
	out.Ends[1].Arrow = true
	down := mustLine(t, d, Point{25, 13}, Point{25, 18}, Point{40, 18})
	down.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 3 {
		t.Fatalf("AttachLines attached %d ends, want 3", n)
	}

	// Up and across, to above the free end.
	g := d.Drag([]Shape{api})
	g.Move(12, -7)
	wantDrawn(t, d, `


                                ┌─────────┐
                                │         │
                                │   api   │
                                │         │
                                └────┬┬───┘
                                     ││
                                     ││
                                     ││
                                     ││
                                     │▼
                                     │
                                     │
                                     └───────┐
                                             ▼
                                        ┌─────────┐
                                        │         │
                                        │   db    │
                                        │         │
                                        └─────────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}
