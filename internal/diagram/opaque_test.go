package diagram

import (
	"reflect"
	"testing"
)

func TestBoxesHideWhatIsBehindThem(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		build func(d *Document)
		want  string
	}{
		{"line across a box stops at both edges", 17, 3, func(d *Document) {
			mustBox(t, d, 4, 0, 9, 3, "api")
			mustLine(t, d, Point{0, 1}, Point{16, 1})
		}, `
    ┌───────┐
────┤  api  ├────
    └───────┘
`},
		{"the same when the line was there first", 17, 3, func(d *Document) {
			mustLine(t, d, Point{0, 1}, Point{16, 1})
			mustBox(t, d, 4, 0, 9, 3, "api")
		}, `
    ┌───────┐
────┤  api  ├────
    └───────┘
`},
		{"line between two boxes passes behind a third", 19, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 3, 3, "")
			mustBox(t, d, 8, 0, 3, 3, "")
			mustBox(t, d, 16, 0, 3, 3, "")
			mustLine(t, d, Point{2, 1}, Point{16, 1})
		}, `
┌─┐     ┌─┐     ┌─┐
│ ├─────┤ ├─────┤ │
└─┘     └─┘     └─┘
`},
		{"line down across a box", 7, 5, func(d *Document) {
			mustBox(t, d, 2, 1, 5, 3, "")
			mustLine(t, d, Point{4, 0}, Point{4, 4})
		}, `
    │
  ┌─┴─┐
  │   │
  └─┬─┘
    │
`},
		{"bent line passing through a box", 9, 5, func(d *Document) {
			mustBox(t, d, 2, 1, 5, 3, "x")
			mustLine(t, d, Point{0, 2}, Point{4, 2}, Point{4, 4})
		}, `

  ┌───┐
──┤ x │
  └─┬─┘
    │
`},
		{"line from outside that ends inside a box stops at the edge", 13, 3, func(d *Document) {
			mustBox(t, d, 4, 0, 9, 3, "")
			mustLine(t, d, Point{0, 1}, Point{8, 1})
		}, `
    ┌───────┐
────┤       │
    └───────┘
`},
		{"line from one edge out through the other shows only outside", 9, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 5, 3, "")
			mustLine(t, d, Point{0, 1}, Point{8, 1})
		}, `
┌───┐
│   ├────
└───┘
`},
		{"line along a box edge is not hidden", 9, 3, func(d *Document) {
			mustBox(t, d, 2, 0, 5, 3, "")
			mustLine(t, d, Point{0, 2}, Point{8, 2})
		}, `
  ┌───┐
  │   │
──┴───┴──
`},
		{"divider from edge to edge inside a box shows", 7, 5, func(d *Document) {
			mustLine(t, d, Point{0, 2}, Point{6, 2})
			mustBox(t, d, 0, 0, 7, 5, "")
		}, `
┌─────┐
│     │
├─────┤
│     │
└─────┘
`},
		{"line that stays inside a box shows", 9, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 9, 5, "")
			mustLine(t, d, Point{2, 1}, Point{6, 1}, Point{6, 3})
		}, `
┌───────┐
│ ────┐ │
│     │ │
│     │ │
└───────┘
`},
		{"container drawn around boxes and their lines", 25, 7, func(d *Document) {
			mustBox(t, d, 2, 2, 5, 3, "a")
			mustBox(t, d, 14, 2, 5, 3, "b")
			mustLine(t, d, Point{6, 3}, Point{14, 3})  // between the two inside
			mustLine(t, d, Point{18, 3}, Point{24, 3}) // from b to outside
			mustBox(t, d, 0, 0, 21, 7, "")             // the container, last
		}, `
┌───────────────────┐
│                   │
│ ┌───┐       ┌───┐ │
│ │ a ├───────┤ b ├─┼────
│ └───┘       └───┘ │
│                   │
└───────────────────┘
`},
		{"line with no business inside a container passes behind it", 13, 5, func(d *Document) {
			mustBox(t, d, 2, 0, 9, 5, "")
			mustBox(t, d, 5, 1, 3, 3, "")
			mustLine(t, d, Point{0, 2}, Point{12, 2})
		}, `
  ┌───────┐
  │  ┌─┐  │
──┤  │ │  ├──
  │  └─┘  │
  └───────┘
`},
		{"line into a container that ends on nothing in there stops at its wall", 11, 5, func(d *Document) {
			mustBox(t, d, 2, 0, 9, 5, "")
			mustBox(t, d, 5, 1, 3, 3, "")
			mustLine(t, d, Point{0, 3}, Point{4, 3})
		}, `
  ┌───────┐
  │  ┌─┐  │
  │  │ │  │
──┤  └─┘  │
  └───────┘
`},
		{"line from a box lying over another's edge shows", 14, 5, func(d *Document) {
			mustBox(t, d, 2, 0, 9, 5, "")
			mustBox(t, d, 8, 1, 6, 3, "")
			mustLine(t, d, Point{8, 2}, Point{0, 2})
		}, `
  ┌───────┐
  │     ┌─┴──┐
──┼─────┤    │
  │     └─┬──┘
  └───────┘
`},
		{"line inside a container passes behind a box in its way", 15, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 15, 5, "")
			mustBox(t, d, 5, 1, 5, 3, "x")
			mustLine(t, d, Point{2, 2}, Point{12, 2})
		}, `
┌─────────────┐
│    ┌───┐    │
│ ───┤ x ├─── │
│    └───┘    │
└─────────────┘
`},
		{"later box covers the corner of an earlier one", 9, 6, func(d *Document) {
			mustBox(t, d, 0, 0, 6, 4, "")
			mustBox(t, d, 3, 2, 6, 4, "")
		}, `
┌────┐
│    │
│  ┌─┴──┐
└──┤    │
   │    │
   └────┘
`},
		{"and the other way round", 9, 6, func(d *Document) {
			mustBox(t, d, 3, 2, 6, 4, "")
			mustBox(t, d, 0, 0, 6, 4, "")
		}, `
┌────┐
│    │
│    ├──┐
└──┬─┘  │
   │    │
   └────┘
`},
		{"later box covers an earlier label", 12, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 12, 3, "abcdefghij")
			mustBox(t, d, 5, 0, 7, 3, "")
		}, `
┌────┬─────┐
│abcd│     │
└────┴─────┘
`},
		{"text shows on a box drawn over it", 8, 3, func(d *Document) {
			mustText(t, d, 2, 1, "hi")
			mustBox(t, d, 0, 0, 8, 3, "")
		}, `
┌──────┐
│ hi   │
└──────┘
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

func TestSnapEnds(t *testing.T) {
	box := &Box{Rect: Rect{10, 5, 6, 4}} // columns 10 to 15, rows 5 to 8
	left := &Box{Rect: Rect{0, 0, 4, 3}}
	right := &Box{Rect: Rect{4, 0, 4, 3}} // touching left
	boxes := []*Box{box, left, right}

	tests := []struct {
		name     string
		in, want []Point
	}{
		{"end one short of the left edge", []Point{{2, 6}, {9, 6}}, []Point{{2, 6}, {10, 6}}},
		{"end one short of the right edge", []Point{{20, 7}, {16, 7}}, []Point{{20, 7}, {15, 7}}},
		{"end one short of the top edge", []Point{{12, 3}, {12, 4}}, []Point{{12, 3}, {12, 5}}},
		{"end one short of the bottom edge", []Point{{12, 12}, {12, 9}}, []Point{{12, 12}, {12, 8}}},
		{"start one short, line heading away", []Point{{9, 6}, {2, 6}}, []Point{{10, 6}, {2, 6}}},
		{"both ends, between two boxes", []Point{{6, 3}, {6, 6}, {9, 6}}, []Point{{6, 2}, {6, 6}, {10, 6}}},
		{"end of a bent line", []Point{{2, 2}, {12, 2}, {12, 4}}, []Point{{2, 2}, {12, 2}, {12, 5}}},
		{"end heading at a corner", []Point{{2, 5}, {9, 5}}, []Point{{2, 5}, {10, 5}}},
		{"end one short from the inside", []Point{{12, 6}, {14, 6}}, []Point{{12, 6}, {15, 6}}},
		{"both ends one short from the inside", []Point{{11, 6}, {14, 6}}, []Point{{10, 6}, {15, 6}}},
		{"two cells short", []Point{{2, 6}, {8, 6}}, []Point{{2, 6}, {8, 6}}},
		{"already on the edge", []Point{{2, 6}, {10, 6}}, []Point{{2, 6}, {10, 6}}},
		{"running alongside the edge", []Point{{9, 0}, {9, 6}}, []Point{{9, 0}, {9, 6}}},
		{"on one box's edge, next to another's", []Point{{2, 1}, {3, 1}}, []Point{{2, 1}, {3, 1}}},
		{"a single point", []Point{{9, 6}}, []Point{{9, 6}}},
	}
	for _, tt := range tests {
		in := append([]Point(nil), tt.in...)
		got := SnapEnds(in, boxes)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: SnapEnds(%v) = %v, want %v", tt.name, tt.in, got, tt.want)
		}
		if !reflect.DeepEqual(in, tt.in) {
			t.Errorf("%s: SnapEnds changed its argument to %v", tt.name, in)
		}
		if again := SnapEnds(got, boxes); !reflect.DeepEqual(again, got) {
			t.Errorf("%s: snapping twice moved the line again, to %v", tt.name, again)
		}
	}
	if got := SnapEnds(nil, boxes); len(got) != 0 {
		t.Errorf("SnapEnds(nil) = %v", got)
	}
}

// A snapped end is drawn as a tee in the edge it was pulled onto.
func TestSnappedLinesJoinTheEdge(t *testing.T) {
	d := New(17, 9)
	mustBox(t, d, 6, 3, 5, 3, "")
	for _, pts := range [][]Point{
		{{0, 4}, {5, 4}},   // from the left
		{{16, 4}, {11, 4}}, // from the right
		{{8, 0}, {8, 2}},   // from above
		{{8, 8}, {8, 6}},   // from below
		{{0, 0}, {3, 0}},   // nowhere near
	} {
		mustLine(t, d, pts...)
	}

	gap := `
────    │
        │
        │
      ┌───┐
──────│   │──────
      └───┘
        │
        │
        │
`
	r := NewRaster(d.Bounds())
	r.DrawAll(d)
	if got, want := r.Text(), picture(gap); got != want {
		t.Fatalf("before snapping:\n%s\nwant:\n%s", got, want)
	}

	d.SnapLines()
	joined := `
────    │
        │
        │
      ┌─┴─┐
──────┤   ├──────
      └─┬─┘
        │
        │
        │
`
	r = NewRaster(d.Bounds())
	r.DrawAll(d)
	if got, want := r.Text(), picture(joined); got != want {
		t.Errorf("after snapping:\n%s\nwant:\n%s", got, want)
	}
}

func TestBoxAtPicksTheBoxOnTop(t *testing.T) {
	d := New(30, 12)
	inner := mustBox(t, d, 2, 2, 5, 3, "")
	container := mustBox(t, d, 0, 0, 12, 8, "") // drawn later, but the inner box shows on it
	early := mustBox(t, d, 14, 0, 8, 6, "")
	late := mustBox(t, d, 18, 3, 8, 6, "") // overlaps the corner of early and covers it

	tests := []struct {
		p    Point
		want *Box
	}{
		{Point{4, 3}, inner},     // inside the inner box
		{Point{2, 2}, inner},     // on its corner
		{Point{8, 3}, container}, // beside it, still in the container
		{Point{0, 0}, container}, // the container's corner
		{Point{15, 1}, early},    // only in the earlier box
		{Point{20, 4}, late},     // where the two overlap
		{Point{18, 3}, late},     // the later box's corner, inside the earlier one
		{Point{24, 7}, late},     // only in the later box
		{Point{12, 3}, nil},      // between boxes
		{Point{29, 11}, nil},     // empty canvas
	}
	for _, tt := range tests {
		if got := d.BoxAt(tt.p); got != tt.want {
			t.Errorf("BoxAt(%v) = %+v, want %+v", tt.p, got, tt.want)
		}
	}
}
