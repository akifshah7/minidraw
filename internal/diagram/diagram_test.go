package diagram

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
)

// picture strips the newline after the opening backquote, so expected
// rasters can be written starting on their own line.
func picture(s string) string { return strings.TrimPrefix(s, "\n") }

func render(t *testing.T, w, h int, build func(d *Document)) string {
	t.Helper()
	d := New(w, h)
	build(d)
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	return r.Text()
}

func mustBox(t *testing.T, d *Document, x, y, w, h int, label string) *Box {
	t.Helper()
	b, err := d.AddBox(Rect{x, y, w, h})
	if err != nil {
		t.Fatalf("AddBox(%d,%d %dx%d): %v", x, y, w, h, err)
	}
	b.Label = label
	return b
}

func mustLine(t *testing.T, d *Document, pts ...Point) *Line {
	t.Helper()
	l, err := d.AddLine(pts...)
	if err != nil {
		t.Fatalf("AddLine(%v): %v", pts, err)
	}
	return l
}

func mustText(t *testing.T, d *Document, x, y int, s string) *Text {
	t.Helper()
	tx, err := d.AddText(Point{x, y}, s)
	if err != nil {
		t.Fatalf("AddText(%d,%d %q): %v", x, y, s, err)
	}
	return tx
}

func TestRasterJoinsLines(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		build func(d *Document)
		want  string
	}{
		{"labelled box", 12, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 12, 5, "API")
		}, `
┌──────────┐
│          │
│   API    │
│          │
└──────────┘
`},
		{"smallest box", 2, 2, func(d *Document) {
			mustBox(t, d, 0, 0, 2, 2, "hidden")
		}, `
┌┐
└┘
`},
		{"crossing lines", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 4})
		}, `
   │
   │
───│───
   │
   │
`},
		{"lines ending on a line from both sides", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 2})
			mustLine(t, d, Point{3, 4}, Point{3, 2})
		}, `
   │
   │
───┼───
   │
   │
`},
		{"a line ending where two others cross", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 4})
			mustLine(t, d, Point{3, 2}, Point{6, 2})
		}, `
   │
   │
───┼───
   │
   │
`},
		{"two lines that turn in one cell", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{3, 2}, Point{3, 0})
			mustLine(t, d, Point{6, 2}, Point{3, 2}, Point{3, 4})
		}, `
   │
   │
───┼───
   │
   │
`},
		{"a line that turns onto another", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 2}, Point{6, 2})
		}, `
   │
   │
───┴───


`},
		{"a line that crosses itself", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2}, Point{6, 4}, Point{3, 4}, Point{3, 0})
		}, `
   │
   │
───│──┐
   │  │
   └──┘
`},
		{"a junction next to a crossing", 9, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{8, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 4})
			mustLine(t, d, Point{4, 2}, Point{4, 4})
			mustLine(t, d, Point{5, 0}, Point{5, 2})
			mustLine(t, d, Point{6, 0}, Point{6, 4})
		}, `
   │ ││
   │ ││
───│┬┴│──
   ││ │
   ││ │
`},
		{"lines crossing where a third runs along", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{1, 2}, Point{5, 2})
			mustLine(t, d, Point{3, 0}, Point{3, 4})
		}, `
   │
   │
───│───
   │
   │
`},
		{"a line across the border of a container", 9, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 7, 5, "")
			mustBox(t, d, 2, 1, 3, 3, "")
			mustLine(t, d, Point{4, 2}, Point{8, 2})
		}, `
┌─────┐
│ ┌─┐ │
│ │ ├─┼──
│ └─┘ │
└─────┘
`},
		{"line ending on a line", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustLine(t, d, Point{3, 2}, Point{3, 4})
			mustLine(t, d, Point{5, 0}, Point{5, 2})
			mustLine(t, d, Point{0, 0}, Point{0, 4})
			mustLine(t, d, Point{6, 4}, Point{6, 0})
		}, `
│    ││
│    ││
├──┬─┴┤
│  │  │
│  │  │
`},
		{"bent line, all four corners", 5, 3, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{0, 0}, Point{4, 0}, Point{4, 2}, Point{1, 2})
		}, `
┌───┐
│   │
│───┘
`},
		{"two lines meeting end to end make a corner", 5, 3, func(d *Document) {
			mustLine(t, d, Point{0, 0}, Point{4, 0})
			mustLine(t, d, Point{4, 2}, Point{4, 0})
		}, `
────┐
    │
    │
`},
		{"line between box edges", 16, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 5, 3, "a")
			mustBox(t, d, 11, 0, 5, 3, "b")
			mustLine(t, d, Point{4, 1}, Point{11, 1})
		}, `
┌───┐      ┌───┐
│ a ├──────┤ b │
└───┘      └───┘
`},
		{"line leaving a box corner and edge", 9, 6, func(d *Document) {
			mustBox(t, d, 0, 0, 5, 3, "")
			mustLine(t, d, Point{2, 2}, Point{2, 5})
			mustLine(t, d, Point{4, 2}, Point{8, 2})
			mustLine(t, d, Point{4, 0}, Point{8, 0})
		}, `
┌───┬────
│   │
└─┬─┴────
  │
  │
  │
`},
		{"boxes sharing an edge", 7, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 4, 3, "")
			mustBox(t, d, 3, 0, 4, 3, "")
		}, `
┌──┬──┐
│  │  │
└──┴──┘
`},
		{"boxes side by side stay apart", 6, 2, func(d *Document) {
			mustBox(t, d, 0, 0, 3, 2, "")
			mustBox(t, d, 3, 0, 3, 2, "")
		}, `
┌─┐┌─┐
└─┘└─┘
`},
		{"text sits on top of a line", 10, 2, func(d *Document) {
			mustText(t, d, 3, 0, " hi \nyo")
			mustLine(t, d, Point{0, 0}, Point{9, 0})
		}, `
─── hi ───
   yo
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.w, tt.h, tt.build)
			if want := picture(tt.want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestLabelLayout(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		label string
		want  string
		caret Point
	}{
		{"centred with the spare cell on the right", 8, 3, "abc", `
┌──────┐
│ abc  │
└──────┘
`, Point{5, 1}},
		{"two lines centred separately", 10, 5, "Auth\nv2", `
┌────────┐
│  Auth  │
│   v2   │
│        │
└────────┘
`, Point{6, 2}},
		{"too wide is cut with an ellipsis", 7, 3, "abcdefgh", `
┌─────┐
│abcd…│
└─────┘
`, Point{5, 1}},
		{"exactly fits", 7, 3, "abcde", `
┌─────┐
│abcde│
└─────┘
`, Point{5, 1}},
		{"too many lines shows the first ones and marks the cut", 5, 4, "a\nb\nc", `
┌───┐
│ a │
│ b…│
└───┘
`, Point{3, 2}},
		{"long line wraps at the spaces, each row centred", 12, 5, "one two three four", `
┌──────────┐
│ one two  │
│three four│
│          │
└──────────┘
`, Point{10, 2}},
		{"wrapped and typed line breaks together", 9, 6, "ab cd ef\nx", `
┌───────┐
│ ab cd │
│  ef   │
│   x   │
│       │
└───────┘
`, Point{5, 3}},
		{"word wider than the box is broken", 6, 5, "abcdefghij", `
┌────┐
│abcd│
│efgh│
│ ij │
└────┘
`, Point{4, 3}},
		{"wrapped rows that do not fit are cut", 8, 4, "one two three four", `
┌──────┐
│ one  │
│ two… │
└──────┘
`, Point{6, 2}},
		{"the mark takes the last cell of a full row", 8, 3, "abc de fgh", `
┌──────┐
│abc d…│
└──────┘
`, Point{5, 1}},
		{"one cell of interior", 3, 3, "long", `
┌─┐
│…│
└─┘
`, Point{1, 1}},
		{"no label", 6, 4, "", `
┌────┐
│    │
│    │
└────┘
`, Point{3, 1}},
		{"new line started", 8, 5, "ab\n", `
┌──────┐
│  ab  │
│      │
│      │
└──────┘
`, Point{4, 2}},
		{"no interior", 2, 3, "x", `
┌┐
││
└┘
`, Point{0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var box *Box
			got := render(t, tt.w, tt.h, func(d *Document) {
				box = mustBox(t, d, 0, 0, tt.w, tt.h, tt.label)
			})
			if want := picture(tt.want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if c := box.LabelLayout(0, 0).Cell(len([]rune(tt.label))); c != tt.caret {
				t.Errorf("cell after the last character = %v, want %v", c, tt.caret)
			}
			if box.Label != tt.label {
				t.Errorf("layout changed the label to %q", box.Label)
			}
		})
	}
}

func TestAddRejectsBadShapes(t *testing.T) {
	d := New(20, 10)
	boxes := []struct {
		r    Rect
		want error
	}{
		{Rect{0, 0, 2, 2}, nil},
		{Rect{18, 8, 2, 2}, nil},
		{Rect{0, 0, 1, 5}, ErrBoxSize},
		{Rect{0, 0, 5, 1}, ErrBoxSize},
		{Rect{0, 0, 0, 0}, ErrBoxSize},
		{Rect{19, 0, 2, 2}, ErrOutside},
		{Rect{0, 9, 2, 2}, ErrOutside},
		{Rect{-1, 0, 3, 3}, ErrOutside},
	}
	for _, tt := range boxes {
		if _, err := d.AddBox(tt.r); !errors.Is(err, tt.want) {
			t.Errorf("AddBox(%v) = %v, want %v", tt.r, err, tt.want)
		}
	}

	lines := []struct {
		pts  []Point
		want error
	}{
		{[]Point{{0, 0}, {19, 0}}, nil},
		{[]Point{{0, 0}, {0, 9}, {5, 9}}, nil},
		{[]Point{{0, 0}}, ErrLineShape},
		{nil, ErrLineShape},
		{[]Point{{3, 3}, {3, 3}}, ErrLineShape},
		{[]Point{{0, 0}, {4, 4}}, ErrLineShape},
		{[]Point{{0, 0}, {4, 0}, {4, 0}}, ErrLineShape},
		{[]Point{{0, 0}, {20, 0}}, ErrOutside},
		{[]Point{{0, -1}, {0, 5}}, ErrOutside},
	}
	for _, tt := range lines {
		if _, err := d.AddLine(tt.pts...); !errors.Is(err, tt.want) {
			t.Errorf("AddLine(%v) = %v, want %v", tt.pts, err, tt.want)
		}
	}

	texts := []struct {
		at      Point
		content string
		ok      bool
		want    error // checked when set
	}{
		{Point{0, 0}, "hello", true, nil},
		{Point{15, 9}, "hello", true, nil},
		{Point{0, 8}, "a\nb", true, nil},
		{Point{16, 0}, "hello", false, ErrOutside},
		{Point{0, 9}, "a\nb", false, ErrOutside},
		{Point{0, 0}, "", false, ErrEmptyText},
		{Point{0, 0}, " \n ", false, ErrEmptyText},
		{Point{0, 0}, "tab\there", false, nil},
		{Point{0, 0}, "漢字", false, nil},
	}
	for _, tt := range texts {
		_, err := d.AddText(tt.at, tt.content)
		if (err == nil) != tt.ok || (tt.want != nil && !errors.Is(err, tt.want)) {
			t.Errorf("AddText(%v, %q) = %v, want ok=%v %v", tt.at, tt.content, err, tt.ok, tt.want)
		}
	}

	if got := len(d.Shapes()); got != 7 {
		t.Errorf("document has %d shapes, want only the 7 valid ones", got)
	}
}

func TestIDsAreUniqueAndNotReused(t *testing.T) {
	d := New(20, 10)
	a := mustBox(t, d, 0, 0, 3, 3, "")
	b := mustLine(t, d, Point{0, 0}, Point{5, 0})
	if a.ID() == 0 || a.ID() == b.ID() {
		t.Fatalf("IDs %d and %d should be distinct and non-zero", a.ID(), b.ID())
	}
	if !d.Remove(b.ID()) {
		t.Fatal("Remove of an existing shape reported false")
	}
	if d.Remove(b.ID()) {
		t.Error("Remove of a shape already removed reported true")
	}
	c := mustText(t, d, 0, 0, "x")
	if c.ID() == b.ID() || c.ID() == a.ID() {
		t.Errorf("new shape reused ID %d", c.ID())
	}
	if len(d.Shapes()) != 2 || d.Shapes()[0] != Shape(a) || d.Shapes()[1] != Shape(c) {
		t.Errorf("shapes after removal = %v, want the box then the text", d.Shapes())
	}
}

func TestContainsAndTopAt(t *testing.T) {
	d := New(30, 10)
	box := mustBox(t, d, 2, 1, 10, 5, "")
	line := mustLine(t, d, Point{0, 8}, Point{6, 8}, Point{6, 6})
	text := mustText(t, d, 4, 3, "ab\nc")
	any := func(Shape) bool { return true }

	tests := []struct {
		p    Point
		want Shape
	}{
		{Point{2, 1}, box},   // corner
		{Point{11, 5}, box},  // opposite corner
		{Point{7, 2}, box},   // interior
		{Point{12, 3}, nil},  // just right of the box
		{Point{4, 3}, text},  // text wins inside the box, being on top
		{Point{5, 3}, text},  // last character of the first line
		{Point{6, 3}, box},   // just past it
		{Point{4, 4}, text},  // second line
		{Point{5, 4}, box},   // the second line is shorter
		{Point{3, 8}, line},  // on the horizontal part
		{Point{6, 7}, line},  // on the vertical part
		{Point{6, 8}, line},  // the bend
		{Point{5, 7}, nil},   // inside the bend's bounding box but not on it
		{Point{20, 9}, nil},  // empty canvas
		{Point{-1, -1}, nil}, // off the canvas
	}
	for _, tt := range tests {
		got := d.TopAt(tt.p, any)
		if tt.want == nil && got != nil || tt.want != nil && got != tt.want {
			t.Errorf("TopAt(%v) = %#v, want %#v", tt.p, got, tt.want)
		}
	}

	onlyBoxes := func(s Shape) bool { _, ok := s.(*Box); return ok }
	if got := d.TopAt(Point{4, 3}, onlyBoxes); got != Shape(box) {
		t.Errorf("TopAt with a box filter = %#v, want the box under the text", got)
	}

	if got, want := line.Bounds(), (Rect{0, 6, 7, 3}); got != want {
		t.Errorf("line bounds = %v, want %v", got, want)
	}
	if got, want := text.Bounds(), (Rect{4, 3, 2, 2}); got != want {
		t.Errorf("text bounds = %v, want %v", got, want)
	}
	if got, want := text.Caret(), (Point{5, 4}); got != want {
		t.Errorf("text caret = %v, want %v", got, want)
	}
}

func TestCellRune(t *testing.T) {
	for _, r := range "aZ0 ~éßλЖ→─│┼…·░€" {
		if !CellRune(r) {
			t.Errorf("CellRune(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{'\n', '\t', 0, 0x1b, 0x7f, '漢', 'か', '한', 'Ａ', '😀', '⚡', 0x0301 /* combining acute */, 0x200b /* zero width space */, 0xfffe} {
		if CellRune(r) {
			t.Errorf("CellRune(%q) = true, want false", r)
		}
	}
}

// A raster of part of the canvas must show exactly what that part of a
// raster of the whole canvas shows, wherever the window is cut.
func TestRasterWindowMatchesWholeCanvas(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	const w, h = 40, 20
	for round := 0; round < 200; round++ {
		d := New(w, h)
		for i := 0; i < 8; i++ {
			a := Point{rng.Intn(w), rng.Intn(h)}
			b := Point{rng.Intn(w), rng.Intn(h)}
			switch rng.Intn(3) {
			case 0:
				if box, err := d.AddBox(RectFromCorners(a, b)); err == nil {
					box.Label = "label\ntwo"
				}
			case 1:
				d.AddLine(a, Point{b.X, a.Y}, b)
			case 2:
				d.AddText(a, "some text\nmore")
			}
		}
		whole := NewRaster(d.Bounds())
		whole.DrawAll(d)

		win := Rect{rng.Intn(w+10) - 5, rng.Intn(h+10) - 5, rng.Intn(w), rng.Intn(h)}
		part := NewRaster(win)
		part.DrawAll(d)
		for y := win.Y; y <= win.Bottom(); y++ {
			for x := win.X; x <= win.Right(); x++ {
				p := Point{x, y}
				if got, want := part.At(p), whole.At(p); got != want {
					t.Fatalf("round %d: window %v at %v = %+v, whole canvas has %+v", round, win, p, got, want)
				}
			}
		}
		// Outside its window a raster holds nothing.
		if c := part.At(Point{win.X - 1, win.Y}); c != (Cell{}) {
			t.Fatalf("round %d: cell left of window %v = %+v, want empty", round, win, c)
		}
	}
}
