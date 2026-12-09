package diagram

import (
	"fmt"
	"math/rand"
	"testing"
)

// everything writes out all there is to a document: the canvas, the count
// of IDs, and every field of every shape, in order.
func everything(d *Document) string {
	out := fmt.Sprintf("canvas %dx%d, last ID %d\n", d.w, d.h, d.lastID)
	out += fmt.Sprintf("grid %+v, guides on columns %v and rows %v\n", d.grid, d.guides[Across], d.guides[Down])
	for _, s := range d.shapes {
		switch s := s.(type) {
		case *Box:
			out += fmt.Sprintf("box %+v\n", *s)
		case *Line:
			out += fmt.Sprintf("line %+v\n", *s)
		case *Text:
			out += fmt.Sprintf("text %+v\n", *s)
		}
	}
	return out
}

// A box that is deleted takes the attachments of its lines with it. A
// snapshot from before brings the box back with the lines on it as they
// were: the same box by ID, the same sides and places on them, the same
// routes, the same arrow heads.
func TestRestoreBringsABoxBackWithItsLines(t *testing.T) {
	d := New(60, 20)
	api, db, line := joined(t, d)
	cache := mustBox(t, d, 20, 10, 11, 4, "cache")
	bent := mustLine(t, d, Point{7, 5}, Point{7, 12}, Point{20, 12})
	bent.Ends[0].Arrow = true
	divider := mustLine(t, d, Point{20, 3}, Point{30, 3})
	if n := d.AttachLines(); n != 4 {
		t.Fatalf("AttachLines attached %d ends, want 4", n)
	}
	mustText(t, d, 2, 16, "notes")
	before, picture := everything(d), draw(d)
	snap := d.Snapshot(nil)

	if !d.Remove(db.ID()) {
		t.Fatal("the box was not there to remove")
	}
	if line.Ends[1].Attach.Box != 0 || divider.Ends[0].Attach.Box != 0 || divider.Ends[1].Attach.Box != 0 {
		t.Fatalf("removing the box left lines attached to it: %+v %+v", line.Ends, divider.Ends)
	}
	if snap.Shows(d) {
		t.Error("the snapshot says it shows the drawing without the box")
	}

	d.Restore(snap)
	if got := everything(d); got != before {
		t.Errorf("restored:\n%s\nwant:\n%s", got, before)
	}
	if got := draw(d); got != picture {
		t.Errorf("restored, drawn:\n%s\nwant:\n%s", got, picture)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	if !snap.Shows(d) {
		t.Error("the snapshot does not show the drawing it was restored to")
	}
	// The shapes that were still there are the same objects, and the box
	// that was gone is a box with the ID it had.
	if d.Box(api.ID()) != api || d.Box(cache.ID()) != cache || d.shapes[2] != Shape(line) || d.shapes[4] != Shape(bent) {
		t.Error("shapes that were in the document all along are other objects after Restore")
	}
	back := d.Box(db.ID())
	if back == nil || back.Label != "db" || back.Rect != db.Rect {
		t.Fatalf("box %d is back as %+v, want %+v", db.ID(), back, db)
	}

	// The lines follow the box that is back, as they followed the one
	// that went.
	if dx, dy := d.MoveShapes([]Shape{back}, 0, 2); dx != 0 || dy != 2 {
		t.Fatalf("the box moved by %d,%d, want 0,2", dx, dy)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	for _, l := range []*Line{line, divider} {
		for e, end := range l.Ends {
			if end.Attach.Box != 0 && d.Box(end.Attach.Box) == back {
				if at, _ := l.end(e); !back.OnEdge(at) {
					t.Errorf("line %v: end %d did not follow the box to %+v", l.Points, e, back.Rect)
				}
			}
		}
	}
}

// A snapshot is not changed by what is done to the document afterwards,
// and what is drawn after a Restore gets the IDs it would have got then.
func TestSnapshotStaysAsItWas(t *testing.T) {
	d := New(60, 20)
	api, _, line := joined(t, d)
	before := everything(d)
	snap := d.Snapshot(nil)

	// Changes of every kind, some of which write into what a shape holds.
	api.Label, api.Style = "gateway", Double
	d.MoveShapes([]Shape{api}, 0, 4)
	line.Ends[0].Arrow = true
	shift([]Shape{line}, 1, 0)
	added := mustText(t, d, 40, 10, "new")
	d.Remove(api.ID())
	if everything(d) == before {
		t.Fatal("nothing was changed")
	}

	d.Restore(snap)
	if got := everything(d); got != before {
		t.Errorf("restored:\n%s\nwant:\n%s", got, before)
	}
	if again := mustText(t, d, 40, 10, "new"); again.ID() != added.ID() {
		t.Errorf("drawn after Restore, the text has ID %d, want %d as the first time", again.ID(), added.ID())
	}

	// Changing what was restored does not reach the snapshot either.
	d.Box(api.ID()).Rect.X++
	shift(d.shapes, 0, 1)
	d.Restore(snap)
	if got := everything(d); got != before {
		t.Errorf("restored a second time:\n%s\nwant:\n%s", got, before)
	}
}

// A snapshot of a drawing that has not changed is the snapshot there was,
// and one of a drawing that has shares the shapes that have not.
func TestSnapshotsShareWhatIsUnchanged(t *testing.T) {
	d := New(60, 20)
	api, db, line := joined(t, d)
	first := d.Snapshot(nil)
	if again := d.Snapshot(first); again != first {
		t.Error("a second snapshot of the same drawing is another snapshot")
	}

	db.Label = "database"
	second := d.Snapshot(first)
	if second == first {
		t.Fatal("a changed label gave the same snapshot")
	}
	if second.shapes[0] != first.shapes[0] || second.shapes[2] != first.shapes[2] {
		t.Error("the shapes that did not change are not shared")
	}
	if second.shapes[1] == first.shapes[1] {
		t.Error("the box that changed is shared")
	}

	// Also when the order is another: the first shape gone, one added.
	d.Remove(api.ID())
	mustText(t, d, 2, 10, "x")
	third := d.Snapshot(second)
	if len(third.shapes) != 3 || third.shapes[0] != second.shapes[1] {
		t.Error("a shape that only moved up in the order is not shared")
	}
	if third.shapes[1] == second.shapes[2] {
		t.Error("the line that lost its box is shared with the snapshot where it had it")
	}
	for _, s := range []*Snapshot{first, second, third} {
		for _, sh := range s.shapes {
			for _, live := range []Shape{api, db, line} {
				if sh == live {
					t.Fatal("a snapshot holds a shape of the document itself")
				}
			}
		}
	}

	// A drawing of another canvas is another drawing.
	other := New(61, 20)
	if d.Snapshot(nil).Shows(other) || New(60, 20).Snapshot(nil).Shows(other) {
		t.Error("a snapshot shows a drawing with another canvas")
	}
}

// Restore can turn one drawing into quite another, with other shapes under
// the same IDs and a canvas of another size, as going back from a drawing
// that was opened to the one before it does.
func TestRestoreAnotherDrawing(t *testing.T) {
	a := New(60, 20)
	joined(t, a)
	want := everything(a)
	snap := a.Snapshot(nil)

	b := New(30, 10)
	mustText(t, b, 1, 1, "one")
	mustLine(t, b, Point{1, 3}, Point{9, 3})
	mustBox(t, b, 12, 2, 6, 4, "three")
	mustBox(t, b, 20, 2, 6, 4, "four")
	b.Restore(snap)
	if got := everything(b); got != want {
		t.Errorf("restored:\n%s\nwant:\n%s", got, want)
	}
	if err := checkAttached(b); err != nil {
		t.Error(err)
	}
	if err := checkSaved(b); err != nil {
		t.Error(err)
	}
}

// Whatever is done to a drawing, every snapshot taken on the way gives
// back the drawing as it was then, in any order, and the drawing can be
// worked on from there.
func TestRandomSnapshots(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	// The grid and the guides change by numbers of their own, so that the
	// shapes are changed the same way with them as without.
	aside := rand.New(rand.NewSource(8))
	for round := 0; round < 60; round++ {
		d := New(30+rng.Intn(30), 12+rng.Intn(12))
		type moment struct {
			snap *Snapshot
			was  string
		}
		var moments []moment
		var last *Snapshot
		keep := func() {
			last = d.Snapshot(last)
			moments = append(moments, moment{last, everything(d)})
		}
		change := func() {
			shapes := d.Shapes()
			var any Shape
			if len(shapes) > 0 {
				any = shapes[rng.Intn(len(shapes))]
			}
			switch n := rng.Intn(10); {
			case n < 2 || any == nil:
				w, h := 2+rng.Intn(8), 2+rng.Intn(5)
				if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
					b.Label, b.Style = fmt.Sprint("box ", round), Style(rng.Intn(5))
				}
			case n < 4:
				from := Point{rng.Intn(d.w), rng.Intn(d.h)}
				to := Point{rng.Intn(d.w), from.Y}
				if rng.Intn(2) == 0 {
					to = Point{from.X, rng.Intn(d.h)}
				}
				if l, err := d.AddLine(JoinEnds([]Point{from, to}, d.Boxes())...); err == nil {
					l.Ends[rng.Intn(2)].Arrow = true
				}
			case n < 5:
				d.AddText(Point{rng.Intn(d.w - 3), rng.Intn(d.h)}, "abc")
			case n < 7:
				d.MoveShapes([]Shape{any}, rng.Intn(9)-4, rng.Intn(5)-2)
			case n < 8:
				if b, ok := any.(*Box); ok {
					d.ResizeBoxes([]*Box{b}, Corner(rng.Intn(4)), rng.Intn(7)-3, rng.Intn(5)-2)
				}
			case n < 9:
				d.Remove(any.ID())
			default:
				d.Paste([]Shape{any}, Point{rng.Intn(d.w), rng.Intn(d.h)})
			}
			// Groups and locks come and go as well.
			other := d.Shapes()
			switch n := rng.Intn(12); {
			case len(other) < 2:
			case n < 3:
				d.Group([]Shape{other[rng.Intn(len(other))], other[rng.Intn(len(other))]})
			case n < 5:
				d.Ungroup([]Shape{other[rng.Intn(len(other))]})
			case n < 7:
				d.Lock([]Shape{other[rng.Intn(len(other))]}, n == 5)
			}
			switch n := aside.Intn(12); {
			case n < 2:
				d.SetGrid(Grid{On: n == 0, X: 1 + aside.Intn(9), Y: 1 + aside.Intn(5), Ruler: aside.Intn(2) == 0})
			case n < 4:
				d.AddGuide(Axis(n-2), aside.Intn(40))
			case n < 6:
				if at := d.Guides(Axis(n - 4)); len(at) > 0 {
					d.RemoveGuide(Axis(n-4), at[aside.Intn(len(at))])
				}
			}
			d.SnapLines()
			d.AttachLines()
			if err := checkGroups(d); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
		keep()
		for i := 0; i < 30; i++ {
			change()
			keep()
		}
		for i := 0; i < 40; i++ {
			m := moments[rng.Intn(len(moments))]
			d.Restore(m.snap)
			if got := everything(d); got != m.was {
				t.Fatalf("round %d: restored:\n%s\nwant:\n%s", round, got, m.was)
			}
			if !m.snap.Shows(d) {
				t.Fatalf("round %d: the snapshot does not show what it was restored to", round)
			}
			if err := checkAttached(d); err != nil {
				t.Fatalf("round %d: restored: %v", round, err)
			}
			if err := checkSaved(d); err != nil {
				t.Fatalf("round %d: restored: %v", round, err)
			}
			// Working on from there leaves the snapshots as they are.
			change()
			if err := checkAttached(d); err != nil {
				t.Fatalf("round %d: changed after Restore: %v", round, err)
			}
		}
		for i, m := range moments {
			d.Restore(m.snap)
			if got := everything(d); got != m.was {
				t.Fatalf("round %d: moment %d restored at the end:\n%s\nwant:\n%s", round, i, got, m.was)
			}
		}
	}
}
