package diagram

import (
	"errors"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"minidraw/internal/seeds"
)

// lines lists the columns or rows of d that are on a grid line or have a
// guide, the slow and plain way.
func lines(d *Document, a Axis) []int {
	var out []int
	for v := 0; v < d.size(a); v++ {
		if v%d.spacing(a) == 0 || slices.Contains(d.guides[a], v) {
			out = append(out, v)
		}
	}
	return out
}

func TestGridOfANewDrawing(t *testing.T) {
	d := New(40, 20)
	if got, want := d.Grid(), (Grid{X: 4, Y: 2}); got != want {
		t.Errorf("the grid of a new drawing is %+v, want %+v", got, want)
	}
	if len(d.Guides(Across))+len(d.Guides(Down)) != 0 {
		t.Errorf("a new drawing has guides: %v", d.guides)
	}
	for _, g := range []Grid{{X: 0, Y: 2}, {X: 4, Y: 0}, {X: -1, Y: 2}, {X: 1001, Y: 2}, {X: 4, Y: 1001}} {
		if err := d.SetGrid(g); !errors.Is(err, ErrSpacing) {
			t.Errorf("SetGrid(%+v) gave %v, want ErrSpacing", g, err)
		}
	}
	if got, want := d.Grid(), (Grid{X: 4, Y: 2}); got != want {
		t.Errorf("after grids that cannot be the grid is %+v, want %+v", got, want)
	}
	want := Grid{On: true, X: 1000, Y: 1, Ruler: true}
	if err := d.SetGrid(want); err != nil || d.Grid() != want {
		t.Errorf("SetGrid(%+v) gave %v and the grid is %+v", want, err, d.Grid())
	}
}

func TestGuides(t *testing.T) {
	d := New(40, 20)
	for _, at := range []int{20, 3, 39, 0} {
		if added, err := d.AddGuide(Across, at); !added || err != nil {
			t.Fatalf("AddGuide(Across, %d) gave %v, %v", at, added, err)
		}
	}
	if added, err := d.AddGuide(Across, 20); added || err != nil {
		t.Errorf("a second guide on column 20 gave %v, %v, want false and no error", added, err)
	}
	for _, at := range []int{-1, 40} {
		if _, err := d.AddGuide(Across, at); !errors.Is(err, ErrOutside) {
			t.Errorf("AddGuide(Across, %d) gave %v, want ErrOutside", at, err)
		}
	}
	// Column 20 is no row: the rows have guides of their own.
	if _, err := d.AddGuide(Down, 20); !errors.Is(err, ErrOutside) {
		t.Errorf("AddGuide(Down, 20) on a canvas of 20 rows gave %v, want ErrOutside", err)
	}
	if added, err := d.AddGuide(Down, 19); !added || err != nil {
		t.Errorf("AddGuide(Down, 19) gave %v, %v", added, err)
	}
	if got, want := d.Guides(Across), []int{0, 3, 20, 39}; !slices.Equal(got, want) {
		t.Errorf("guides on columns %v, want %v", got, want)
	}
	if !d.HasGuide(Across, 3) || d.HasGuide(Across, 4) || d.HasGuide(Down, 3) || !d.HasGuide(Down, 19) {
		t.Errorf("HasGuide is wrong for guides %v", d.guides)
	}
	held := d.Guides(Across)
	if !d.RemoveGuide(Across, 3) || d.RemoveGuide(Across, 3) || d.RemoveGuide(Down, 20) {
		t.Errorf("RemoveGuide did not say what it removed")
	}
	if got, want := d.Guides(Across), []int{0, 20, 39}; !slices.Equal(got, want) {
		t.Errorf("guides on columns %v, want %v", got, want)
	}
	// A list that was handed out is what it was: snapshots hold on to it.
	if want := []int{0, 3, 20, 39}; !slices.Equal(held, want) {
		t.Errorf("the list from before is now %v, want %v", held, want)
	}
}

// Where points and edges land, with a guide between two lines of the grid
// and one on the last column, past the last line of the grid.
func TestLandingOnTheGrid(t *testing.T) {
	d := New(40, 20)
	d.SetGrid(Grid{On: true, X: 8, Y: 4})
	d.AddGuide(Across, 13)
	d.AddGuide(Across, 39)
	// The lines across are on columns 0 8 13 16 24 32 39, and down on rows
	// 0 4 8 12 16.
	for _, tt := range []struct {
		a      Axis
		v, by  int
		to     int
		ok     bool
		reason string
	}{
		{Across, 0, 1, 8, true, "the next line"},
		{Across, 8, 1, 13, true, "a guide is a line"},
		{Across, 13, 1, 16, true, "on from a guide"},
		{Across, 9, 1, 13, true, "from between lines"},
		{Across, 16, -1, 13, true, "back to the guide"},
		{Across, 13, -1, 8, true, "back from the guide"},
		{Across, 3, -1, 0, true, "back to the edge"},
		{Across, 0, -1, 0, false, "nothing before the first column"},
		{Across, 32, 1, 39, true, "a guide past the last line of the grid"},
		{Across, 39, 1, 0, false, "nothing after the last column"},
		{Across, 0, 8, 8, true, "a jump onto a line stops there"},
		{Across, 3, 8, 13, true, "a jump goes as far as it is long, then to a line"},
		{Across, 30, -8, 16, true, "a jump back"},
		{Across, 36, 8, 0, false, "a jump off the canvas"},
		{Across, 5, 0, 5, false, "no step at all"},
		{Down, 0, 1, 4, true, "rows have their own spacing"},
		{Down, 16, 1, 0, false, "no line after row 16 of 20"},
		{Down, 19, -1, 16, true, "back from the last row"},
		{Down, 5, 4, 12, true, "a jump down"},
	} {
		to, ok := d.Beyond(tt.a, tt.v, tt.by)
		if ok != tt.ok || (ok && to != tt.to) {
			t.Errorf("Beyond(%v, %d, %+d) = %d, %v, want %d, %v: %s", tt.a, tt.v, tt.by, to, ok, tt.to, tt.ok, tt.reason)
		}
	}
	for _, tt := range []struct{ a, v, want int }{
		{0, 0, 0}, {0, 3, 0}, {0, 4, 0}, {0, 5, 8}, {0, 10, 8}, {0, 11, 13}, {0, 14, 13}, {0, 15, 16}, {0, 35, 32}, {0, 36, 39}, {0, 39, 39}, {0, 99, 39}, {0, -5, 0},
		{1, 1, 0}, {1, 2, 0}, {1, 3, 4}, {1, 19, 16},
	} {
		if got := d.Nearest(Axis(tt.a), tt.v); got != tt.want {
			t.Errorf("Nearest(%d, %d) = %d, want %d", tt.a, tt.v, got, tt.want)
		}
	}
	for _, tt := range []struct {
		lo, hi, by int
		step       int
		ok         bool
		reason     string
	}{
		{8, 16, 1, 5, true, "the left edge reaches the guide"},
		{13, 21, 1, 3, true, "then the next line of the grid"},
		{16, 24, 1, 8, true, "and the one after"},
		{24, 32, 1, 7, true, "the right edge reaches the guide on the last column"},
		{31, 39, 1, 0, false, "no further"},
		{9, 14, 1, 4, true, "the grid is for the left edge only: the right one passes column 16"},
		{6, 11, 1, 2, true, "but the right edge stops at a guide"},
		{8, 13, 1, 5, true, "and then the left edge does"},
		{17, 21, -1, -1, true, "going back, the left edge onto a line"},
		{16, 20, -1, -3, true, "then onto the guide"},
		{13, 17, -1, -4, true, "then the right edge onto the guide"},
		{9, 13, -1, -1, true, "then the left edge onto the grid"},
		{3, 8, -1, -3, true, "the left edge onto the first column"},
		{0, 5, -1, 0, false, "which is as far as it goes"},
		{2, 6, 8, 11, true, "a jump: at least as far, then to a line"},
		{2, 5, 8, 8, true, "a jump that takes the right edge to a guide"},
		{20, 37, 8, 0, false, "a jump the canvas has no room for"},
		{33, 38, 1, 1, true, "with no line of the grid left, the guide"},
	} {
		step, ok := d.BeyondSpan(Across, tt.lo, tt.hi, tt.by)
		if ok != tt.ok || (ok && step != tt.step) {
			t.Errorf("BeyondSpan(Across, %d, %d, %+d) = %+d, %v, want %+d, %v: %s", tt.lo, tt.hi, tt.by, step, ok, tt.step, tt.ok, tt.reason)
		}
	}
	for v, want := range map[int]bool{-8: false, 0: true, 7: false, 8: true, 13: true, 14: false, 39: true, 40: false} {
		if got := d.OnLine(Across, v); got != want {
			t.Errorf("OnLine(Across, %d) = %v, want %v", v, got, want)
		}
	}
}

// Beyond, BeyondSpan and Nearest against the slow and plain way of finding
// the same, for grids and guides of every sort.
func TestRandomLanding(t *testing.T) { seeds.Each(t, 6, randomLanding) }

func randomLanding(t *testing.T, rng *rand.Rand) {
	stepped, stuck := 0, 0
	for round := 0; round < 3000; round++ {
		d := New(1+rng.Intn(60), 1+rng.Intn(30))
		d.SetGrid(Grid{X: 1 + rng.Intn(12), Y: 1 + rng.Intn(12)})
		for n := rng.Intn(4); n > 0; n-- {
			d.AddGuide(Across, rng.Intn(d.w))
			d.AddGuide(Down, rng.Intn(d.h))
		}
		a := Axis(rng.Intn(2))
		size, on := d.size(a), lines(d, a)
		v, by := rng.Intn(size), rng.Intn(21)-10
		if by == 0 {
			by = 1
		}

		// The first line at v+by or past it.
		want, found := 0, false
		for _, at := range on {
			if (by > 0 && at >= v+by) || (by < 0 && at <= v+by) {
				want, found = at, true
				if by > 0 {
					break
				}
			}
		}
		if to, ok := d.Beyond(a, v, by); ok != found || (ok && to != want) {
			t.Fatalf("round %d: Beyond(%v, %d, %+d) = %d, %v, want %d, %v; lines on %v of %d", round, a, v, by, to, ok, want, found, on, size)
		}

		// The line nearest to v.
		near := on[0]
		for _, at := range on {
			if abs(at-v) < abs(near-v) {
				near = at
			}
		}
		if got := d.Nearest(a, v); got != near {
			t.Fatalf("round %d: Nearest(%v, %d) = %d, want %d; lines on %v", round, a, v, got, near, on)
		}

		// The shortest step of by or more that puts the first edge on a
		// line or the second on a guide.
		lo := rng.Intn(size)
		hi := lo + rng.Intn(size-lo)
		dir := 1
		if by < 0 {
			dir = -1
		}
		wantStep, foundStep := 0, false
		for s := by; lo+s >= 0 && hi+s < size; s += dir {
			if slices.Contains(on, lo+s) || d.HasGuide(a, hi+s) {
				wantStep, foundStep = s, true
				break
			}
		}
		step, ok := d.BeyondSpan(a, lo, hi, by)
		if ok != foundStep || (ok && step != wantStep) {
			t.Fatalf("round %d: BeyondSpan(%v, %d, %d, %+d) = %+d, %v, want %+d, %v; lines on %v of %d", round, a, lo, hi, by, step, ok, wantStep, foundStep, on, size)
		}
		if ok {
			stepped++
		} else {
			stuck++
		}
	}
	if stepped < 500 || stuck < 200 {
		t.Errorf("a step was found %d times and not found %d times, so one of the two was hardly tried", stepped, stuck)
	}
}

// What counts for where shapes are when they are moved: the boxes, the
// texts and the lines that are moved for their own sake, not the lines
// that follow a box.
func TestBody(t *testing.T) {
	d := New(60, 20)
	a := mustBox(t, d, 4, 2, 9, 5, "a")
	b := mustBox(t, d, 30, 2, 9, 5, "b")
	link := mustLine(t, d, Point{12, 4}, Point{30, 4})
	note := mustText(t, d, 5, 9, "note")
	free := mustLine(t, d, Point{2, 12}, Point{20, 12})
	// A line from the a box that reaches further left than the box, and
	// one from box to box that goes round below both.
	stub := mustLine(t, d, Point{4, 5}, Point{1, 5})
	round := mustLine(t, d, Point{8, 6}, Point{8, 15}, Point{45, 15}, Point{45, 4}, Point{38, 4})
	d.AttachLines()
	for _, tt := range []struct {
		name   string
		shapes []Shape
		want   Rect
	}{
		{"a box", []Shape{a}, Rect{4, 2, 9, 5}},
		{"a box and the line to a box that stays", []Shape{a, link}, Rect{4, 2, 9, 5}},
		{"both boxes and the line between them", []Shape{a, b, link}, Rect{4, 2, 35, 5}},
		{"a box, a text and a free line", []Shape{a, note, free}, Rect{2, 2, 19, 11}},
		{"the line by itself", []Shape{link}, Rect{12, 4, 19, 1}},
		{"a box and a line on it that reaches further out", []Shape{a, stub}, Rect{4, 2, 9, 5}},
		{"both boxes and a line between them that goes round", []Shape{a, b, link, round}, Rect{4, 2, 35, 5}},
		{"a text and a line that comes off the boxes that stay", []Shape{note, link}, Rect{5, 4, 26, 6}},
	} {
		if got := d.Body(tt.shapes); got != tt.want {
			t.Errorf("%s: Body is %+v, want %+v", tt.name, got, tt.want)
		}
	}
	// In a group, the line stays on its boxes, and does not count.
	if _, err := d.Group([]Shape{note, link}); err != nil {
		t.Fatal(err)
	}
	if got, want := d.Body([]Shape{note, link}), (Rect{5, 9, 4, 1}); got != want {
		t.Errorf("a text and a line of its group that stays on its boxes: Body is %+v, want %+v", got, want)
	}

	// A group of nothing but lines that a box outside it holds: what moves
	// is their free ends, here at 6,10 and 12,14, and not the ends on the
	// box. With a line held at both ends as well, it is still those two.
	drop := mustLine(t, d, Point{6, 6}, Point{6, 10})
	tail := mustLine(t, d, Point{12, 6}, Point{12, 14})
	d.AttachLines()
	d.Ungroup([]Shape{note})
	if _, err := d.Group([]Shape{drop, tail}); err != nil {
		t.Fatal(err)
	}
	if got, want := d.Body([]Shape{drop, tail}), (Rect{6, 10, 7, 5}); got != want {
		t.Errorf("two lines of a group with a free end each: Body is %+v, want %+v", got, want)
	}
	if _, err := d.Group([]Shape{drop, tail, link}); err != nil {
		t.Fatal(err)
	}
	if got, want := d.Body([]Shape{drop, tail, link}), (Rect{6, 10, 7, 5}); got != want {
		t.Errorf("with a line held at both ends in the group: Body is %+v, want %+v", got, want)
	}
	// Held at both ends and nothing else: nothing moves, and it is where
	// the lines are.
	d.Ungroup([]Shape{link})
	if _, err := d.Group([]Shape{link, round}); err != nil {
		t.Fatal(err)
	}
	if got, want := d.Body([]Shape{link, round}), (Rect{8, 4, 38, 12}); got != want {
		t.Errorf("two lines of a group held at both ends: Body is %+v, want %+v", got, want)
	}
}

const gridFile = `minidraw 3
canvas 60x20
grid 8x4 on
ruler on
guide column 13
guide column 39
guide row 7

box 1 at 8,4 size 9x5 label "api"
end
`

func TestGridAndGuidesInAFile(t *testing.T) {
	d := New(60, 20)
	mustBox(t, d, 8, 4, 9, 5, "api")
	const plain = "minidraw 1\ncanvas 60x20\n\nbox 1 at 8,4 size 9x5 label \"api\"\nend\n"
	if got := string(d.Encode()); got != plain {
		t.Errorf("with the grid of a new drawing:\n%s\nwant:\n%s", got, plain)
	}
	d.SetGrid(Grid{On: true, X: 8, Y: 4, Ruler: true})
	d.AddGuide(Across, 39)
	d.AddGuide(Down, 7)
	d.AddGuide(Across, 13)
	if got := string(d.Encode()); got != gridFile {
		t.Errorf("Encode:\n%s\nwant:\n%s", got, gridFile)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}
	back, err := Decode([]byte(gridFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := same(back, d); err != nil {
		t.Error(err)
	}

	// Each of the settings by itself is enough to make the file format 3,
	// and only what is not as in a new drawing is written.
	for _, tt := range []struct {
		name  string
		set   func(*Document)
		lines string
	}{
		{"the grid on", func(d *Document) { d.SetGrid(Grid{On: true, X: 4, Y: 2}) }, "grid 4x2 on\n"},
		{"another spacing, off", func(d *Document) { d.SetGrid(Grid{X: 6, Y: 3}) }, "grid 6x3 off\n"},
		{"the rulers", func(d *Document) { d.SetGrid(Grid{X: 4, Y: 2, Ruler: true}) }, "ruler on\n"},
		{"a guide on a column", func(d *Document) { d.AddGuide(Across, 0) }, "guide column 0\n"},
		{"a guide on a row", func(d *Document) { d.AddGuide(Down, 19) }, "guide row 19\n"},
	} {
		d := New(60, 20)
		tt.set(d)
		if got, want := string(d.Encode()), "minidraw 3\ncanvas 60x20\n"+tt.lines+"\nend\n"; got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", tt.name, got, want)
		}
		if err := checkSaved(d); err != nil {
			t.Errorf("%s: %v", tt.name, err)
		}
	}

	// Groups and locks are still format 2 when the grid is as it was.
	g := New(60, 20)
	one, two := mustBox(t, g, 1, 1, 4, 3, ""), mustBox(t, g, 10, 1, 4, 3, "")
	g.Group([]Shape{one, two})
	if got := string(g.Encode()); !strings.HasPrefix(got, "minidraw 2\n") {
		t.Errorf("a drawing with a group and the grid of a new drawing:\n%s\nwant format 2", got)
	}
	g.AddGuide(Down, 3)
	if got := string(g.Encode()); !strings.HasPrefix(got, "minidraw 3\ncanvas 60x20\nguide row 3\n\n") {
		t.Errorf("a drawing with a group and a guide:\n%s\nwant format 3", got)
	}
	if err := checkSaved(g); err != nil {
		t.Error(err)
	}

	// Written by hand: in any place among the shapes, and off said aloud.
	hand, err := Decode([]byte("minidraw 3\ncanvas 60x20\nbox 1 at 8,4 size 9x5\nguide row 7\n  ruler   off\ngrid 3x5 off\nguide column 2\nend\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hand.Grid(), (Grid{X: 3, Y: 5}); got != want || !slices.Equal(hand.Guides(Across), []int{2}) || !slices.Equal(hand.Guides(Down), []int{7}) {
		t.Errorf("written by hand: grid %+v and guides %v", got, hand.guides)
	}
}

func TestDecodeSaysWhatIsWrongWithAGrid(t *testing.T) {
	const head = "minidraw 3\ncanvas 30x10\n"
	for _, tt := range []struct {
		name, lines string
		line        int
		mention     string
	}{
		{"no spacing", "grid on\n", 3, `expected the spacing of the grid as COLUMNSxROWS, such as "4x2", found "on"`},
		{"nothing after grid", "grid\n", 3, `expected the spacing of the grid as COLUMNSxROWS, such as "4x2", found the end of the line`},
		{"one number", "grid 4 on\n", 3, `expected the spacing of the grid as COLUMNSxROWS, such as "4x2", found "4"`},
		{"no room between lines", "grid 0x2 on\n", 3, "a grid of 0x2 cannot be: the lines of a grid are from 1 to 1000 cells apart"},
		{"too wide", "grid 4x1001 on\n", 3, "a grid of 4x1001 cannot be"},
		{"neither on nor off", "grid 4x2\n", 3, `expected "on" or "off", found the end of the line`},
		{"something else than on or off", "grid 4x2 yes\n", 3, `expected "on" or "off", found "yes"`},
		{"more after on", "grid 4x2 on top\n", 3, `expected the end of the line, found "top"`},
		{"two grids", "grid 4x2 on\ngrid 8x4 on\n", 4, `there is a "grid" on line 3 already`},
		{"a ruler that is neither", "ruler\n", 3, `expected "on" or "off", found the end of the line`},
		{"two rulers", "ruler on\nbox 1 at 1,1 size 4x3\nruler off\n", 5, `there is a "ruler" on line 3 already`},
		{"a guide on nothing", "guide 12\n", 3, `expected "column" or "row", found "12"`},
		{"a guide with no number", "guide row\n", 3, "expected the number of the row, found the end of the line"},
		{"a guide below zero", "guide column -1\n", 3, `expected the number of the column, found "-1"`},
		{"a guide off the canvas across", "guide column 30\n", 3, "a guide on column 30 is off the canvas, whose last column is 29"},
		{"a guide off the canvas down", "guide row 10\n", 3, "a guide on row 10 is off the canvas, whose last row is 9"},
		{"the same guide twice", "guide row 4\nguide column 4\nguide row 4\n", 5, "there is a guide on row 4 already"},
		{"more after a guide", "guide row 4 5\n", 3, `expected the end of the line, found "5"`},
	} {
		d, err := Decode([]byte(head + tt.lines + "end\n"))
		var fe *FormatError
		switch {
		case err == nil:
			t.Errorf("%s: read as a drawing with grid %+v and guides %v, want an error", tt.name, d.grid, d.guides)
		case !errors.As(err, &fe):
			t.Errorf("%s: %v is not a FormatError", tt.name, err)
		case fe.Line != tt.line || !strings.Contains(fe.Msg, tt.mention):
			t.Errorf("%s: %q on line %d; want line %d and a mention of %q", tt.name, fe.Msg, fe.Line, tt.line, tt.mention)
		}
	}
}

// The grid and the guides are part of what a snapshot holds, and nothing
// else about the drawing changes when they do.
func TestSnapshotHoldsTheGridAndTheGuides(t *testing.T) {
	d := New(60, 20)
	mustBox(t, d, 8, 4, 9, 5, "api")
	start := d.Snapshot(nil)
	if d.Snapshot(start) != start {
		t.Fatal("nothing changed, and the snapshot is another")
	}
	var moments []*Snapshot
	var was []string
	last := start
	for i, change := range []func(){
		func() { d.SetGrid(Grid{On: true, X: 4, Y: 2}) },
		func() { d.AddGuide(Across, 20) },
		func() { d.AddGuide(Down, 5) },
		func() { d.SetGrid(Grid{On: true, X: 8, Y: 4, Ruler: true}) },
		func() { d.RemoveGuide(Across, 20) },
		func() { d.AddGuide(Across, 21) },
	} {
		change()
		next := d.Snapshot(last)
		if next == last || last.Shows(d) {
			t.Fatalf("change %d is not a change to the snapshot", i)
		}
		if !next.Shows(d) {
			t.Fatalf("change %d: the snapshot does not show the drawing it was taken of", i)
		}
		last = next
		moments, was = append(moments, next), append(was, everything(d))
	}
	for _, i := range []int{2, 0, 5, 3, 1, 4} {
		d.Restore(moments[i])
		if got := everything(d); got != was[i] {
			t.Errorf("moment %d restored:\n%s\nwant:\n%s", i, got, was[i])
		}
		// Changing the guides from here leaves the snapshots as they are.
		d.AddGuide(Across, 33)
		d.RemoveGuide(Down, 5)
	}
	d.Restore(start)
	if got, want := d.Grid(), (Grid{X: 4, Y: 2}); got != want || len(d.Guides(Across))+len(d.Guides(Down)) != 0 {
		t.Errorf("back at the start the grid is %+v and the guides %v", got, d.guides)
	}
}

// A step taken after Mark is as if it had not been taken once the mark is
// gone back to, whatever the step was: a move, a resize of boxes or of all
// the shapes as one, one that went all the way, part of it, further than
// asked, or nowhere. The drawing is as it was, and so is the drag: the
// steps that follow go as they do in a twin of the drawing in which the
// step was never taken.
//
// Taking the same step back would not do that: the shapes can be brought
// back to where they were, and the lines that followed them are then
// often not as they were drawn.
func TestMarkTakesAStepBack(t *testing.T) { seeds.Each(t, 13, markTakesAStepBack) }

func markTakesAStepBack(t *testing.T, rng *rand.Rand) {
	taken, further, short, notBySteppingBack := 0, 0, 0, 0
	for round := 0; round < 480; round++ {
		// Twins: the same numbers make the same drawing twice.
		seed := rng.Int63()
		d := randomScene(t, rand.New(rand.NewSource(seed)), round)
		twin := randomScene(t, rand.New(rand.NewSource(seed)), round)
		var shapes, twins []Shape
		var boxes, twinBoxes []*Box
		for i, s := range d.Shapes() {
			if rng.Intn(3) == 0 {
				continue
			}
			shapes, twins = append(shapes, s), append(twins, twin.Shapes()[i])
			if b, ok := s.(*Box); ok {
				boxes, twinBoxes = append(boxes, b), append(twinBoxes, twin.Shapes()[i].(*Box))
			}
		}
		if len(shapes) == 0 {
			continue
		}
		kind := min(round%4, 2) // a move, a resize of boxes, or, half the time, of all as one
		g, h := d.Drag(shapes), twin.Drag(twins)
		step := func(g *Drag, boxes []*Box, c Corner, dx, dy int) (int, int) {
			switch kind {
			case 0:
				return g.Move(dx, dy)
			case 1:
				return g.Resize(boxes, c, dx, dy)
			}
			// One way at a time, as the editor asks for it.
			if c%2 == 0 {
				dy = 0
			} else {
				dx = 0
			}
			return g.Scale(c, dx, dy)
		}
		for i := 0; i < 6; i++ {
			// A step that both take.
			c, dx, dy := Corner(rng.Intn(4)), rng.Intn(13)-6, rng.Intn(9)-4
			ax, ay := step(g, boxes, c, dx, dy)
			bx, by := step(h, twinBoxes, c, dx, dy)
			if ax != bx || ay != by || everything(d) != everything(twin) {
				t.Fatalf("round %d: the twins are not alike after a step of %d,%d, which went %d,%d and %d,%d:\n%s\nand\n%s", round, dx, dy, ax, ay, bx, by, everything(d), everything(twin))
			}
			// A step that only one takes, and takes back.
			before, frame := everything(d), g.scaled
			back := g.Mark()
			c, dx, dy = Corner(rng.Intn(4)), rng.Intn(13)-6, rng.Intn(9)-4
			sx, sy := step(g, boxes, c, dx, dy)
			if kind == 2 && c%2 == 0 {
				dy = 0
			} else if kind == 2 {
				dx = 0
			}
			switch {
			case sx == 0 && sy == 0:
			case abs(sx) > abs(dx) || abs(sy) > abs(dy):
				further++
			case sx != dx || sy != dy:
				short++
			default:
				taken++
			}
			if (sx != 0 || sy != 0) && i%2 == 0 {
				// What the reverse of the step would have left, for the
				// count of how often that is not the drawing as it was.
				// Every other time only, since it puts back some of what
				// going back to the mark has to.
				undo := g.Mark()
				step(g, boxes, c, -sx, -sy)
				if everything(d) != before {
					notBySteppingBack++
				}
				undo()
			}
			back()
			if got := everything(d); got != before {
				t.Fatalf("round %d: after a step of %d,%d that went %d,%d and was taken back, the drawing is\n%s\nwant\n%s", round, dx, dy, sx, sy, got, before)
			}
			if g.scaled != frame {
				t.Fatalf("round %d: the frame of the drag is not the one it had", round)
			}
			if err := checkAttached(d); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
		g.Cancel()
		h.Cancel()
		if everything(d) != everything(twin) {
			t.Fatalf("round %d: the twins are not alike after Cancel:\n%s\nand\n%s", round, everything(d), everything(twin))
		}
	}
	if taken < 200 || short < 100 || further < 2 || notBySteppingBack < 2 {
		t.Errorf("%d steps went all the way, %d part of it and %d further, and %d times the step back would not have put the drawing back, so those were hardly tried", taken, short, further, notBySteppingBack)
	}
	t.Logf("%d steps went all the way, %d part of it, %d further; %d times the step back would not have put the drawing back", taken, short, further, notBySteppingBack)
}
