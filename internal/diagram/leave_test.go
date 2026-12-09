package diagram

import (
	"math/rand"
	"testing"
)

// stacked puts box gw above box users with a line down from the one to the
// other, and box cache to the right, its top in the row right under gw:
//
//	┌─────────┐
//	│   gw    │
//	└────┬────┘
//	     │              ┌───────┐
//	     │              │ cache │
//	     │              └───────┘
//	     │
//	     ▼
//	┌─────────┐
//	│  users  │
//	└─────────┘
//
// So gw moved to the right is put right against cache, with no row
// between them for a line to run along.
func stacked(t *testing.T, cacheWidth int) (d *Document, gw, cache *Box, line *Line) {
	t.Helper()
	d = New(60, 14)
	gw = mustBox(t, d, 2, 1, 11, 3, "gw")
	mustBox(t, d, 2, 9, 11, 3, "users")
	cache = mustBox(t, d, 22, 4, cacheWidth, 3, "cache")
	line = mustLine(t, d, Point{7, 3}, Point{7, 9})
	line.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	return d, gw, cache, line
}

// A box put right against another, over the cell where a line leaves it:
// the line does not go through the other box. Its end goes along the side
// to the nearest cell that the line can leave through, and the line goes
// round. With the boxes apart again the line is as it was.
func TestLineLeavesABoxPutAgainstAnother(t *testing.T) {
	d, gw, _, line := stacked(t, 9)
	before := state(d)
	g := d.Drag([]Shape{gw})
	g.Move(16, 0)
	wantDrawn(t, d, `

                  ┌─────────┐
                  │   gw    │
                  └──┬──────┘
                     │┌───────┐
       ┌─────────────┘│ cache │
       │              └───────┘
       │
       ▼
  ┌─────────┐
  │  users  │
  └─────────┘
`)
	if n := d.behind(line, line.Points); n != 0 || g.Behind != 0 {
		t.Errorf("%d cells of the line are behind a box, Behind = %d", n, g.Behind)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	// Further on it is the other end of the side that sticks out.
	g.Move(6, 0)
	wantDrawn(t, d, `

                        ┌─────────┐
                        │   gw    │
                        └──────┬──┘
                      ┌───────┐│
                      │ cache ││
                      └───────┘│
       ┌───────────────────────┘
       ▼
  ┌─────────┐
  │  users  │
  └─────────┘
`)
	if n := d.behind(line, line.Points); n != 0 || g.Behind != 0 {
		t.Errorf("%d cells of the line are behind a box, Behind = %d", n, g.Behind)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(-22, 0)
	if got := state(d); got != before {
		t.Errorf("moved back:\n%s\nwant\n%s", got, before)
	}
}

// With the whole side against the other box, the line leaves through
// another side.
func TestLineLeavesThroughAnotherSide(t *testing.T) {
	d, gw, _, line := stacked(t, 19)
	before := state(d)
	g := d.Drag([]Shape{gw})
	g.Move(24, 0)
	wantDrawn(t, d, `

                          ┌─────────┐
       ┌──────────────────┤   gw    │
       │                  └─────────┘
       │              ┌─────────────────┐
       │              │      cache      │
       │              └─────────────────┘
       │
       ▼
  ┌─────────┐
  │  users  │
  └─────────┘
`)
	if n := d.behind(line, line.Points); n != 0 || g.Behind != 0 {
		t.Errorf("%d cells of the line are behind a box, Behind = %d", n, g.Behind)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(-24, 0)
	if got := state(d); got != before {
		t.Errorf("moved back:\n%s\nwant\n%s", got, before)
	}
}

// The same when it is the other box that is moved, against the box that
// the line leaves.
func TestLineLeavesABoxThatAnotherIsPutAgainst(t *testing.T) {
	d, _, cache, line := stacked(t, 9)
	before := state(d)
	g := d.Drag([]Shape{cache})
	g.Move(-16, 0)
	wantDrawn(t, d, `

  ┌─────────┐
  │   gw    │
  └──┬──────┘
     │┌───────┐
     ││ cache │
     │└───────┘
     └─┐
       ▼
  ┌─────────┐
  │  users  │
  └─────────┘
`)
	if n := d.behind(line, line.Points); n != 0 || g.Behind != 0 {
		t.Errorf("%d cells of the line are behind a box, Behind = %d", n, g.Behind)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Move(16, 0)
	if got := state(d); got != before {
		t.Errorf("moved back:\n%s\nwant\n%s", got, before)
	}
}

// wayOut reports whether the line of end e of l, which is attached to b
// from outside, could leave b through the cell beside the border cell at
// the given offset of the given side: one between the corners that no
// other line is attached to, with the cell beside it on the canvas and in
// no box that hides the line.
func wayOut(d *Document, l *Line, e int, b *Box, side Dir, offset int) bool {
	a := Attach{Box: b.id, Side: side, Offset: offset}
	if offset < 1 || offset > a.length(b)-2 {
		return false
	}
	at := a.Cell(b)
	out := at.to(side)
	if !d.Bounds().Contains(out) {
		return false
	}
	for _, s := range d.Shapes() {
		if m, ok := s.(*Line); ok {
			for f, end := range m.Ends {
				if end.Attach.Box == b.id && (m != l || f != e) && end.Attach.Cell(b) == at {
					return false
				}
			}
		}
	}
	if far := d.Box(l.Ends[1-e].Attach.Box); far != nil && far.Rect.Contains(out) {
		return false
	}
	for _, x := range d.course(l, l.Points).walls {
		if x.Rect.Contains(out) {
			return false
		}
	}
	return true
}

// Random boxes with lines between them, none behind a box, and one of the
// boxes moved right above, below or beside another, somewhere along it:
// no line is left with its way out of a box shut by another box while the
// box has a cell that it could leave through. A step on from there and
// back changes nothing, and Cancel puts everything back.
func TestRandomBoxesPutAgainstEachOther(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	sides := []Dir{North, East, South, West}
	moved, gaveWay := 0, 0
	for round := 0; round < 400; round++ {
		d := New(60, 30)
		var boxes []*Box
	place:
		for tries := 0; len(boxes) < 4 && tries < 100; tries++ {
			r := Rect{2 + rng.Intn(40), 2 + rng.Intn(18), 5 + rng.Intn(9), 3 + rng.Intn(3)}
			for _, b := range boxes {
				if b.Rect.Overlaps(grown(r)) {
					continue place
				}
			}
			boxes = append(boxes, mustBox(t, d, r.X, r.Y, r.W, r.H, ""))
		}
		var lines []*Line
		for i := 1 + rng.Intn(4); i > 0; i-- {
			a, b := boxes[rng.Intn(len(boxes))], boxes[rng.Intn(len(boxes))]
			if a == b {
				continue
			}
			from := Attach{Box: a.id, Side: sides[rng.Intn(4)]}
			from.Offset = 1 + rng.Intn(from.length(a)-2)
			to := Attach{Box: b.id, Side: sides[rng.Intn(4)]}
			to.Offset = 1 + rng.Intn(to.length(b)-2)
			at := from.Cell(a)
			l, err := d.AddLine(at, at.to(from.Out()))
			if err != nil {
				continue
			}
			l.Ends[0].Attach, l.Ends[1].Attach, l.Ends[1].Arrow = from, to, true
			pts, ok := d.reroute(l, l.Points)
			if !ok || d.behind(l, pts) > 0 {
				d.Remove(l.ID())
				continue
			}
			l.Points = pts
			lines = append(lines, l)
		}
		before := state(d)
		mover := boxes[rng.Intn(len(boxes))]
		// Right above, below or beside another box, and along it.
		other := boxes[rng.Intn(len(boxes))]
		to := Point{other.Rect.X + rng.Intn(9) - 4, other.Rect.Y - mover.Rect.H}
		switch rng.Intn(4) {
		case 0:
			to.Y = other.Rect.Bottom() + 1
		case 1:
			to = Point{other.Rect.X - mover.Rect.W, other.Rect.Y + rng.Intn(5) - 2}
		case 2:
			to = Point{other.Rect.Right() + 1, other.Rect.Y + rng.Intn(5) - 2}
		}
		g := d.Drag([]Shape{mover})
		g.Move(to.X-mover.Rect.X, to.Y-mover.Rect.Y)
		moved++
		if err := checkAttached(d); err != nil {
			t.Fatalf("round %d: %v\nbefore the drag:\n%s", round, err, before)
		}
		for _, l := range lines {
			for e := range l.Ends {
				a := l.Ends[e].Attach
				b := d.Box(a.Box)
				was, shut := g.held[l][e].attach, false
				for _, x := range d.course(l, l.Points).walls {
					shut = shut || x.Rect.Contains(a.Cell(b).to(a.Side))
					if a != was && x.Rect.Contains(was.Cell(b).to(was.Side)) {
						gaveWay++
					}
				}
				if !shut {
					continue
				}
				for _, side := range sides {
					for at := 0; at < (Attach{Side: side}).length(b); at++ {
						if wayOut(d, l, e, b, side, at) {
							t.Fatalf("round %d: end %d of line %d has a box on its way out of box %d, which it could leave through cell %d of side %d\n%s", round, e, l.id, b.id, at, side, draw(d))
						}
					}
				}
			}
		}
		// Where the box is is all that matters, not how it got there.
		here := state(d)
		sx, sy := g.Move(rng.Intn(13)-6, rng.Intn(7)-3)
		if bx, by := g.Move(-sx, -sy); bx != -sx || by != -sy {
			t.Fatalf("round %d: went %d,%d but came back %d,%d\nbefore the drag:\n%s", round, sx, sy, bx, by, before)
		}
		if got := state(d); got != here {
			t.Fatalf("round %d: there and back by %d,%d changed things:\n%s\nwas:\n%s\nbefore the drag:\n%s", round, sx, sy, got, here, before)
		}
		g.Cancel()
		if got := state(d); got != before {
			t.Fatalf("round %d: Cancel left\n%s\nwant\n%s", round, got, before)
		}
	}
	if moved < 300 || gaveWay < 20 {
		t.Errorf("%d boxes were moved and %d line ends gave way: the test is not trying much", moved, gaveWay)
	}
}
