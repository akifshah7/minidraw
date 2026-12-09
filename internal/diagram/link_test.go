package diagram

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// connect joins two boxes with an arrow and checks the line that makes.
func connect(t *testing.T, d *Document, from, to *Box) *Line {
	t.Helper()
	before := len(d.Shapes())
	l, err := d.Connect(from, to, true)
	if err != nil {
		t.Fatalf("from %q to %q: %v", from.Label, to.Label, err)
	}
	if n := len(d.Shapes()); n != before+1 || d.Shapes()[n-1] != Shape(l) {
		t.Fatalf("from %q to %q: the line is not the last of %d shapes, after %d", from.Label, to.Label, n, before)
	}
	if l.Ends[0].Attach.Box != from.ID() || l.Ends[1].Attach.Box != to.ID() || l.Ends[0].Arrow || !l.Ends[1].Arrow {
		t.Fatalf("from %q to %q: the ends are %+v", from.Label, to.Label, l.Ends)
	}
	if l.Ends[0].Attach.Inside || l.Ends[1].Attach.Inside {
		t.Fatalf("from %q to %q: an end is attached from inside: %+v", from.Label, to.Label, l.Ends)
	}
	if err := checkAttached(d); err != nil {
		t.Fatal(err)
	}
	if err := checkSaved(d); err != nil {
		t.Fatal(err)
	}
	return l
}

// Two boxes that are level are joined straight across, a box up or down
// and to the side with one corner, and a box behind another by going out
// through another side and round.
func TestConnect(t *testing.T) {
	d := New(60, 20)
	a := mustBox(t, d, 2, 1, 9, 3, "a")
	b := mustBox(t, d, 15, 1, 9, 3, "b")
	c := mustBox(t, d, 28, 1, 9, 3, "c")
	e := mustBox(t, d, 28, 8, 9, 5, "e")
	if l := connect(t, d, a, b); !slices.Equal(l.Points, []Point{{10, 2}, {15, 2}}) {
		t.Errorf("a to b: %v, want it straight", l.Points)
	}
	if l := connect(t, d, c, e); !slices.Equal(l.Points, []Point{{32, 3}, {32, 8}}) {
		t.Errorf("c to e: %v, want it straight", l.Points)
	}
	connect(t, d, a, c) // round b
	connect(t, d, b, e) // one corner
	connect(t, d, e, a) // one corner, and not on the cell that b to e has
	wantDrawn(t, d, `

  ┌───────┐    ┌───────┐    ┌───────┐
  │   a   ├───►│   b   │    │   c   │
  └───┬───┘    └───┬───┘    └───┬───┘
     ▲│            │            │▲
     │└────────────│────────────│┘
     │             │            │
     │             │            ▼
     │             │        ┌───────┐
     │             │        │       │
     │             └───────►│   e   │
     └──────────────────────┤       │
                            └───────┘
`)
}

// ConnectStraight joins two boxes only where a straight line does it.
func TestConnectStraight(t *testing.T) {
	d := New(60, 20)
	a := mustBox(t, d, 2, 1, 9, 3, "a")
	b := mustBox(t, d, 15, 1, 9, 3, "b")
	c := mustBox(t, d, 28, 1, 9, 3, "c")
	e := mustBox(t, d, 26, 8, 9, 5, "e")
	f := mustBox(t, d, 2, 9, 9, 3, "f")
	for _, tt := range []struct {
		from, to *Box
		want     []Point
	}{
		{a, b, []Point{{10, 2}, {15, 2}}},
		{b, a, nil}, // the cells are taken
		{a, c, nil}, // b is in between
		{a, e, nil}, // up and to the side
		{a, a, nil},
		{e, c, []Point{{31, 8}, {31, 3}}}, // where the two have a column in common
		{c, e, []Point{{32, 3}, {32, 8}}}, // beside it
		{e, f, []Point{{26, 10}, {10, 10}}},
		{f, a, []Point{{6, 9}, {6, 3}}},
	} {
		before := len(d.Shapes())
		l, ok := d.ConnectStraight(tt.from, tt.to, true)
		switch {
		case tt.want == nil && (ok || l != nil || len(d.Shapes()) != before):
			t.Errorf("from %q to %q: a line %v, want none", tt.from.Label, tt.to.Label, l)
		case tt.want != nil && (!ok || !slices.Equal(l.Points, tt.want)):
			t.Errorf("from %q to %q: %v, %v; want the line %v", tt.from.Label, tt.to.Label, l, ok, tt.want)
		case tt.want != nil && (l.Ends[0].Attach.Box != tt.from.ID() || l.Ends[1].Attach.Box != tt.to.ID() || !l.Ends[1].Arrow || l.Ends[0].Arrow):
			t.Errorf("from %q to %q: the ends are %+v", tt.from.Label, tt.to.Label, l.Ends)
		}
	}
	if err := checkAttached(d); err != nil {
		t.Fatal(err)
	}
	if err := checkSaved(d); err != nil {
		t.Fatal(err)
	}
}

// Lines on one box have a cell of its border each where there is room
// for that, and an arrow back is a line of its own.
func TestConnectKeepsLinesApart(t *testing.T) {
	d := New(60, 24)
	hub := mustBox(t, d, 15, 8, 11, 3, "hub")
	var boxes []*Box
	for i, at := range []Point{{2, 1}, {16, 1}, {30, 1}, {2, 8}, {30, 8}, {2, 15}, {16, 15}, {30, 15}} {
		boxes = append(boxes, mustBox(t, d, at.X, at.Y, 9, 3, fmt.Sprint(i)))
	}
	var lines []*Line
	for _, box := range boxes {
		lines = append(lines, connect(t, d, hub, box))
	}
	lines = append(lines, connect(t, d, boxes[3], hub), connect(t, d, boxes[6], hub))
	on := map[Point]*Line{}
	for _, l := range lines {
		if n := d.behind(l, l.Points); n > 0 {
			t.Errorf("line %d %v passes behind a box", l.id, l.Points)
		}
		for e := range l.Ends {
			at, _ := l.end(e)
			if other := on[at]; other != nil {
				t.Errorf("lines %d and %d are both on %v", other.id, l.id, at)
			}
			on[at] = l
		}
	}
}

func TestConnectRefuses(t *testing.T) {
	d := New(40, 12)
	a := mustBox(t, d, 2, 1, 9, 5, "a")
	in := mustBox(t, d, 4, 2, 4, 3, "in")
	over := mustBox(t, d, 8, 4, 9, 5, "over")
	for _, tt := range []struct {
		from, to *Box
		want     error
	}{
		{a, a, ErrConnectSelf},
		{a, in, ErrConnectOverlap},
		{in, a, ErrConnectOverlap},
		{a, over, ErrConnectOverlap},
	} {
		if l, err := d.Connect(tt.from, tt.to, true); l != nil || !errors.Is(err, tt.want) {
			t.Errorf("from %q to %q: %v, %v; want %v", tt.from.Label, tt.to.Label, l, err, tt.want)
		}
	}
	if n := len(d.Shapes()); n != 3 {
		t.Errorf("%d shapes, want the three boxes and no line", n)
	}
}

// Boxes that touch are joined by a line between them, out of sight.
func TestConnectBoxesThatTouch(t *testing.T) {
	d := New(40, 12)
	a := mustBox(t, d, 2, 1, 9, 5, "a")
	b := mustBox(t, d, 11, 1, 9, 5, "b")
	if l := connect(t, d, a, b); !slices.Equal(l.Points, []Point{{10, 3}, {11, 3}}) {
		t.Errorf("the line is %v, want it from the one border to the other", l.Points)
	}
	wantDrawn(t, d, `

  ┌───────┐┌───────┐
  │       ││       │
  │   a   ├┤   b   │
  │       ││       │
  └───────┘└───────┘
`)
}

// A connector made by Connect is one like any other: it follows its boxes
// when they are moved, and is as it was when they are back.
func TestConnectedLineFollows(t *testing.T) {
	d := New(60, 20)
	a := mustBox(t, d, 2, 1, 9, 3, "a")
	b := mustBox(t, d, 15, 1, 9, 3, "b")
	l := connect(t, d, a, b)
	g := d.Drag([]Shape{b})
	g.Move(6, 8)
	if err := checkAttached(d); err != nil {
		t.Fatal(err)
	}
	wantDrawn(t, d, `

  ┌───────┐
  │   a   ├────┐
  └───────┘    │
               │
               │
               │
               │
               │
               │     ┌───────┐
               └────►│   b   │
                     └───────┘
`)
	g.Move(-6, -8)
	if !slices.Equal(l.Points, []Point{{10, 2}, {15, 2}}) {
		t.Errorf("back where it was, the line is %v", l.Points)
	}
}

// Random boxes joined at random: every line is a connector as it should
// be, no line that was there is changed, and a line passes behind a box
// only where it has no way round.
func TestRandomConnect(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	lines, straight, behind := 0, 0, 0
	for round := 0; round < 60; round++ {
		d := New(30+rng.Intn(90), 12+rng.Intn(40))
		var boxes []*Box
		for try := 0; try < 60 && len(boxes) < 14; try++ {
			r := Rect{X: rng.Intn(d.w), Y: rng.Intn(d.h), W: 2 + rng.Intn(12), H: 2 + rng.Intn(5)}
			if !d.Bounds().ContainsRect(r) || slices.ContainsFunc(boxes, func(b *Box) bool { return b.Rect.Overlaps(r) }) {
				continue
			}
			boxes = append(boxes, mustBox(t, d, r.X, r.Y, r.W, r.H, fmt.Sprint(len(boxes))))
		}
		if len(boxes) < 2 {
			continue
		}
		for i := 0; i < 2*len(boxes); i++ {
			from, to := boxes[rng.Intn(len(boxes))], boxes[rng.Intn(len(boxes))]
			if from == to {
				continue
			}
			was := d.Encode()
			l, err := d.Connect(from, to, rng.Intn(2) == 0)
			if err != nil {
				t.Fatalf("round %d: from %+v to %+v: %v\n%s", round, from.Rect, to.Rect, err, was)
			}
			lines++
			if len(l.Points) == 2 {
				straight++
			}
			if d.behind(l, l.Points) > 0 {
				behind++
			}
			if err := checkAttached(d); err != nil {
				t.Fatalf("round %d: %v\n%s", round, err, d.Encode())
			}
			if err := checkSaved(d); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
			d.shapes = d.shapes[:len(d.shapes)-1]
			if now := d.Encode(); string(now) != string(was) {
				t.Fatalf("round %d: the line from %+v to %+v changed the rest of the drawing:\n%s\nwas:\n%s", round, from.Rect, to.Rect, now, was)
			}
			d.shapes = append(d.shapes, l)
		}
	}
	if lines < 1000 || straight < 100 || behind*20 > lines {
		t.Errorf("%d lines, %d of them straight and %d behind a box", lines, straight, behind)
	}
}
