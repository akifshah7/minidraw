package diagram

import "testing"

// moored draws a box and a text, and to the right of them two boxes that
// are not in their group with two lines that are: one with an end on the
// out box and the other end free, and one from the out box to the hub box.
// It returns the group's shapes: the api box, the text and the two lines.
//
//	┌─────────┐
//	│         │                           ┌──────┐
//	│   api   │                 ──────────┤ out  │
//	│         │                           └───┬──┘
//	└─────────┘                               │
//	                                          │
//	                                          │
//	 notes                                    │
//	                                      ┌───┴──┐
//	                                      │ hub  │
//	                                      └──────┘
func moored(t *testing.T, d *Document, group bool) (api *Box, note *Text, tail, tie *Line, out *Box) {
	t.Helper()
	api = mustBox(t, d, 2, 1, 11, 5, "api")
	note = mustText(t, d, 3, 8, "notes")
	out = mustBox(t, d, 40, 2, 8, 3, "out")
	mustBox(t, d, 40, 9, 8, 3, "hub")
	tail = mustLine(t, d, Point{30, 3}, Point{40, 3})
	tie = mustLine(t, d, Point{44, 4}, Point{44, 9})
	if n := d.AttachLines(); n != 3 {
		t.Fatalf("AttachLines attached %d ends, want 3", n)
	}
	if group {
		if _, err := d.Group([]Shape{api, note, tail, tie}); err != nil {
			t.Fatal(err)
		}
	}
	return api, note, tail, tie, out
}

// A line that is in a group stays on the boxes outside the group when the
// group is moved: its free end goes along, and a line held at both ends
// stays as it is.
func TestMoveLeavesTheLinesOfAGroupOnTheBoxesOutsideIt(t *testing.T) {
	d := New(64, 20)
	api, note, tail, tie, out := moored(t, d, true)
	before := everything(d)
	shapes := []Shape{api, note, tail, tie}

	g := d.Drag(shapes)
	if dx, dy := g.Move(3, 4); dx != 3 || dy != 4 {
		t.Fatalf("the group went %d,%d, want 3,4", dx, dy)
	}
	wantDrawn(t, d, `


                                        ┌──────┐
                                    ┌───┤ out  │
                                    │   └───┬──┘
     ┌─────────┐                    │       │
     │         │                    │       │
     │   api   │                 ───┘       │
     │         │                            │
     └─────────┘                        ┌───┴──┐
                                        │ hub  │
                                        └──────┘
      notes
`)
	if tail.Ends[1].Attach.Box != out.ID() || tail.Ends[0].Attach.Box != 0 {
		t.Errorf("the line with a free end is attached to %d and %d, want it on out alone", tail.Ends[0].Attach.Box, tail.Ends[1].Attach.Box)
	}
	if tail.Points[0] != (Point{33, 7}) {
		t.Errorf("its free end is at %v, want it taken along to 33,7", tail.Points[0])
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// Where the shapes end up is all that counts: taken back, the lines
	// are as they were.
	if dx, dy := g.Move(-3, -4); dx != -3 || dy != -4 {
		t.Fatalf("the group went %d,%d, want -3,-4", dx, dy)
	}
	if got := everything(d); got != before {
		t.Errorf("moved and moved back, the drawing is:\n%s\nwant:\n%s", got, before)
	}
	g.Move(-2, 9)
	g.Cancel()
	if got := everything(d); got != before {
		t.Errorf("after Cancel the drawing is:\n%s\nwant:\n%s", got, before)
	}

	// Taken to the other side of the box it is on, the free end has the
	// line turn to the side that faces it now.
	g = d.Drag(shapes)
	g.Move(20, 6)
	if got := tail.Points[0]; got != (Point{50, 9}) {
		t.Errorf("the free end is at %v, want 50,9", got)
	}
	if side := tail.Ends[1].Attach.Side; side != South || tail.Ends[1].Attach.Box != out.ID() {
		t.Errorf("the line is on side %v of box %d, want the south side of out\n%s", side, tail.Ends[1].Attach.Box, draw(d))
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Cancel()
	if got := everything(d); got != before {
		t.Errorf("after Cancel the drawing is:\n%s\nwant:\n%s", got, before)
	}

	// The free end stays on the canvas, and that is as far as the group
	// goes.
	h := d.Drag(shapes)
	if dx, dy := h.Move(0, -9); dx != 0 || dy != -1 {
		t.Errorf("the group went %d,%d, want 0,-1: the box is a row from the top", dx, dy)
	}
	if dx, dy := h.Move(40, 0); dx != 33 || dy != 0 {
		t.Errorf("the group went %d,%d, want 33,0: the free end is at the edge then", dx, dy)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	h.Cancel()

	// Lines that boxes hold at both ends have nowhere to go.
	d.Ungroup([]Shape{api})
	if _, err := d.Group([]Shape{tie, mustLine(t, d, Point{47, 3}, Point{52, 3}, Point{52, 10}, Point{47, 10})}); err != nil {
		t.Fatal(err)
	}
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	held := d.Together(tie)
	if len(held) != 2 {
		t.Fatalf("the group of the two lines has %d shapes", len(held))
	}
	was := everything(d)
	k := d.Drag(held)
	if dx, dy := k.Move(2, 2); dx != 0 || dy != 0 || !k.Tied || k.Squeezed {
		t.Errorf("two lines held at both ends went %d,%d, Tied %v, Squeezed %v", dx, dy, k.Tied, k.Squeezed)
	}
	if dx, dy := k.Scale(BottomRight, 2, 2); dx != 0 || dy != 0 || !k.Tied {
		t.Errorf("two lines held at both ends were scaled by %d,%d, Tied %v", dx, dy, k.Tied)
	}
	if got := everything(d); got != was {
		t.Errorf("the drawing changed:\n%s\nwant:\n%s", got, was)
	}
}

// A line that is in no group and is moved without its box still comes off
// it: that is how a line is taken off a box.
func TestMoveTakesALineInNoGroupOffItsBoxes(t *testing.T) {
	d := New(64, 20)
	api, note, tail, tie, _ := moored(t, d, false)
	d.Drag([]Shape{api, note, tail, tie}).Move(3, 4)
	for _, l := range []*Line{tail, tie} {
		if l.Ends[0].Attach.Box != 0 || l.Ends[1].Attach.Box != 0 {
			t.Errorf("line %d is still attached: %+v", l.ID(), l.Ends)
		}
	}
	if tail.Points[0] != (Point{33, 7}) || tail.Points[1] != (Point{43, 7}) || tie.Points[0] != (Point{47, 8}) {
		t.Errorf("the lines are %v and %v, want them moved as they were", tail.Points, tie.Points)
	}
}

// The same holds when the group is given another size: the free end of
// its line is where it belongs in the new frame, and the line is still on
// the box outside.
func TestScaleLeavesTheLinesOfAGroupOnTheBoxesOutsideIt(t *testing.T) {
	d := New(64, 20)
	api, note, tail, tie, out := moored(t, d, true)
	before := everything(d)
	g := d.Drag([]Shape{api, note, tail, tie})
	if got, want := g.Frame(), (Rect{2, 1, 43, 9}); got != want {
		t.Fatalf("the frame is %+v, want %+v", got, want)
	}
	if dx, dy := g.Scale(TopLeft, 12, 0); dx != 12 || dy != 0 {
		t.Fatalf("the corner went %d,%d, want 12,0", dx, dy)
	}
	wantDrawn(t, d, `

              ┌──────┐
              │      │                  ┌──────┐
              │ api  │            ──────┤ out  │
              │      │                  └───┬──┘
              └──────┘                      │
                                            │
                                            │
               notes                        │
                                        ┌───┴──┐
                                        │ hub  │
                                        └──────┘
`)
	if tail.Ends[1].Attach.Box != out.ID() || tie.Ends[0].Attach.Box != out.ID() || tie.Ends[1].Attach.Box == 0 {
		t.Errorf("the lines came off: %+v and %+v", tail.Ends, tie.Ends)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	if dx, dy := g.Scale(TopLeft, -12, 0); dx != -12 || dy != 0 {
		t.Fatalf("the corner went back %d,%d, want -12,0", dx, dy)
	}
	if got := everything(d); got != before {
		t.Errorf("scaled and scaled back, the drawing is:\n%s\nwant:\n%s", got, before)
	}
}
