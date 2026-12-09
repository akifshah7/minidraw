package diagram

import (
	"math/rand"
	"testing"
)

// flock draws three boxes with two connectors between them, a text and a
// free line, and to the right of them a box that one more connector goes
// to. It returns the shapes on the left, which the tests scale as one:
//
//	┌─────────┐       ┌─────────┐
//	│         │       │         │                   ┌──────┐
//	│   api   ├──────►│   db    ├───────────────────┤ out  │
//	│         │       │         │                   └──────┘
//	└────┬────┘       └─────────┘
//	     │
//	     │
//	     │
//	     │            ┌─────────┐
//	     └───────────►│  cache  │
//	                  └─────────┘
//	 notes
//	───────────
func flock(t *testing.T, d *Document) []Shape {
	t.Helper()
	api, db, line := joined(t, d)
	cache := mustBox(t, d, 20, 9, 11, 3, "cache")
	down := mustLine(t, d, Point{7, 5}, Point{7, 10}, Point{20, 10})
	down.Ends[1].Arrow = true
	note := mustText(t, d, 3, 12, "notes")
	rule := mustLine(t, d, Point{2, 13}, Point{12, 13})
	mustBox(t, d, 50, 2, 8, 3, "out")
	mustLine(t, d, Point{30, 3}, Point{50, 3})
	if n := d.AttachLines(); n != 4 {
		t.Fatalf("AttachLines attached %d ends, want 4", n)
	}
	return []Shape{api, db, line, cache, down, note, rule}
}

// Several shapes are given another size as one: each keeps its place in
// the area they take up together, in proportion, the lines between them
// stay attached, and a line to a box outside follows.
func TestScale(t *testing.T) {
	d := New(64, 20)
	shapes := flock(t, d)
	before, picture := everything(d), draw(d)
	g := d.Drag(shapes)
	if got, want := g.Frame(), (Rect{2, 1, 29, 13}); got != want {
		t.Fatalf("the frame is %+v, want %+v", got, want)
	}

	if dx, dy := g.Scale(BottomRight, 10, 4); dx != 10 || dy != 4 {
		t.Fatalf("the corner went %d,%d, want 10,4", dx, dy)
	}
	if got, want := g.Frame(), (Rect{2, 1, 39, 17}); got != want {
		t.Errorf("the frame is %+v, want %+v", got, want)
	}
	wantDrawn(t, d, `

  ┌─────────────┐         ┌─────────────┐
  │             │         │             │         ┌──────┐
  │     api     │         │     db      │    ┌────┤ out  │
  │             ├────────►│             ├────┘    └──────┘
  │             │         │             │
  └──────┬──────┘         └─────────────┘
         │
         │
         │
         │
         │
         │                ┌─────────────┐
         └───────────────►│    cache    │
                          └─────────────┘

   notes
  ───────────────
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// Smaller than it was, by the same corner: rows and columns that the
	// shapes have no room for any more are shared.
	if dx, dy := g.Scale(BottomRight, -19, -7); dx != -19 || dy != -7 {
		t.Fatalf("the corner went %d,%d, want -19,-7", dx, dy)
	}
	wantDrawn(t, d, `

  ┌──────┐    ┌──────┐
  │ api  │    │  db  │                            ┌──────┐
  │      ├───►│      ├────────────────────────────┤ out  │
  └───┬──┘    └──────┘                            └──────┘
      │
      │
      │       ┌──────┐
      └──────►│cache │
   notes      └──────┘
  ────────
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// By the opposite corner, which leaves the bottom right one where it
	// is.
	if dx, dy := g.Scale(TopLeft, 9, 3); dx != 9 || dy != 3 {
		t.Fatalf("the corner went %d,%d, want 9,3", dx, dy)
	}
	if got, want := g.Frame(), (Rect{11, 4, 11, 7}); got != want {
		t.Errorf("the frame is %+v, want %+v", got, want)
	}
	wantDrawn(t, d, `


                                                  ┌──────┐
                                   ┌──────────────┤ out  │
           ┌───┐ ┌───┐             │              └──────┘
           │api├►│db ├─────────────┘
           └─┬─┘ └───┘
             │
             │   ┌───┐
             └──►└───┘
           notes
`)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// Back in the frame they began in, the shapes are exactly as they
	// began, whatever the rounding did on the way.
	if dx, dy := g.Scale(TopLeft, -9, -3); dx != -9 || dy != -3 {
		t.Fatalf("the corner went %d,%d, want -9,-3", dx, dy)
	}
	if dx, dy := g.Scale(BottomRight, 9, 3); dx != 9 || dy != 3 {
		t.Fatalf("the corner went %d,%d, want 9,3", dx, dy)
	}
	if got := everything(d); got != before {
		t.Errorf("back in the first frame:\n%s\nwant:\n%s\n%s", got, before, draw(d))
	}

	// And Cancel puts back whatever a drag has done.
	g.Scale(BottomLeft, -2, 5)
	g.Scale(TopRight, 20, 0)
	if everything(d) == before {
		t.Fatal("scaling changed nothing")
	}
	g.Cancel()
	if got := everything(d); got != before || draw(d) != picture {
		t.Errorf("after Cancel:\n%s\nwant:\n%s", got, before)
	}
}

// A step is cut down to what every shape can take: a box stays 2 by 2 at
// the least, a line keeps its length, and nothing leaves the canvas.
func TestScaleStopsWhereAShapeWould(t *testing.T) {
	d := New(64, 20)
	shapes := flock(t, d)
	g := d.Drag(shapes)

	// As small as it gets: the boxes are 2 rows high, and no step further
	// is taken.
	dx, dy := g.Scale(BottomRight, -100, -100)
	if dx >= 0 || dy >= 0 {
		t.Fatalf("the corner went %d,%d, want it to go some way up and left", dx, dy)
	}
	for _, s := range d.Shapes() {
		if err := d.check(s); err != nil {
			t.Errorf("as small as it gets, shape %+v: %v", s, err)
		}
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	small := everything(d)
	if dx, dy := g.Scale(BottomRight, -1, -1); dx != 0 || dy != 0 || everything(d) != small {
		t.Errorf("one more step went %d,%d", dx, dy)
	}
	// Across it can still grow while it cannot shrink, by either corner.
	if dx, dy := g.Scale(BottomRight, 3, -1); dx != 3 || dy != 0 {
		t.Errorf("a step across and up went %d,%d, want 3,0", dx, dy)
	}
	frame := g.Frame()
	if dx, dy := g.Scale(TopLeft, -2, 1); dx != -2 || dy != 0 {
		t.Errorf("a step of the other corner, left and down, went %d,%d, want -2,0", dx, dy)
	}
	if got, want := g.Frame(), (Rect{frame.X - 2, frame.Y, frame.W + 2, frame.H}); got != want {
		t.Errorf("the frame is %+v, want %+v", got, want)
	}
	// One that can be taken part of the way each way is.
	if dx, dy := g.Scale(TopLeft, -100, -100); dx != -frame.X+2 || dy != -frame.Y {
		t.Errorf("a step up and left past the corner of the canvas went %d,%d, want %d,%d", dx, dy, -frame.X+2, -frame.Y)
	}

	// The corner does not get stuck where rounding leaves a box without a
	// row in a frame one row higher, while two rows higher it has its
	// two: one step down goes there.
	if g.Frame().H != 4 {
		t.Fatalf("the frame is %+v, want it 4 rows high", g.Frame())
	}
	if dx, dy := g.Scale(BottomRight, 0, 1); dx != 0 || dy != 2 {
		t.Errorf("a step of one row down went %d,%d, want 0,2: no box has two rows in a frame of 5", dx, dy)
	}
	if dx, dy := g.Scale(BottomRight, 0, -1); dx != 0 || dy != -2 {
		t.Errorf("and one row up again went %d,%d, want 0,-2", dx, dy)
	}
	// So a step at a time takes the frame back to the size it had.
	for g.Frame().W < 29 {
		if dx, _ := g.Scale(BottomRight, 1, 0); dx < 1 {
			t.Fatalf("stuck at %+v on the way back across", g.Frame())
		}
	}
	for g.Frame().H < 13 {
		if _, dy := g.Scale(BottomRight, 0, 1); dy < 1 {
			t.Fatalf("stuck at %+v on the way back down", g.Frame())
		}
	}
	g.Cancel()

	// To the edges of the canvas and no further.
	g = d.Drag(shapes)
	g.Scale(BottomRight, 1000, 1000)
	squeezed := g.Squeezed
	g.Scale(TopLeft, -1000, -1000)
	// The last column is left free: the line from db to the box outside
	// leaves db by the cell to its right, which has to be on the canvas.
	if got, want := g.Frame(), (Rect{0, 0, 63, 20}); got != want || !squeezed {
		t.Errorf("as large as it gets the frame is %+v (squeezed: %v), want %+v, a column short of the canvas", got, squeezed, want)
	}
	for _, s := range d.Shapes() {
		if err := d.check(s); err != nil {
			t.Errorf("as large as it gets, shape %+v: %v", s, err)
		}
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// A frame of one row has nothing to scale down the rows: texts side by
	// side only get further apart.
	e := New(40, 10)
	a, b := mustText(t, e, 2, 3, "one"), mustText(t, e, 10, 3, "two")
	h := e.Drag([]Shape{a, b})
	if dx, dy := h.Scale(BottomRight, 6, 4); dx != 6 || dy != 0 {
		t.Errorf("two texts in a row: the corner went %d,%d, want 6,0", dx, dy)
	}
	if a.At != (Point{2, 3}) || b.At != (Point{15, 3}) {
		t.Errorf("the texts are at %v and %v, want 2,3 and 15,3", a.At, b.At)
	}
	// Narrower than the texts are long, each still ends inside the frame
	// if it can.
	h.Scale(BottomRight, -14, 0)
	if a.At != (Point{2, 3}) || b.At != (Point{2, 3}) || h.Frame().W != 3 {
		t.Errorf("in a frame of %d columns the texts are at %v and %v", h.Frame().W, a.At, b.At)
	}
}

// A line among the shapes that is in no group and on a box outside them
// comes off it, as it does when it is moved without its box, and a line
// from outside that is on one of the boxes stays on it. (For a line that
// is in a group, see TestScaleLeavesTheLinesOfAGroupOnTheBoxesOutsideIt.)
func TestScaleAndTheLinesToOtherBoxes(t *testing.T) {
	d := New(64, 20)
	shapes := flock(t, d)
	all := d.Shapes()
	out, toOut := all[7].(*Box), all[8].(*Line)

	// The line to out is not among the shapes: it stays attached at both
	// ends.
	g := d.Drag(shapes)
	g.Scale(BottomRight, 6, 3)
	if toOut.Ends[0].Attach.Box != 2 || toOut.Ends[1].Attach.Box != out.ID() {
		t.Errorf("the line to the box outside is attached to %d and %d", toOut.Ends[0].Attach.Box, toOut.Ends[1].Attach.Box)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Cancel()

	// A line among the shapes with one end on a box of theirs and the
	// other free: the free end goes where it belongs in the new frame,
	// and the line is still on its box.
	tail := mustLine(t, d, Point{25, 5}, Point{25, 7})
	tail.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 1 {
		t.Fatalf("AttachLines attached %d ends, want 1", n)
	}
	f := d.Drag(append(shapes[:len(shapes):len(shapes)], tail))
	f.Scale(BottomRight, 10, 4)
	if got := tail.Points; len(got) != 2 || got[0] != (Point{33, 6}) || got[1] != (Point{33, 9}) || tail.Ends[0].Attach.Box != 2 {
		t.Errorf("the line with a free end is %v, attached to %d; want it from 33,6 on box 2 to 33,9\n%s", got, tail.Ends[0].Attach.Box, draw(d))
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	f.Cancel()
	d.Remove(tail.ID())

	// A line among the shapes with both ends on boxes that are not: it is
	// scaled like a free line, and is one from then on.
	between := mustLine(t, d, Point{35, 8}, Point{54, 8}, Point{54, 4})
	lone := mustBox(t, d, 33, 7, 3, 3, "")
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	h := d.Drag(append(shapes, between))
	if dx, dy := h.Scale(TopLeft, 4, 2); dx != 4 || dy != 2 {
		t.Fatalf("the corner went %d,%d, want 4,2", dx, dy)
	}
	if between.Ends[0].Attach.Box != 0 || between.Ends[1].Attach.Box != 0 {
		t.Errorf("the line between two boxes outside is still attached: %+v", between.Ends)
	}
	if got := between.Points; len(got) != 3 || got[0] != (Point{36, 9}) || got[2] != (Point{54, 6}) {
		t.Errorf("the line is %v, want it from 36,9 to 54,6", got)
	}
	if lone.Rect != (Rect{33, 7, 3, 3}) || out.Rect != (Rect{50, 2, 8, 3}) {
		t.Error("a box that is not among the shapes was changed")
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// randomScene is a drawing made by chance: a few boxes, lines attached to
// them at one end or both, on the outside of a side or the inside, and a
// few texts and free lines.
func randomScene(t *testing.T, rng *rand.Rand, round int) *Document {
	t.Helper()
	sides := []Dir{North, East, South, West}
	d := New(30+rng.Intn(40), 14+rng.Intn(16))
	var boxes []*Box
	for i := 2 + rng.Intn(4); i > 0; i-- {
		w, h := 2+rng.Intn(10), 2+rng.Intn(6)
		if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
			boxes = append(boxes, b)
		}
	}
	for i := rng.Intn(6); i > 0; i-- {
		a := boxes[rng.Intn(len(boxes))]
		from := Attach{Box: a.id, Side: sides[rng.Intn(4)], Inside: rng.Intn(5) == 0}
		from.Offset = rng.Intn(from.length(a))
		at := from.Cell(a)
		l, err := d.AddLine(at, at.to(from.Out()))
		if err != nil {
			continue
		}
		l.Ends[0].Attach = from
		l.Ends[rng.Intn(2)].Arrow = true
		if rng.Intn(4) > 0 {
			b := boxes[rng.Intn(len(boxes))]
			to := Attach{Box: b.id, Side: sides[rng.Intn(4)], Inside: rng.Intn(5) == 0}
			to.Offset = rng.Intn(to.length(b))
			l.Ends[1].Attach = to
		}
		pts, ok := d.reroute(l, l.Points)
		if !ok {
			d.Remove(l.ID())
			continue
		}
		l.Points = pts
	}
	for i := rng.Intn(3); i > 0; i-- {
		d.AddText(Point{rng.Intn(d.w - 4), rng.Intn(d.h)}, "text")
		from := Point{rng.Intn(d.w), rng.Intn(d.h)}
		d.AddLine(from, Point{rng.Intn(d.w), from.Y})
	}
	if err := checkAttached(d); err != nil {
		t.Fatalf("round %d, at the start: %v", round, err)
	}
	return d
}

// Whatever is scaled and however, every shape stays a shape on the canvas
// and attached lines stay on their boxes. Only the frame matters: back in
// a frame they were in before, the shapes are as they were in it then.
func TestRandomScaling(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	steps, back := 0, 0
	for round := 0; round < 150; round++ {
		d := randomScene(t, rng, round)
		var shapes []Shape
		for _, s := range d.Shapes() {
			if rng.Intn(3) > 0 {
				shapes = append(shapes, s)
			}
		}
		if len(shapes) == 0 {
			continue
		}
		before := everything(d)
		g := d.Drag(shapes)
		var frame Rect
		was := ""
		for i := 0; i < 8; i++ {
			c := Corner(rng.Intn(4))
			dx, dy := g.Scale(c, rng.Intn(21)-10, rng.Intn(13)-6)
			if dx != 0 || dy != 0 {
				steps++
				if was == "" {
					frame, was = g.Frame(), everything(d)
				}
			}
			for _, s := range d.Shapes() {
				if err := d.check(s); err != nil {
					t.Fatalf("round %d: shape %+v: %v\n%s", round, s, err, draw(d))
				}
			}
			if err := checkAttached(d); err != nil {
				t.Fatalf("round %d: %v\n%s", round, err, draw(d))
			}
			if err := checkSaved(d); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
			if got := g.Frame(); !d.Bounds().ContainsRect(got) {
				t.Fatalf("round %d: the frame %+v is not on the canvas", round, got)
			}
		}
		// Back in the frame that the first step left, a corner at a
		// time, everything is as that step left it.
		now := g.Frame()
		g.Scale(TopLeft, frame.X-now.X, frame.Y-now.Y)
		now = g.Frame()
		g.Scale(BottomRight, frame.Right()-now.Right(), frame.Bottom()-now.Bottom())
		if was != "" && g.Frame() == frame {
			back++
			if got := everything(d); got != was {
				t.Fatalf("round %d: back in the frame %+v:\n%s\nwant:\n%s\n%s", round, frame, got, was, draw(d))
			}
		}
		g.Cancel()
		if got := everything(d); got != before {
			t.Fatalf("round %d: after Cancel:\n%s\nwant:\n%s", round, got, before)
		}
	}
	if steps < 300 || back < 40 {
		t.Errorf("only %d steps were taken, and %d times the shapes were brought back to their first frame, so scaling was hardly tried", steps, back)
	}
}
