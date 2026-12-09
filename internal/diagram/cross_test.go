package diagram

import (
	"fmt"
	"reflect"
	"testing"
)

// checkJoins compares what is drawn in every cell outside the boxes with
// the lines that are there, worked out from their points: lines that only
// pass through a cell, one along the row and one along the column, show a
// gap in the one going across and are not joined, and a cross is drawn
// only where a line ends or turns.
func checkJoins(d *Document) error {
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	// How many lines pass through each cell along its row and along its
	// column, and how many end or turn there.
	type count struct{ across, down, other int }
	counts := make([]count, d.w*d.h)
	for _, s := range d.Shapes() {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		pts, _ := tidyPoints(append([]Point(nil), l.Points...), 0)
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			span := RectFromCorners(a, b)
			for y := span.Y; y <= span.Bottom(); y++ {
				for x := span.X; x <= span.Right(); x++ {
					c := &counts[y*d.w+x]
					switch p := (Point{x, y}); {
					case p == a || p == b:
						c.other++
					case a.Y == b.Y:
						c.across++
					default:
						c.down++
					}
				}
			}
		}
	}
	for y := 0; y < d.h; y++ {
	cells:
		for x := 0; x < d.w; x++ {
			p := Point{x, y}
			for _, b := range d.Boxes() {
				if b.Rect.Contains(p) {
					continue cells
				}
			}
			cell := r.At(p)
			if cell.Head != 0 || cell.Ch != 0 {
				continue
			}
			across, down, other := counts[y*d.w+x].across, counts[y*d.w+x].down, counts[y*d.w+x].other
			got := cell.Rune()
			var want rune
			switch {
			case across > 0 && down > 0 && other == 0:
				want = '│' // they only cross
			case across > 0 && down > 0:
				want = '┼' // something ends on the crossing
			case across > 0 && other == 0:
				want = '─'
			case down > 0 && other == 0:
				want = '│'
			case got == '┼' && other < 2:
				return fmt.Errorf("%v shows ┼ with %d lines ending or turning there", p, other)
			default:
				continue
			}
			if got != want {
				return fmt.Errorf("%v shows %c, want %c: %d lines pass along the row, %d along the column, %d end or turn", p, got, want, across, down, other)
			}
		}
	}
	return nil
}

// crossings counts the cells in which the lines of d only cross.
func crossings(d *Document) int {
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	n := 0
	for y := 0; y < d.h; y++ {
		for x := 0; x < d.w; x++ {
			if r.At(Point{x, y}).Crossing() {
				n++
			}
		}
	}
	return n
}

// Whatever the boxes are moved to, at every step lines that cross show as
// crossing and lines that are joined show as joined.
func TestCrossingsAndJunctionsWhileBoxesMove(t *testing.T) {
	build := func() (*Document, []*Box) {
		d, _, _ := hub(t)
		// A line that ends on the one from web to api, and one that
		// crosses the one from api to db.
		mustLine(t, d, Point{18, 16}, Point{18, 11})
		mustLine(t, d, Point{42, 3}, Point{42, 20})
		return d, d.Boxes()
	}
	d, _ := build()
	wantDrawn(t, d, `

                          ┌───────┐
                          │       │
                          │ auth  │       │
                          │       │       │
                          └───────┘       │
                              ▲           │
                              │           │
                              │           │
  ┌───────┐               ┌───┴───┐       │       ┌───────┐
  │       │               │       │       │       │       │
  │  web  ├───────┬──────►│  api  ├───────│──────►│  db   │
  │       │       │       │       │       │       │       │
  └───────┘       │       └───┬───┘       │       └───────┘
                  │           │           │
                  │           │           │
                  │           ▼           │
                          ┌───────┐       │
                          │       │       │
                          │  log  │       │
                          │       │       │
                          └───────┘
`)
	steps, crossed := 0, 0
	for which := 0; which < 5; which++ {
		for _, path := range [][][2]int{
			{{1, 0}, {0, 1}},
			{{-1, 0}, {0, -1}},
			{{0, 1}, {-1, 0}},
			{{0, -1}, {1, 0}},
		} {
			d, boxes := build()
			g := d.Drag([]Shape{boxes[which]})
			for _, leg := range path {
				for n := 0; n < 24; n++ {
					if dx, dy := g.Move(leg[0], leg[1]); dx == 0 && dy == 0 {
						break
					}
					steps++
					crossed += crossings(d)
					if err := checkJoins(d); err != nil {
						t.Fatalf("box %q, leg %v, step %d: %v\n%s", boxes[which].Label, leg, n+1, err, draw(d))
					}
				}
			}
		}
	}
	if steps < 400 || crossed < steps {
		t.Errorf("%d steps with %d crossings: the test is not trying much", steps, crossed)
	}
}

// trunk puts boxes a and b on a canvas with a line from the one to the
// other, and a line from box c that ends on that line:
//
//	┌─────┐                         ┌─────┐
//	│  a  ├───────────┬────────────►│  b  │
//	└─────┘           │             └─────┘
//	                  │
//	               ┌──┴──┐
//	               │  c  │
//	               └─────┘
func trunk(t *testing.T) (d *Document, a, b, c *Box, line, branch *Line) {
	t.Helper()
	d = New(48, 16)
	a = mustBox(t, d, 2, 3, 7, 3, "a")
	b = mustBox(t, d, 34, 3, 7, 3, "b")
	c = mustBox(t, d, 17, 9, 7, 3, "c")
	line = mustLine(t, d, Point{8, 4}, Point{34, 4})
	line.Ends[1].Arrow = true
	branch = mustLine(t, d, Point{20, 9}, Point{20, 4})
	if n := d.AttachLines(); n != 3 {
		t.Fatalf("AttachLines attached %d ends, want 3", n)
	}
	return d, a, b, c, line, branch
}

// A cell where a line ends on another is a junction, and stays one: the
// line it is on still passes through it when it is routed again.
func TestJunctionStaysOnItsLine(t *testing.T) {
	joint := Point{20, 4}
	for _, tt := range []struct {
		name   string
		which  int // 0 for a, 1 for b
		dx, dy int
		want   string
	}{
		{"the far box down", 1, 0, 6, `



  ┌─────┐
  │  a  ├───────────┬─────┐
  └─────┘           │     │
                    │     │
                    │     │
                    │     │
                 ┌──┴──┐  │       ┌─────┐
                 │  c  │  └──────►│  b  │
                 └─────┘          └─────┘
`},
		{"the near box down", 0, 0, 7, `



                                  ┌─────┐
              ┌─────┬────────────►│  b  │
              │     │             └─────┘
              │     │
              │     │
              │     │
              │  ┌──┴──┐
  ┌─────┐     │  │  c  │
  │  a  ├─────┘  └─────┘
  └─────┘
`},
	} {
		d, a, b, _, line, branch := trunk(t)
		before := state(d)
		g := d.Drag([]Shape{[]*Box{a, b}[tt.which]})
		if dx, dy := g.Move(tt.dx, tt.dy); dx != tt.dx || dy != tt.dy {
			t.Fatalf("%s: moved by %d,%d", tt.name, dx, dy)
		}
		if !passes(line.Points, joint) {
			t.Errorf("%s: the line has left its junction at %v\n%s", tt.name, joint, draw(d))
		}
		if !reflect.DeepEqual(branch.Points, []Point{{20, 9}, joint}) {
			t.Errorf("%s: the line from c is now %v", tt.name, branch.Points)
		}
		wantDrawn(t, d, tt.want)
		if err := checkJoins(d); err != nil {
			t.Errorf("%s: %v\n%s", tt.name, err, draw(d))
		}
		if err := checkAttached(d); err != nil {
			t.Errorf("%s: %v", tt.name, err)
		}
		g.Cancel()
		if got := state(d); got != before {
			t.Errorf("%s: after Cancel\n%s\nwant\n%s", tt.name, got, before)
		}
	}
}

// A box that comes to lie on a junction leaves the line no way through
// it. The line is then routed as a whole, and is back on its junction when
// the box has moved on.
func TestJunctionUnderABox(t *testing.T) {
	d, a, _, _, line, _ := trunk(t)
	joint := Point{20, 4}
	g := d.Drag([]Shape{a})
	g.Move(15, 0) // a now lies on the junction
	if err := checkAttached(d); err != nil {
		t.Fatalf("%v\n%s", err, draw(d))
	}
	if n := d.behind(line, line.Points); n != 0 {
		t.Errorf("the line has %d cells behind a box\n%s", n, draw(d))
	}
	g.Move(-10, 0)
	if !passes(line.Points, joint) {
		t.Errorf("the line is not back on its junction at %v\n%s", joint, draw(d))
	}

	// Past the junction, the line could only come back to it over itself.
	// It takes the plain way to b instead.
	g.Move(15, -3)
	if passes(line.Points, joint) || overItself(line.Points) {
		t.Errorf("the line is %v\n%s", line.Points, draw(d))
	}
	wantDrawn(t, d, `
                      ┌─────┐
                      │  a  ├──┐
                      └─────┘  │
                               │  ┌─────┐
                    │          └─►│  b  │
                    │             └─────┘
                    │
                    │
                    │
                 ┌──┴──┐
                 │  c  │
                 └─────┘
`)
}

// A box moved onto a line between two of its junctions is gone round: the
// line gives up the junctions before it passes behind the box.
func TestBoxBetweenTwoJunctions(t *testing.T) {
	d, _, _, _, line, _ := trunk(t)
	mustLine(t, d, Point{28, 9}, Point{28, 4})
	x := mustBox(t, d, 22, 11, 5, 3, "x")
	if n := len(d.joints(line, line.Points)); n != 2 {
		t.Fatalf("the line has %d junctions, want 2", n)
	}
	g := d.Drag([]Shape{x})
	g.Move(0, -8) // onto the line, between the two
	if n := d.behind(line, line.Points); n != 0 || g.Behind != 0 {
		t.Errorf("the line has %d cells behind a box\n%s", n, draw(d))
	}
	wantDrawn(t, d, `

                   ┌────────────┐
                   │            │
  ┌─────┐          │  ┌───┐     │ ┌─────┐
  │  a  ├──────────┘│ │ x │ │   └►│  b  │
  └─────┘           │ └───┘ │     └─────┘
                    │       │
                    │       │
                    │       │
                 ┌──┴──┐    │
                 │  c  │
                 └─────┘
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(0, 8)
	if !reflect.DeepEqual(line.Points, []Point{{8, 4}, {34, 4}}) {
		t.Errorf("with the box back where it was the line is %v", line.Points)
	}
}

// A line that is routed again does not pass through the cell where
// another line ends, which would make the two look joined: it crosses that
// line a cell further on.
func TestLineKeepsOffTheEndOfAnother(t *testing.T) {
	d := New(48, 12)
	mustBox(t, d, 2, 2, 7, 3, "a")
	b := mustBox(t, d, 34, 2, 7, 3, "b")
	line := mustLine(t, d, Point{8, 3}, Point{34, 3})
	line.Ends[1].Arrow = true
	d.AttachLines()
	// Two lines in the row below, all the way from the one box to the
	// other but for a cell. Half way between the boxes, where the line
	// from a to b turns down by choice, is where the first of them ends.
	first := mustLine(t, d, Point{9, 5}, Point{21, 5})
	second := mustLine(t, d, Point{23, 5}, Point{33, 5})
	ends := []Point{{9, 5}, {21, 5}, {23, 5}, {33, 5}}

	// From three rows down on, b is clear of the row the two are in.
	g := d.Drag([]Shape{b})
	g.Move(0, 2)
	for n := 3; n <= 6; n++ {
		g.Move(0, 1)
		for _, end := range ends {
			if passes(line.Points, end) {
				t.Fatalf("b moved down by %d: the line passes %v, where another ends\n%s", n, end, draw(d))
			}
		}
		if err := checkJoins(d); err != nil {
			t.Fatalf("b moved down by %d: %v\n%s", n, err, draw(d))
		}
	}
	if !reflect.DeepEqual(first.Points, []Point{{9, 5}, {21, 5}}) || !reflect.DeepEqual(second.Points, []Point{{23, 5}, {33, 5}}) {
		t.Errorf("the other lines are now %v and %v", first.Points, second.Points)
	}
	wantDrawn(t, d, `


  ┌─────┐
  │  a  ├───────────────────────┐
  └─────┘                       │
         ───────────── ─────────│─
                                │
                                │
                                │ ┌─────┐
                                └►│  b  │
                                  └─────┘
`)
}

// Where lines only cross, the one going down is the one that shows, so it
// is the one picked first, whichever was drawn first.
func TestPickAtACrossing(t *testing.T) {
	d := New(12, 8)
	down := mustLine(t, d, Point{4, 0}, Point{4, 6})
	across := mustLine(t, d, Point{0, 3}, Point{8, 3})
	later := mustLine(t, d, Point{6, 0}, Point{6, 6})
	stub := mustLine(t, d, Point{8, 3}, Point{8, 6})
	for _, tt := range []struct {
		name string
		p    Point
		want []Shape
	}{
		{"the line going down was drawn first", Point{4, 3}, []Shape{down, across}},
		{"the line going down was drawn last", Point{6, 3}, []Shape{later, across}},
		{"a junction: the later line", Point{8, 3}, []Shape{stub, across}},
	} {
		if got := d.Pick(tt.p); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Pick(%v) = %v, want %v", tt.name, tt.p, names(got), names(tt.want))
		}
	}
}

// The cell where two lines cross belongs to the one going down: it is
// marked along with that line and not with the one going across.
func TestCrossingIsMarkedWithTheLineThatShows(t *testing.T) {
	d := New(12, 8)
	down := mustLine(t, d, Point{4, 0}, Point{4, 6})
	across := mustLine(t, d, Point{0, 3}, Point{8, 3})
	stub := mustLine(t, d, Point{8, 3}, Point{8, 6})
	marked := func(s Shape, p Point) Tag {
		r := NewRaster(d.Bounds())
		r.Draw(d.Shapes(), func(x Shape) Tag {
			if x == s {
				return 1
			}
			return 0
		})
		return r.At(p).Tag
	}
	for _, tt := range []struct {
		name string
		s    Shape
		p    Point
		want Tag
	}{
		{"the line across, at the crossing", across, Point{4, 3}, 0},
		{"the line across, beside it", across, Point{5, 3}, 1},
		{"the line down, at the crossing", down, Point{4, 3}, 1},
		{"the line across, at a junction", across, Point{8, 3}, 1},
		{"the line that ends there, at the junction", stub, Point{8, 3}, 1},
	} {
		if got := marked(tt.s, tt.p); got != tt.want {
			t.Errorf("%s: tag %d, want %d", tt.name, got, tt.want)
		}
	}
}
