package diagram

import (
	"errors"
	"math/rand"
	"reflect"
	"testing"
)

func TestPickPutsWhatShowsFirst(t *testing.T) {
	d := New(40, 16)
	inner := mustBox(t, d, 4, 3, 8, 4, "")
	container := mustBox(t, d, 0, 0, 20, 10, "") // drawn later, the inner box still shows on it
	through := mustLine(t, d, Point{2, 5}, Point{15, 5})
	hi := mustText(t, d, 6, 4, "hi")
	cross := mustLine(t, d, Point{14, 2}, Point{14, 8})
	early := mustBox(t, d, 22, 0, 8, 6, "")
	late := mustBox(t, d, 26, 3, 8, 6, "")
	under := mustText(t, d, 0, 12, "abc")
	over := mustText(t, d, 2, 12, "xyz")
	stub := mustLine(t, d, Point{33, 5}, Point{38, 5}) // ends on the edge of late
	onEdge := mustText(t, d, 6, 3, "x")                // on the top edge of inner

	// What the picks are judged against.
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	want := picture(`
┌──────────────────┐  ┌──────┐
│                  │  │      │
│             │    │  │      │
│   ┌─x────┐  │    │  │   ┌──┴───┐
│   │ hi   │  │    │  │   │      │
│ ──┤      ├──┼─   │  └───┤      ├─────
│   └──────┘  │    │      │      │
│             │    │      │      │
│             │    │      └──────┘
└──────────────────┘


abxyz



`)
	if got := r.Text(); got != want {
		t.Fatalf("the drawing is\n%s\nwant\n%s", got, want)
	}

	tests := []struct {
		name string
		p    Point
		want []Shape
	}{
		{"text on a box in a box", Point{6, 4}, []Shape{hi, inner, container}},
		{"beside the text", Point{9, 4}, []Shape{inner, container}},
		{"line hidden behind the inner box", Point{8, 5}, []Shape{inner, container, through}},
		{"the same line where it shows", Point{13, 5}, []Shape{through, container}},
		{"two lines crossing", Point{14, 5}, []Shape{cross, through, container}},
		{"box border where a line joins it", Point{4, 5}, []Shape{inner, through, container}},
		{"text on a box border", Point{6, 3}, []Shape{onEdge, inner, container}},
		{"edge of the inner box", Point{4, 4}, []Shape{inner, container}},
		{"blank part of the container", Point{17, 8}, []Shape{container}},
		{"corner of the container", Point{0, 0}, []Shape{container}},
		{"where two boxes overlap", Point{27, 4}, []Shape{late, early}},
		{"corner of the later box inside the earlier", Point{26, 3}, []Shape{late, early}},
		{"only the earlier box", Point{23, 1}, []Shape{early}},
		{"box border where a line ends", Point{33, 5}, []Shape{late, stub}},
		{"border of a box covered by another there", Point{28, 5}, []Shape{late, early}},
		{"border shared by two boxes", Point{26, 5}, []Shape{late, early}},
		{"the same line beside the box", Point{34, 5}, []Shape{stub}},
		{"two texts in one cell", Point{2, 12}, []Shape{over, under}},
		{"only the earlier text", Point{1, 12}, []Shape{under}},
		{"empty canvas", Point{36, 12}, nil},
		{"off the canvas", Point{-1, 3}, nil},
	}
	for _, tt := range tests {
		got := d.Pick(tt.p)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Pick(%v) = %v, want %v", tt.name, tt.p, names(got), names(tt.want))
		}
		// The first box is the one that e edits and that shows on top.
		for _, s := range got {
			if b, ok := s.(*Box); ok {
				if top := d.BoxAt(tt.p); top != b {
					t.Errorf("%s: first box picked is %v, BoxAt says %v", tt.name, b.Rect, top.Rect)
				}
				break
			}
		}
	}
}

// names lists shapes by ID for a failure message.
func names(shapes []Shape) []ID {
	ids := make([]ID, len(shapes))
	for i, s := range shapes {
		ids[i] = s.ID()
	}
	return ids
}

func TestWithinTakesWholeShapesOnly(t *testing.T) {
	d := New(40, 12)
	box := mustBox(t, d, 2, 1, 6, 3, "")
	line := mustLine(t, d, Point{10, 2}, Point{14, 2}, Point{14, 5})
	text := mustText(t, d, 3, 6, "note\nx")
	mustBox(t, d, 20, 0, 6, 3, "")

	tests := []struct {
		area Rect
		want []Shape
	}{
		{Rect{0, 0, 40, 12}, d.Shapes()},
		{Rect{2, 1, 6, 3}, []Shape{box}},        // exactly the box
		{Rect{3, 1, 6, 3}, nil},                 // one column short of it
		{Rect{2, 1, 13, 5}, []Shape{box, line}}, // the bend's whole extent counts
		{Rect{2, 1, 13, 4}, []Shape{box}},       // the line's last cell is outside
		{Rect{0, 0, 16, 8}, []Shape{box, line, text}},
		{Rect{3, 6, 4, 1}, nil}, // the text's second row is outside
		{Rect{4, 2, 2, 1}, nil}, // inside the box is not around it
	}
	for _, tt := range tests {
		if got := d.Within(tt.area); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Within(%v) = %v, want %v", tt.area, names(got), names(tt.want))
		}
	}
}

func TestMoveShapesKeepsThemTogetherAndOnTheCanvas(t *testing.T) {
	d := New(30, 12)
	box := mustBox(t, d, 2, 1, 6, 3, "")
	line := mustLine(t, d, Point{10, 2}, Point{14, 2}, Point{14, 5})
	text := mustText(t, d, 3, 6, "note")
	stays := mustBox(t, d, 20, 8, 4, 3, "")
	group := []Shape{box, line, text}

	check := func(when string, dx, dy int, boxAt, lineStart, textAt Point) {
		t.Helper()
		if got := (Point{box.Rect.X, box.Rect.Y}); got != boxAt || box.Rect.W != 6 || box.Rect.H != 3 {
			t.Errorf("%s: box is %v, want it at %v, still 6x3", when, box.Rect, boxAt)
		}
		want := []Point{lineStart, {lineStart.X + 4, lineStart.Y}, {lineStart.X + 4, lineStart.Y + 3}}
		if !reflect.DeepEqual(line.Points, want) {
			t.Errorf("%s: line is %v, want %v", when, line.Points, want)
		}
		if text.At != textAt {
			t.Errorf("%s: text is at %v, want %v", when, text.At, textAt)
		}
		if stays.Rect != (Rect{20, 8, 4, 3}) {
			t.Errorf("%s: a box that was not moved is now %v", when, stays.Rect)
		}
	}

	if dx, dy := d.MoveShapes(group, 3, 2); dx != 3 || dy != 2 {
		t.Errorf("moved by %d,%d, want 3,2", dx, dy)
	}
	check("after 3,2", 3, 2, Point{5, 3}, Point{13, 4}, Point{6, 8})

	// The box is the leftmost and topmost, so it decides how far up and
	// left all three can go; the line and the text decide the other way.
	if dx, dy := d.MoveShapes(group, -8, -8); dx != -5 || dy != -3 {
		t.Errorf("moved by %d,%d towards the top left corner, want -5,-3", dx, dy)
	}
	check("in the top left corner", -5, -3, Point{0, 0}, Point{8, 1}, Point{1, 5})
	if dx, dy := d.MoveShapes(group, -1, 0); dx != 0 || dy != 0 {
		t.Errorf("moved by %d,%d at the edge, want 0,0", dx, dy)
	}
	if dx, dy := d.MoveShapes(group, 100, 100); dx != 17 || dy != 6 {
		t.Errorf("moved by %d,%d towards the bottom right corner, want 17,6", dx, dy)
	}
	check("in the bottom right corner", 17, 6, Point{17, 6}, Point{25, 7}, Point{18, 11})

	if dx, dy := d.MoveShapes(nil, 1, 1); dx != 0 || dy != 0 {
		t.Errorf("moving nothing went %d,%d", dx, dy)
	}
}

func TestResizeBoxes(t *testing.T) {
	tests := []struct {
		name           string
		corner         Corner
		dx, dy         int
		wantDX, wantDY int
		want           Rect // of a box that starts as 4,3 6x4 on a 20x12 canvas
	}{
		{"bottom right grows", BottomRight, 3, 2, 3, 2, Rect{4, 3, 9, 6}},
		{"bottom right shrinks", BottomRight, -2, -1, -2, -1, Rect{4, 3, 4, 3}},
		{"top left grows", TopLeft, -3, -2, -3, -2, Rect{1, 1, 9, 6}},
		{"top left shrinks", TopLeft, 2, 1, 2, 1, Rect{6, 4, 4, 3}},
		{"top right", TopRight, 2, -1, 2, -1, Rect{4, 2, 8, 5}},
		{"bottom left", BottomLeft, -1, 3, -1, 3, Rect{3, 3, 7, 7}},
		{"one way only", BottomRight, 0, 4, 0, 4, Rect{4, 3, 6, 8}},
		{"stops at 2 by 2", BottomRight, -9, -9, -4, -2, Rect{4, 3, 2, 2}},
		{"stops at 2 by 2 from the other corner", TopLeft, 9, 9, 4, 2, Rect{8, 5, 2, 2}},
		{"stops at the canvas edge", BottomRight, 50, 50, 10, 5, Rect{4, 3, 16, 9}},
		{"stops at the canvas origin", TopLeft, -50, -50, -4, -3, Rect{0, 0, 10, 7}},
	}
	for _, tt := range tests {
		d := New(20, 12)
		b := mustBox(t, d, 4, 3, 6, 4, "")
		far := b.Corner(tt.corner.Next().Next())
		dx, dy := d.ResizeBoxes([]*Box{b}, tt.corner, tt.dx, tt.dy)
		if dx != tt.wantDX || dy != tt.wantDY || b.Rect != tt.want {
			t.Errorf("%s: went %d,%d and left %v, want %d,%d and %v", tt.name, dx, dy, b.Rect, tt.wantDX, tt.wantDY, tt.want)
		}
		if got := b.Corner(tt.corner.Next().Next()); got != far {
			t.Errorf("%s: the opposite corner moved from %v to %v", tt.name, far, got)
		}
	}

	// Several boxes change by the same amount, which is as much as the one
	// with the least room can take.
	d := New(20, 12)
	big := mustBox(t, d, 0, 0, 8, 6, "")
	small := mustBox(t, d, 10, 0, 3, 4, "")
	both := []*Box{big, small}
	if dx, dy := d.ResizeBoxes(both, BottomRight, -5, -5); dx != -1 || dy != -2 {
		t.Errorf("two boxes shrank by %d,%d, want -1,-2 as the small one allows", dx, dy)
	}
	if big.Rect != (Rect{0, 0, 7, 4}) || small.Rect != (Rect{10, 0, 2, 2}) {
		t.Errorf("after shrinking: %v and %v", big.Rect, small.Rect)
	}
	if dx, dy := d.ResizeBoxes(both, BottomRight, 30, 30); dx != 8 || dy != 8 {
		t.Errorf("two boxes grew by %d,%d, want 8,8 as the canvas allows", dx, dy)
	}
	if big.Rect != (Rect{0, 0, 15, 12}) || small.Rect != (Rect{10, 0, 10, 10}) {
		t.Errorf("after growing: %v and %v", big.Rect, small.Rect)
	}
}

func TestMoveLinePoint(t *testing.T) {
	straight := []Point{{2, 4}, {7, 4}}
	upright := []Point{{3, 1}, {3, 6}}
	bent := []Point{{2, 4}, {7, 4}, {7, 8}}
	zed := []Point{{0, 2}, {4, 2}, {4, 5}, {8, 5}}
	tests := []struct {
		name   string
		pts    []Point
		i      int
		dx, dy int
		want   []Point
		wantI  int
	}{
		{"end along the line", straight, 1, 3, 0, []Point{{2, 4}, {10, 4}}, 1},
		{"start along the line", straight, 0, -2, 0, []Point{{0, 4}, {7, 4}}, 0},
		{"end past the start", straight, 1, -8, 0, []Point{{2, 4}, {0, 4}}, 1},
		{"end off the line makes a corner", straight, 1, 0, 2, []Point{{2, 4}, {7, 4}, {7, 6}}, 2},
		{"start off the line makes a corner", straight, 0, 0, -3, []Point{{2, 1}, {2, 4}, {7, 4}}, 0},
		{"end of an upright line makes a corner", upright, 1, 4, 0, []Point{{3, 1}, {3, 6}, {7, 6}}, 2},
		{"start of an upright line makes a corner", upright, 0, -2, 0, []Point{{1, 1}, {3, 1}, {3, 6}}, 0},
		{"end of a bent line, along its last part", bent, 2, 0, 1, []Point{{2, 4}, {7, 4}, {7, 9}}, 2},
		{"end of a bent line, across: the corner follows", bent, 2, 3, 0, []Point{{2, 4}, {10, 4}, {10, 8}}, 2},
		{"start of a bent line, across: the corner follows", bent, 0, 0, 2, []Point{{2, 6}, {7, 6}, {7, 8}}, 0},
		{"corner: each end follows one way", bent, 1, 2, -1, []Point{{2, 3}, {9, 3}, {9, 8}}, 1},
		{"end back level with the start: straight again", bent, 2, 0, -4, []Point{{2, 4}, {7, 4}}, 1},
		{"corner onto the end: straight again", bent, 1, 0, 4, []Point{{2, 8}, {7, 8}}, 1},
		{"corner onto the start: straight again", bent, 1, -5, 0, []Point{{2, 4}, {2, 8}}, 0},
		{"jump cut down at the canvas edge", straight, 1, 8, 0, []Point{{2, 4}, {11, 4}}, 1},
		{"jump cut down so the line keeps a length", straight, 1, -5, 0, []Point{{2, 4}, {3, 4}}, 1},
		{"inner corner of a line with two", zed, 1, 2, 0, []Point{{0, 2}, {6, 2}, {6, 5}, {8, 5}}, 1},
		{"end of a line with two corners", zed, 3, 0, -1, []Point{{0, 2}, {4, 2}, {4, 4}, {8, 4}}, 3},
		{"two corners pulled into one row: straight", zed, 3, 0, -3, []Point{{0, 2}, {8, 2}}, 1},
	}
	for _, tt := range tests {
		d := New(12, 10)
		l := mustLine(t, d, tt.pts...)
		i, err := d.MoveLinePoint(l, tt.i, tt.dx, tt.dy)
		if err != nil || i != tt.wantI || !reflect.DeepEqual(l.Points, tt.want) {
			t.Errorf("%s: MoveLinePoint(%v, %d, %d,%d) left %v with the point at %d (%v), want %v at %d",
				tt.name, tt.pts, tt.i, tt.dx, tt.dy, l.Points, i, err, tt.want, tt.wantI)
		}
	}

	refused := []struct {
		name   string
		pts    []Point
		i      int
		dx, dy int
		want   error
	}{
		{"off the left edge", []Point{{0, 4}, {7, 4}}, 0, -1, 0, ErrOutside},
		{"off the bottom edge", []Point{{3, 1}, {3, 9}}, 1, 0, 4, ErrOutside},
		{"corner that would push an end off", []Point{{2, 0}, {7, 0}, {7, 8}}, 1, 0, -1, ErrOutside},
		{"onto the other end", []Point{{2, 4}, {3, 4}}, 0, 1, 0, ErrLineShape},
		{"no such point", straight, 2, 1, 0, ErrLineShape},
	}
	for _, tt := range refused {
		d := New(12, 10)
		l := mustLine(t, d, tt.pts...)
		i, err := d.MoveLinePoint(l, tt.i, tt.dx, tt.dy)
		if !errors.Is(err, tt.want) || i != tt.i || !reflect.DeepEqual(l.Points, tt.pts) {
			t.Errorf("%s: got %v with the point at %d and error %v, want it unchanged and %v", tt.name, l.Points, i, err, tt.want)
		}
	}
}

// Whatever point of whatever line is moved wherever, the line stays a valid
// one or is left exactly as it was.
func TestMoveLinePointKeepsLinesValid(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for round := 0; round < 3000; round++ {
		d := New(4+rng.Intn(20), 4+rng.Intn(12))
		pts := []Point{{rng.Intn(d.w), rng.Intn(d.h)}}
		across := rng.Intn(2) == 0
		for n := 1 + rng.Intn(5); n > 0; n-- {
			p := pts[len(pts)-1]
			if across {
				p.X = rng.Intn(d.w)
			} else {
				p.Y = rng.Intn(d.h)
			}
			if p != pts[len(pts)-1] {
				pts = append(pts, p)
			}
			// Mostly turn, sometimes carry straight on or double back.
			if rng.Intn(5) > 0 {
				across = !across
			}
		}
		if len(pts) < 2 {
			continue
		}
		l := mustLine(t, d, pts...)
		for step := 0; step < 30; step++ {
			before := append([]Point(nil), l.Points...)
			i := rng.Intn(len(l.Points))
			dx, dy := rng.Intn(19)-9, rng.Intn(11)-5
			at, err := d.MoveLinePoint(l, i, dx, dy)
			switch {
			case err != nil:
				if at != i || !reflect.DeepEqual(l.Points, before) {
					t.Fatalf("round %d: a refused move of point %d of %v by %d,%d left %v at %d", round, i, before, dx, dy, l.Points, at)
				}
			case d.checkLine(l.Points) != nil || at < 0 || at >= len(l.Points):
				t.Fatalf("round %d: moving point %d of %v by %d,%d left %v at %d: %v", round, i, before, dx, dy, l.Points, at, d.checkLine(l.Points))
			}
		}
	}
}

func TestRememberPutsShapesBack(t *testing.T) {
	d := New(30, 12)
	box := mustBox(t, d, 2, 1, 6, 3, "api")
	line := mustLine(t, d, Point{10, 2}, Point{14, 2})
	text := mustText(t, d, 3, 6, "note")
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	before := r.Text()

	restore := Remember(d.Shapes())
	d.MoveShapes(d.Shapes(), 5, 3)
	d.ResizeBoxes([]*Box{box}, TopLeft, -2, -1)
	if _, err := d.MoveLinePoint(line, 1, 0, 3); err != nil {
		t.Fatal(err)
	}
	text.At.X++
	box.Label = "kept" // not a matter of place or size
	restore()

	if len(line.Points) != 2 {
		t.Errorf("line has %d points after restoring, want its 2", len(line.Points))
	}
	box.Label = "api"
	r = NewRaster(d.Bounds())
	r.DrawAll(d)
	if got := r.Text(); got != before {
		t.Errorf("after restoring:\n%s\nwant:\n%s", got, before)
	}

	// Restoring twice, or after more changes, still gives the same.
	d.MoveShapes(d.Shapes(), 1, 1)
	line.Points[0].X = 0
	restore()
	r = NewRaster(d.Bounds())
	r.DrawAll(d)
	if got := r.Text(); got != before {
		t.Errorf("after restoring a second time:\n%s\nwant:\n%s", got, before)
	}
}

// pair draws two boxes joined by a line, with a note under them, and returns
// the boxes and the line.
func pair(t *testing.T, d *Document) []Shape {
	t.Helper()
	api := mustBox(t, d, 2, 1, 7, 3, "api")
	line := mustLine(t, d, Point{8, 2}, Point{13, 2})
	db := mustBox(t, d, 13, 1, 6, 3, "db")
	mustText(t, d, 3, 5, "note")
	return []Shape{api, line, db}
}

func draw(d *Document) string {
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	return r.Text()
}

func TestPasteKeepsCopiesTogetherAndJoined(t *testing.T) {
	d := New(30, 12)
	shapes := pair(t, d)
	before := []Rect{shapes[0].Bounds(), shapes[1].Bounds(), shapes[2].Bounds()}

	copies, err := d.Paste(shapes, Point{9, 7})
	if err != nil {
		t.Fatal(err)
	}
	want := picture(`

  ┌─────┐    ┌────┐
  │ api ├────┤ db │
  └─────┘    └────┘

   note

         ┌─────┐    ┌────┐
         │ api ├────┤ db │
         └─────┘    └────┘


`)
	if got := draw(d); got != want {
		t.Errorf("after pasting:\n%s\nwant:\n%s", got, want)
	}

	// The copies are new shapes on top of the others, in the same order.
	all := d.Shapes()
	if len(copies) != 3 || len(all) != 7 || !reflect.DeepEqual(all[4:], copies) {
		t.Fatalf("%d copies, %d shapes in the document, the last being %v", len(copies), len(all), names(all[4:]))
	}
	for i, c := range copies {
		if c.ID() != ID(5+i) {
			t.Errorf("copy %d has ID %d, want %d", i, c.ID(), 5+i)
		}
		if shapes[i].Bounds() != before[i] {
			t.Errorf("original %d moved to %v", i, shapes[i].Bounds())
		}
	}
	api, line, db := copies[0].(*Box), copies[1].(*Line), copies[2].(*Box)
	if api.Rect != (Rect{9, 7, 7, 3}) || api.Label != "api" || db.Rect != (Rect{20, 7, 6, 3}) || db.Label != "db" {
		t.Errorf("copied boxes: %+v and %+v", api, db)
	}
	// The line's ends are on the edges of the copies, not of the originals.
	if !api.OnEdge(line.Points[0]) || !db.OnEdge(line.Points[1]) {
		t.Errorf("copied line %v does not end on the copied boxes %v and %v", line.Points, api.Rect, db.Rect)
	}

	// A copy shares nothing with its original.
	line.Points[0].X = 12
	api.Label = "changed"
	if orig := shapes[1].(*Line); orig.Points[0] != (Point{8, 2}) || shapes[0].(*Box).Label != "api" {
		t.Errorf("changing a copy changed its original: %v", orig.Points)
	}
}

func TestPasteStaysOnTheCanvas(t *testing.T) {
	tests := []struct {
		at   Point
		want Point // top left corner of the box copy; the group is 17 by 3
	}{
		{Point{0, 0}, Point{0, 0}},
		{Point{13, 9}, Point{13, 9}}, // just fits
		{Point{14, 9}, Point{13, 9}},
		{Point{29, 11}, Point{13, 9}},
		{Point{20, 4}, Point{13, 4}}, // only across
		{Point{-5, -5}, Point{0, 0}},
	}
	for _, tt := range tests {
		d := New(30, 12)
		copies, err := d.Paste(pair(t, d), tt.at)
		if err != nil {
			t.Fatal(err)
		}
		api, line, db := copies[0].(*Box), copies[1].(*Line), copies[2].(*Box)
		if got := (Point{api.Rect.X, api.Rect.Y}); got != tt.want {
			t.Errorf("pasted at %v: landed at %v, want %v", tt.at, got, tt.want)
		}
		if !api.OnEdge(line.Points[0]) || !db.OnEdge(line.Points[1]) || db.Rect.X-api.Rect.X != 11 {
			t.Errorf("pasted at %v: the copies came apart: %v, %v, %v", tt.at, api.Rect, line.Points, db.Rect)
		}
		for _, c := range copies {
			if !d.Bounds().ContainsRect(c.Bounds()) {
				t.Errorf("pasted at %v: %v is off the canvas", tt.at, c.Bounds())
			}
		}
	}
}

// Copies that would lie exactly on shapes like them go a step aside instead,
// so that no shape ends up invisible under its double.
func TestPasteStepsOffItsTwins(t *testing.T) {
	d := New(30, 12)
	shapes := pair(t, d)
	corner := func(copies []Shape) Point {
		r := Extent(copies)
		return Point{r.X, r.Y}
	}
	paste := func(src []Shape, at Point) []Shape {
		t.Helper()
		copies, err := d.Paste(src, at)
		if err != nil {
			t.Fatal(err)
		}
		return copies
	}

	// Where the originals are: one step down and right. Again: two steps.
	first := paste(shapes, Point{2, 1})
	if got := corner(first); got != (Point{4, 2}) {
		t.Errorf("first paste on the originals landed at %v, want 4,2", got)
	}
	if got := corner(paste(shapes, Point{2, 1})); got != (Point{6, 3}) {
		t.Errorf("second paste on the originals landed at %v, want 6,3", got)
	}
	// Copies of the copies step off the copies.
	if got := corner(paste(first, Point{4, 2})); got != (Point{8, 4}) {
		t.Errorf("paste on the first copies landed at %v, want 8,4", got)
	}
	// One shape of the group on its twin is enough: here only the line.
	// In the canvas's far corner there is no room down or right, so the step
	// is up and left.
	paste([]Shape{shapes[1]}, Point{19, 10})
	if got := corner(paste(shapes, Point{14, 9})); got != (Point{11, 8}) {
		t.Errorf("paste with its line on a twin, in the canvas corner, landed at %v, want 11,8 (a step up and left from 13,9)", got)
	}

	// Near the pair but not on it: exactly where asked.
	if got := corner(paste(shapes, Point{3, 1})); got != (Point{3, 1}) {
		t.Errorf("paste one column off the originals landed at %v, want 3,1", got)
	}

	// A box hides a box of the same size under it whatever the labels; a
	// text does not hide different words.
	d = New(30, 12)
	box := mustBox(t, d, 2, 1, 7, 3, "api")
	text := mustText(t, d, 3, 6, "note")
	renamed := &Box{Rect: box.Rect, Label: "other"}
	if got := corner(paste([]Shape{renamed}, Point{2, 1})); got != (Point{4, 2}) {
		t.Errorf("a box pasted on one of its size landed at %v, want 4,2", got)
	}
	if got := corner(paste([]Shape{&Text{At: text.At, Content: "else"}}, text.At)); got != text.At {
		t.Errorf("a different text pasted on a text landed at %v, want %v", got, text.At)
	}
	if got := corner(paste([]Shape{text}, text.At)); got != (Point{5, 7}) {
		t.Errorf("the same text pasted on itself landed at %v, want 5,7", got)
	}
}

func TestPasteAddsAllOrNothing(t *testing.T) {
	d := New(12, 6)
	mustBox(t, d, 0, 0, 4, 3, "")
	good := &Box{Rect: Rect{0, 0, 3, 2}}
	tests := []struct {
		name   string
		shapes []Shape
		want   error
	}{
		{"wider than the canvas", []Shape{good, &Line{Points: []Point{{0, 1}, {12, 1}}}}, ErrOutside},
		{"taller than the canvas", []Shape{good, &Box{Rect: Rect{0, 0, 2, 7}}}, ErrOutside},
		{"a box too small", []Shape{good, &Box{Rect: Rect{0, 0, 1, 3}}}, ErrBoxSize},
		{"a line with one point", []Shape{good, &Line{Points: []Point{{1, 1}}}}, ErrLineShape},
		{"a slanted line", []Shape{good, &Line{Points: []Point{{1, 1}, {3, 2}}}}, ErrLineShape},
		{"an empty text", []Shape{good, &Text{At: Point{1, 1}, Content: " "}}, ErrEmptyText},
	}
	wide := []Shape{good, &Text{At: Point{1, 1}, Content: "漢"}}
	if copies, err := d.Paste(wide, Point{5, 2}); err == nil || copies != nil || len(d.Shapes()) != 1 {
		t.Errorf("a text with a wide character: Paste returned %v and %v", names(copies), err)
	}
	for _, tt := range tests {
		copies, err := d.Paste(tt.shapes, Point{5, 2})
		if !errors.Is(err, tt.want) || copies != nil || len(d.Shapes()) != 1 {
			t.Errorf("%s: Paste returned %v and %v, leaving %d shapes; want %v and the 1 shape", tt.name, names(copies), err, len(d.Shapes()), tt.want)
		}
	}
	if copies, err := d.Paste(nil, Point{5, 2}); copies != nil || err != nil || len(d.Shapes()) != 1 {
		t.Errorf("pasting nothing returned %v and %v", names(copies), err)
	}

	// The next ID was not used up by the pastes that were refused.
	copies, err := d.Paste([]Shape{good}, Point{5, 2})
	if err != nil || len(copies) != 1 || copies[0].ID() != 2 {
		t.Errorf("a good paste after refused ones: %v, %v", names(copies), err)
	}
}

// styled draws one box of every style, side by side, each 10 by 5 and named
// after its style.
func styled(t *testing.T, d *Document) []*Box {
	t.Helper()
	var boxes []*Box
	for i, style := range []Style{Single, Double, Rounded, Heavy, Dashed} {
		b := mustBox(t, d, 2+12*i, 2, 10, 5, style.String())
		b.Style = style
		boxes = append(boxes, b)
	}
	return boxes
}

func TestBoxStyles(t *testing.T) {
	d := New(64, 9)
	boxes := styled(t, d)
	want := picture(`


  ┌────────┐  ╔════════╗  ╭────────╮  ┏━━━━━━━━┓  ┌┄┄┄┄┄┄┄┄┐
  │        │  ║        ║  │        │  ┃        ┃  ┆        ┆
  │ single │  ║ double ║  │rounded │  ┃ heavy  ┃  ┆ dashed ┆
  │        │  ║        ║  │        │  ┃        ┃  ┆        ┆
  └────────┘  ╚════════╝  ╰────────╯  ┗━━━━━━━━┛  └┄┄┄┄┄┄┄┄┘


`)
	if got := draw(d); got != want {
		t.Errorf("one box of each style:\n%s\nwant:\n%s", got, want)
	}

	// Lines join every style: one passing behind all five, one ending on
	// each top edge, one on each bottom edge and one on each top left
	// corner.
	mustLine(t, d, Point{0, 4}, Point{63, 4})
	for _, b := range boxes {
		x := b.Rect.X
		mustLine(t, d, Point{x + 4, 0}, Point{x + 4, 2})
		mustLine(t, d, Point{x + 6, 6}, Point{x + 6, 8})
		mustLine(t, d, Point{x - 1, 2}, Point{x, 2})
	}
	want = picture(`
      │           │           │           │           │
      │           │           │           │           │
 ─┬───┴────┐ ─╦═══╧════╗ ─┬───┴────╮ ─┲━━━┷━━━━┓ ─┬┄┄┄┴┄┄┄┄┐
  │        │  ║        ║  │        │  ┃        ┃  ┆        ┆
──┤ single ├──╢ double ╟──┤rounded ├──┨ heavy  ┠──┤ dashed ├────
  │        │  ║        ║  │        │  ┃        ┃  ┆        ┆
  └─────┬──┘  ╚═════╤══╝  ╰─────┬──╯  ┗━━━━━┯━━┛  └┄┄┄┄┄┬┄┄┘
        │           │           │           │           │
        │           │           │           │           │
`)
	if got := draw(d); got != want {
		t.Errorf("lines joining each style:\n%s\nwant:\n%s", got, want)
	}
}

// Boxes of different styles that share cells are joined as well as the
// characters allow, and a box that is partly hidden keeps its style where it
// shows.
func TestBoxStylesMeeting(t *testing.T) {
	d := New(40, 9)
	build := func(x, y, w, h int, style Style) {
		mustBox(t, d, x, y, w, h, "").Style = style
	}
	build(0, 0, 6, 4, Double)
	build(5, 0, 6, 4, Single) // shares the double box's right edge
	build(12, 0, 6, 4, Heavy)
	build(17, 0, 6, 4, Double) // shares the heavy box's right edge
	build(24, 0, 6, 4, Rounded)
	build(27, 2, 6, 4, Rounded) // covers the first one's bottom right corner
	build(34, 0, 6, 3, Dashed)
	build(34, 2, 6, 3, Dashed) // shares the first one's bottom edge
	build(0, 5, 8, 4, Rounded)
	build(2, 6, 4, 2, Dashed)  // inside the rounded one
	build(12, 5, 2, 2, Double) // the smallest there is
	build(16, 5, 2, 2, Rounded)
	build(20, 5, 2, 2, Heavy)
	want := picture(`
╔════╦────┐ ┏━━━━╤════╗ ╭────╮    ┌┄┄┄┄┐
║    ║    │ ┃    ┃    ║ │    │    ┆    ┆
║    ║    │ ┃    ┃    ║ │  ╭─┴──╮ ├┄┄┄┄┤
╚════╩────┘ ┗━━━━╧════╝ ╰──┤    │ ┆    ┆
                           │    │ └┄┄┄┄┘
╭──────╮    ╔╗  ╭╮  ┏┓     ╰────╯
│ ┌┄┄┐ │    ╚╝  ╰╯  ┗┛
│ └┄┄┘ │
╰──────╯
`)
	if got := draw(d); got != want {
		t.Errorf("styles meeting:\n%s\nwant:\n%s", got, want)
	}
}

func TestStyledCells(t *testing.T) {
	const all = North | East | South | West
	tests := []struct {
		name string
		cell Cell
		want rune
	}{
		{"dashed across", Cell{Mask: East | West, Dashed: East | West}, '┄'},
		{"dashed down", Cell{Mask: North | South, Dashed: North | South}, '┆'},
		{"dashed with a solid line over half of it", Cell{Mask: East | West, Dashed: East | West, Solid: East}, '─'},
		{"dashed and solid over each other", Cell{Mask: East | West, Dashed: East | West, Solid: East | West}, '─'},
		{"dashed corner", Cell{Mask: East | South, Dashed: East | South}, '┌'},
		{"dashed tee", Cell{Mask: North | East | South, Dashed: North | South, Solid: East}, '├'},
		{"dashed line end", Cell{Mask: East, Dashed: East}, '─'},
		{"round corner", Cell{Mask: East | South, Solid: East | South, Round: true}, '╭'},
		{"round corner with a line running in", Cell{Mask: East | South | West, Solid: East | South | West, Round: true}, '┬'},
		{"round corner under a heavy one", Cell{Mask: East | South, Solid: East | South, Heavy: East | South, Round: true}, '┏'},
		{"round where there is no corner", Cell{Mask: East | West, Solid: East | West, Round: true}, '─'},
		{"double across", Cell{Mask: East | West, Solid: East | West, Double: East | West}, '═'},
		{"double corner", Cell{Mask: North | West, Solid: North | West, Double: North | West}, '╝'},
		{"double side, single line", Cell{Mask: North | South | West, Solid: North | South | West, Double: North | South}, '╢'},
		{"single side, double line", Cell{Mask: North | South | West, Solid: North | South | West, Double: West}, '╡'},
		{"double crossing single", Cell{Mask: all, Solid: all, Double: East | West}, '╪'},
		{"double half way along a row", Cell{Mask: East | South | West, Solid: East | South | West, Double: East | South}, '╦'},
		{"double side, heavy line", Cell{Mask: North | East | South, Solid: North | East | South, Double: North | South, Heavy: East}, '╟'},
		{"heavy over double", Cell{Mask: East | West, Solid: East | West, Double: East | West, Heavy: East | West}, '━'},
		{"double line end", Cell{Mask: South, Solid: South, Double: South}, '║'},
		{"styles where there are no lines", Cell{Dashed: all, Solid: all, Double: all, Heavy: all, Round: true}, ' '},
		{"text over any of it", Cell{Mask: all, Double: all, Ch: 'x'}, 'x'},
	}
	for _, tt := range tests {
		if got := tt.cell.Rune(); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}

	// Whatever is in a cell, there is a character for it.
	for mask := Dir(1); mask < 16; mask++ {
		for dashed := Dir(0); dashed < 16; dashed++ {
			for double := Dir(0); double < 16; double++ {
				for heavy := Dir(0); heavy < 16; heavy++ {
					for _, round := range []bool{false, true} {
						c := Cell{Mask: mask, Dashed: dashed, Solid: double | heavy, Double: double, Heavy: heavy, Round: round}
						if ch := c.Rune(); ch == 0 || ch == ' ' {
							t.Fatalf("%+v has no character", c)
						}
					}
				}
			}
		}
	}
}

// A box keeps its style through everything that changes or copies it.
func TestStyleStaysWithTheBox(t *testing.T) {
	d := New(40, 12)
	box := mustBox(t, d, 2, 1, 8, 4, "db")
	box.Style = Double
	line := mustLine(t, d, Point{9, 2}, Point{14, 2})

	restore := Remember(d.Shapes())
	d.MoveShapes(d.Shapes(), 5, 3)
	d.ResizeBoxes([]*Box{box}, BottomRight, 3, 2)
	if box.Style != Double {
		t.Errorf("after moving and resizing the style is %v", box.Style)
	}
	// The box grew over the start of the line, which now passes behind it.
	want := picture(`




       ╔═════════╗
       ║         ╟──
       ║   db    ║
       ║         ║
       ║         ║
       ╚═════════╝


`)
	if got := draw(d); got != want {
		t.Errorf("moved and resized:\n%s\nwant:\n%s", got, want)
	}
	restore()
	if box.Style != Double || box.Rect != (Rect{2, 1, 8, 4}) {
		t.Errorf("after putting it back: %+v", box)
	}

	if c := Clone(box).(*Box); c.Style != Double || c.ID() != 0 {
		t.Errorf("clone: %+v", c)
	}
	copies, err := d.Paste([]Shape{box, line}, Point{20, 6})
	if err != nil {
		t.Fatal(err)
	}
	if c := copies[0].(*Box); c.Style != Double || c.Label != "db" {
		t.Errorf("pasted copy: %+v", c)
	}
	// Changing the copy's style leaves the original's alone.
	copies[0].(*Box).Style = Dashed
	if box.Style != Double {
		t.Errorf("the original became %v", box.Style)
	}

	for i, name := range []string{"single", "double", "rounded", "heavy", "dashed"} {
		if got := Style(i).String(); got != name {
			t.Errorf("style %d is called %q, want %q", i, got, name)
		}
	}
	if new := mustBox(t, d, 30, 0, 3, 3, ""); new.Style != Single {
		t.Errorf("a new box has style %v, want single", new.Style)
	}
}

func TestMidpoints(t *testing.T) {
	d := New(40, 14)
	box := mustBox(t, d, 2, 1, 11, 5, "")
	tiny := mustBox(t, d, 16, 1, 2, 2, "")
	bent := mustLine(t, d, Point{0, 12}, Point{6, 12}, Point{6, 10})
	short := mustLine(t, d, Point{20, 12}, Point{21, 12})
	behind := mustLine(t, d, Point{0, 3}, Point{20, 3}) // passes behind box
	text := mustText(t, d, 30, 12, "note")
	early := mustBox(t, d, 22, 0, 8, 6, "")
	late := mustBox(t, d, 24, 2, 12, 8, "")                             // hides the middle of two of early's sides
	under := mustBox(t, d, 26, 4, 4, 3, "")                             // wholly inside late: shows
	buried := mustLine(t, d, Point{25, 8}, Point{34, 8}, Point{34, 13}) // its first part is all behind late
	mustBox(t, d, 35, 10, 5, 4, "")
	edgeOnly := mustLine(t, d, Point{39, 11}, Point{37, 11}, Point{37, 9}) // in from that box's border, then out through its top

	tests := []struct {
		name  string
		shape Shape
		want  []Point
	}{
		{"box: top, right, bottom, left", box, []Point{{7, 1}, {12, 3}, {7, 5}, {2, 3}}},
		{"2 by 2 box: its corners serve", tiny, []Point{{16, 1}, {17, 1}, {16, 2}}},
		{"bent line: one for each part", bent, []Point{{3, 12}, {6, 11}}},
		{"line of two cells", short, []Point{{20, 12}}},
		{"line with its middle behind a box", behind, []Point{{13, 3}}},
		{"text", text, nil},
		{"box with two sides partly hidden", early, []Point{{25, 0}, {29, 1}, {23, 5}, {22, 2}}},
		{"line with a part that only shows on a box's border", edgeOnly, []Point{{39, 11}, {37, 9}}},
		{"box inside another", under, []Point{{27, 4}, {29, 5}, {27, 6}, {26, 5}}},
		{"line with one part wholly hidden", buried, []Point{{34, 10}}},
	}
	for _, tt := range tests {
		if got := d.Midpoints(tt.shape); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
	_ = late
}

// Every way light and heavy lines can meet in a cell has a character of its
// own, and without heavy lines the characters are the plain ones.
func TestGlyphTableIsComplete(t *testing.T) {
	light := [16]rune{' ', '│', '─', '└', '│', '│', '┌', '├', '─', '┘', '─', '┴', '┐', '┤', '┬', '┼'}
	seen := map[rune][2]Dir{}
	for mask := Dir(0); mask < 16; mask++ {
		if got := (Cell{Mask: mask}).Rune(); got != light[mask] {
			t.Errorf("light lines going %04b are drawn %q, want %q", mask, got, light[mask])
		}
		arms := 0
		for d := North; d <= West; d <<= 1 {
			if mask&d != 0 {
				arms++
			}
		}
		for heavy := Dir(0); heavy < 16; heavy++ {
			ch := (Cell{Mask: mask, Heavy: heavy}).Rune()
			if ch == 0 {
				t.Errorf("no character for lines going %04b with %04b heavy", mask, heavy)
			}
			if heavy&^mask != 0 {
				// Heavy where there is no line means nothing.
				if want := (Cell{Mask: mask, Heavy: heavy & mask}).Rune(); ch != want {
					t.Errorf("lines going %04b with %04b heavy are drawn %q, want %q", mask, heavy, ch, want)
				}
				continue
			}
			if arms < 2 {
				continue // a line end is a plain stroke whichever way it points
			}
			if prev, dup := seen[ch]; dup {
				t.Errorf("%q is used both for %04b/%04b and for %04b/%04b", ch, prev[0], prev[1], mask, heavy)
			}
			seen[ch] = [2]Dir{mask, heavy}
		}
	}
	if len(seen) != 8+16+32+16 {
		t.Errorf("%d different joins, want %d", len(seen), 8+16+32+16)
	}
}
