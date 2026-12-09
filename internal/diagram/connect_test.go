package diagram

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// joined draws two boxes side by side with a line from the one to the
// other, attached at both ends and with an arrow head at the db end:
//
//	┌─────────┐       ┌─────────┐
//	│         │       │         │
//	│   api   ├──────►│   db    │
//	│         │       │         │
//	└─────────┘       └─────────┘
func joined(t *testing.T, d *Document) (api, db *Box, line *Line) {
	t.Helper()
	api = mustBox(t, d, 2, 1, 11, 5, "api")
	db = mustBox(t, d, 20, 1, 11, 5, "db")
	line = mustLine(t, d, Point{12, 3}, Point{20, 3})
	line.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	return api, db, line
}

// wantDrawn compares the whole canvas with a picture.
func wantDrawn(t *testing.T, d *Document, want string) {
	t.Helper()
	if got := trimRows(draw(d)); got != trimRows(picture(want)) {
		t.Errorf("drawn:\n%s\nwant:\n%s", got, trimRows(picture(want)))
	}
}

// trimRows drops the blank rows at the end of a picture.
func trimRows(s string) string {
	for len(s) > 1 && s[len(s)-2:] == "\n\n" {
		s = s[:len(s)-1]
	}
	return s
}

// checkAttached reports what is wrong with the lines of d, if anything: a
// line that is not a line on the canvas, or an attached end that is not on
// its box where it says, or that the line does not leave straight.
func checkAttached(d *Document) error {
	for _, s := range d.Shapes() {
		l, ok := s.(*Line)
		if !ok {
			continue
		}
		if err := d.checkLine(l.Points); err != nil {
			return fmt.Errorf("line %d %v: %v", l.id, l.Points, err)
		}
		for e, end := range l.Ends {
			if end.Attach.Box == 0 {
				continue
			}
			b := d.Box(end.Attach.Box)
			if b == nil {
				return fmt.Errorf("line %d: end %d is attached to box %d, which is gone", l.id, e, end.Attach.Box)
			}
			at, next := l.end(e)
			if want := end.Attach.Cell(b); at != want {
				return fmt.Errorf("line %d %v: end %d is on %v, its place on box %+v is %v", l.id, l.Points, e, at, b.Rect, want)
			}
			if !b.OnEdge(at) {
				return fmt.Errorf("line %d %v: end %d is not on the border of box %+v", l.id, l.Points, e, b.Rect)
			}
			if got := dirOf(at, next); got != end.Attach.Out() {
				return fmt.Errorf("line %d %v: end %d leaves box %+v heading %d, want %d", l.id, l.Points, e, b.Rect, got, end.Attach.Out())
			}
		}
	}
	return nil
}

func TestAttachLines(t *testing.T) {
	type want struct {
		box    string // label of the box the end is attached to, "" if free
		side   Dir
		inside bool
		offset int
	}
	free := want{}
	tests := []struct {
		name   string
		pts    []Point
		ends   [2]want
		points []Point // the line afterwards, if it is cut
	}{
		{"onto the left side", []Point{{0, 3}, {4, 3}}, [2]want{free, {"a", West, false, 2}}, nil},
		{"from the right side", []Point{{14, 2}, {18, 2}}, [2]want{{"a", East, false, 1}, free}, nil},
		{"down onto the top", []Point{{7, 0}, {7, 1}}, [2]want{free, {"a", North, false, 3}}, nil},
		{"up onto the bottom", []Point{{9, 8}, {9, 5}}, [2]want{free, {"a", South, false, 5}}, nil},
		{"with a corner", []Point{{0, 0}, {6, 0}, {6, 1}}, [2]want{free, {"a", North, false, 2}}, nil},
		{"onto a corner of the box", []Point{{0, 1}, {4, 1}}, [2]want{free, {"a", West, false, 0}}, nil},
		{"one cell short", []Point{{0, 3}, {3, 3}}, [2]want{free, free}, nil},
		{"along the top", []Point{{0, 1}, {8, 1}}, [2]want{free, free}, nil},
		{"along the side to its corner", []Point{{4, 8}, {4, 5}}, [2]want{free, {"a", South, false, 0}}, nil},
		{"up the side from below, ending on it", []Point{{4, 8}, {4, 3}}, [2]want{free, free}, nil},
		{"right through", []Point{{0, 3}, {18, 3}}, [2]want{free, free}, nil},
		{"into the box", []Point{{0, 3}, {8, 3}}, [2]want{free, {"a", West, false, 2}}, []Point{{0, 3}, {4, 3}}},
		{"out of the box", []Point{{8, 3}, {18, 3}}, [2]want{{"a", East, false, 2}, free}, []Point{{14, 3}, {18, 3}}},
		{"into the box round a corner", []Point{{0, 0}, {8, 0}, {8, 3}}, [2]want{free, {"a", North, false, 4}}, []Point{{0, 0}, {8, 0}, {8, 1}}},
		{"in at one side and on to the far one", []Point{{0, 3}, {14, 3}}, [2]want{free, {"a", West, false, 2}}, []Point{{0, 3}, {4, 3}}},
		{"a divider", []Point{{4, 2}, {14, 2}}, [2]want{{"a", West, true, 1}, {"a", East, true, 1}}, nil},
		{"from a side into the middle", []Point{{4, 3}, {9, 3}}, [2]want{{"a", West, true, 2}, free}, nil},
		{"inside and touching nothing", []Point{{6, 3}, {9, 3}}, [2]want{free, free}, nil},
		{"between two boxes", []Point{{14, 3}, {20, 3}}, [2]want{{"a", East, false, 2}, {"b", West, false, 1}}, nil},
		{"from the middle of one to the middle of the other", []Point{{9, 3}, {23, 3}},
			[2]want{{"a", East, false, 2}, {"b", West, false, 1}}, []Point{{14, 3}, {20, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(30, 10)
			mustBox(t, d, 4, 1, 11, 5, "a")
			mustBox(t, d, 20, 2, 6, 4, "b")
			before := draw(d)
			l := mustLine(t, d, tt.pts...)
			looked := draw(d)
			n := d.AttachLines()
			wantN := 0
			for e, w := range tt.ends {
				a := l.Ends[e].Attach
				got := want{side: a.Side, inside: a.Inside, offset: a.Offset}
				if b := d.Box(a.Box); b != nil {
					got.box = b.Label
				}
				if got != w {
					t.Errorf("end %d: %+v, want %+v", e, got, w)
				}
				if w.box != "" {
					wantN++
				}
			}
			if n != wantN {
				t.Errorf("AttachLines returned %d, want %d", n, wantN)
			}
			wantPts := tt.points
			if wantPts == nil {
				wantPts = tt.pts
			}
			if !slices.Equal(l.Points, wantPts) {
				t.Errorf("points %v, want %v", l.Points, wantPts)
			}
			if err := checkAttached(d); err != nil {
				t.Error(err)
			}
			// Attaching never changes what the drawing looks like, and a
			// second time changes nothing at all.
			if got := draw(d); got != looked {
				t.Errorf("drawing changed:\n%s\nwas:\n%s", got, looked)
			}
			ends := l.Ends
			if n := d.AttachLines(); n != 0 || l.Ends != ends {
				t.Errorf("a second AttachLines attached %d ends: %+v, was %+v", n, l.Ends, ends)
			}
			if got := JoinEnds(tt.pts, d.Boxes()); !slices.Equal(got, wantPts) && tt.name != "one cell short" {
				t.Errorf("JoinEnds: %v, want %v", got, wantPts)
			}
			d.Remove(l.ID())
			if got := draw(d); got != before {
				t.Errorf("boxes changed:\n%s", got)
			}
		})
	}
}

func TestArrowHeads(t *testing.T) {
	arrows := func(l *Line, start, end bool) { l.Ends[0].Arrow, l.Ends[1].Arrow = start, end }
	tests := []struct {
		name  string
		w, h  int
		build func(d *Document)
		want  string
	}{
		{"free ends carry the head on their last cell", 12, 6, func(d *Document) {
			arrows(mustLine(t, d, Point{1, 0}, Point{7, 0}), true, true)
			arrows(mustLine(t, d, Point{10, 0}, Point{10, 5}), true, true)
			arrows(mustLine(t, d, Point{1, 2}, Point{6, 2}, Point{6, 5}), false, true)
			arrows(mustLine(t, d, Point{1, 5}, Point{1, 4}, Point{4, 4}), true, false)
		}, `
 ◄─────►  ▲
          │
 ─────┐   │
      │   │
 ┌─── │   │
 ▼    ▼   ▼
`},
		{"an end on a box has its head before the border", 31, 7, func(d *Document) {
			_, _, line := joined(t, d)
			arrows(line, true, true)
			arrows(mustLine(t, d, Point{25, 6}, Point{25, 5}), false, true)
			arrows(mustLine(t, d, Point{7, 0}, Point{7, 1}), false, true)
		}, `
       ▼
  ┌─────────┐       ┌─────────┐
  │         │       │         │
  │   api   │◄─────►│   db    │
  │         │       │         │
  └─────────┘       └─────────┘
                         ▲
`},
		{"a divider points at the border from inside", 12, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 12, 5, "")
			arrows(mustLine(t, d, Point{0, 2}, Point{11, 2}), true, true)
		}, `
┌──────────┐
│          │
│◄────────►│
│          │
└──────────┘
`},
		{"one cell between two boxes: the head of the end shows", 16, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 7, 3, "")
			mustBox(t, d, 8, 0, 7, 3, "")
			arrows(mustLine(t, d, Point{6, 1}, Point{8, 1}), true, true)
		}, `
┌─────┐ ┌─────┐
│     │►│     │
└─────┘ └─────┘
`},
		{"no cell between two boxes: no head", 16, 3, func(d *Document) {
			mustBox(t, d, 0, 0, 7, 3, "")
			mustBox(t, d, 7, 0, 7, 3, "")
			arrows(mustLine(t, d, Point{6, 1}, Point{7, 1}), true, true)
		}, `
┌─────┐┌─────┐
│     ├┤     │
└─────┘└─────┘
`},
		{"a head takes the place of a corner and of a crossing", 12, 5, func(d *Document) {
			mustBox(t, d, 6, 2, 6, 3, "")
			arrows(mustLine(t, d, Point{0, 1}, Point{5, 1}, Point{5, 3}, Point{6, 3}), false, true)
			arrows(mustLine(t, d, Point{0, 3}, Point{3, 3}), false, true)
			mustLine(t, d, Point{3, 0}, Point{3, 4})
		}, `
   │
───│─┐
   │ │┌────┐
───► ►│    │
   │  └────┘
`},
		{"text shows on top of a head, and a box hides one", 14, 5, func(d *Document) {
			arrows(mustLine(t, d, Point{0, 0}, Point{5, 0}), false, true)
			mustText(t, d, 5, 0, "x")
			arrows(mustLine(t, d, Point{0, 3}, Point{9, 3}), false, true)
			mustBox(t, d, 7, 2, 6, 3, "")
		}, `
─────x

       ┌────┐
───────┤    │
       └────┘
`},
		{"heads beside borders of every style", 30, 5, func(d *Document) {
			for i, style := range []Style{Single, Double, Rounded, Heavy, Dashed} {
				mustBox(t, d, 6*i, 1, 5, 3, "").Style = style
				arrows(mustLine(t, d, Point{6*i + 2, 4}, Point{6*i + 2, 3}), false, true)
				if i > 0 {
					arrows(mustLine(t, d, Point{6*i - 2, 2}, Point{6 * i, 2}), false, true)
				}
			}
		}, `

┌───┐ ╔═══╗ ╭───╮ ┏━━━┓ ┌┄┄┄┐
│   ├►║   ╟►│   ├►┃   ┠►┆   ┆
└───┘ ╚═══╝ ╰───╯ ┗━━━┛ └┄┄┄┘
  ▲     ▲     ▲     ▲     ▲
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(tt.w, tt.h)
			tt.build(d)
			wantDrawn(t, d, tt.want)
		})
	}
}

// Moving a box takes the ends of its lines along and routes the lines
// again, with as few corners as will do.
func TestLinesFollowAMovedBox(t *testing.T) {
	tests := []struct {
		name   string
		dx, dy int
		want   string
	}{
		{"along the line: it gets longer", 5, 0, `

              ┌─────────┐            ┌─────────┐
              │         │            │         │
              │   api   ├───────────►│   db    │
              │         │            │         │
              └─────────┘            └─────────┘
`},
		{"and shorter", -6, 0, `

              ┌─────────┐ ┌─────────┐
              │         │ │         │
              │   api   ├►│   db    │
              │         │ │         │
              └─────────┘ └─────────┘
`},
		{"right up to the other box", -7, 0, `

              ┌─────────┐┌─────────┐
              │         ││         │
              │   api   ├┤   db    │
              │         ││         │
              └─────────┘└─────────┘
`},
		{"off the row: two corners, half way", 0, 2, `

              ┌─────────┐
              │         │
              │   api   ├───┐   ┌─────────┐
              │         │   │   │         │
              └─────────┘   └──►│   db    │
                                │         │
                                └─────────┘
`},
		{"up", 3, -1, `
                                   ┌─────────┐
              ┌─────────┐          │         │
              │         │    ┌────►│   db    │
              │   api   ├────┘     │         │
              │         │          └─────────┘
              └─────────┘
`},
		{"three cells between the boxes", -4, 3, `

              ┌─────────┐
              │         │
              │   api   ├─┐
              │         │ │ ┌─────────┐
              └─────────┘ │ │         │
                          └►│   db    │
                            │         │
                            └─────────┘
`},
		{"two cells between the boxes", -5, 3, `

              ┌─────────┐
              │         │
              │   api   ├┐
              │         ││ ┌─────────┐
              └─────────┘│ │         │
                         └►│   db    │
                           │         │
                           └─────────┘
`},
		{"one cell between the boxes", -6, 3, `

              ┌─────────┐
              │         │
              │   api   ├┐
              │         ││┌─────────┐
              └─────────┘││         │
                         ►│   db    │
                          │         │
                          └─────────┘
`},
		// Below the other box its sides no longer face each other: the
		// line goes to the bottom of the one and the top of the other,
		// where they have a column in common.
		{"below, one row between", -12, 6, `

              ┌─────────┐
              │         │
              │   api   │
              │         │
              └───────┬─┘
                      ▼
                    ┌─────────┐
                    │         │
                    │   db    │
                    │         │
                    └─────────┘
`},
		{"below, room to turn", -12, 8, `

              ┌─────────┐
              │         │
              │   api   │
              │         │
              └───────┬─┘
                      │
                      │
                      ▼
                    ┌─────────┐
                    │         │
                    │   db    │
                    │         │
                    └─────────┘
`},
		{"below and to the left", -19, 8, `

              ┌─────────┐
              │         │
              │   api   │
              │         │
              └───┬─────┘
                  │
                  │
                  ▼
             ┌─────────┐
             │         │
             │   db    │
             │         │
             └─────────┘
`},
		// Past the other box, the line is between the two again.
		{"past the other box, touching it", -29, 0, `

   ┌─────────┐┌─────────┐
   │         ││         │
   │   db    ├┤   api   │
   │         ││         │
   └─────────┘└─────────┘
`},
		{"past the other box", -32, 1, `

              ┌─────────┐
┌─────────┐   │         │
│         │◄──┤   api   │
│   db    │   │         │
│         │   └─────────┘
└─────────┘
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(52, 16)
			api, db, _ := joined(t, d)
			d.MoveShapes([]Shape{api, db}, 12, 0) // room on the left
			if dx, dy := d.MoveShapes([]Shape{db}, tt.dx, tt.dy); dx != tt.dx || dy != tt.dy {
				t.Errorf("moved %d,%d, want %d,%d", dx, dy, tt.dx, tt.dy)
			}
			if err := checkAttached(d); err != nil {
				t.Error(err)
			}
			wantDrawn(t, d, tt.want)
		})
	}
}

// joinedWithTail is joined with one more line: from the right side of the
// db box to 36,3, where it ends free.
func joinedWithTail(t *testing.T, d *Document) (api, db *Box, link, tail *Line) {
	t.Helper()
	api, db, link = joined(t, d)
	tail = mustLine(t, d, Point{30, 3}, Point{36, 3})
	if n := d.AttachLines(); n != 1 {
		t.Fatalf("AttachLines attached %d ends of the tail, want 1", n)
	}
	return api, db, link, tail
}

// attachedTo lists the labels of the boxes the two ends of l are attached
// to, "-" for a free end.
func attachedTo(d *Document, l *Line) string {
	out := ""
	for _, end := range l.Ends {
		if b := d.Box(end.Attach.Box); b != nil {
			out += b.Label + " "
		} else {
			out += "- "
		}
	}
	return out[:len(out)-1]
}

func TestWhichLinesFollowAMove(t *testing.T) {
	pts := func(xy ...int) []Point {
		var out []Point
		for i := 0; i < len(xy); i += 2 {
			out = append(out, Point{xy[i], xy[i+1]})
		}
		return out
	}
	tests := []struct {
		name       string
		pick       string // which of the shapes are moved: a api, d db, l link, t tail
		dx, dy     int
		link, tail []Point
		// what the two lines are attached to straight after the move, and
		// once AttachLines has been called
		linkOn, tailOn     string
		linkThen, tailThen string
	}{
		{"a box: its lines follow, a free end stays", "d", 0, 2,
			pts(12, 3, 16, 3, 16, 5, 20, 5), pts(30, 5, 33, 5, 33, 3, 36, 3), "api db", "db -", "", ""},
		{"both boxes: the line between them goes along as it is", "ad", 0, 2,
			pts(12, 5, 20, 5), pts(30, 5, 33, 5, 33, 3, 36, 3), "api db", "db -", "", ""},
		{"a box and its line with a free end: the line goes along whole", "dt", 0, 2,
			pts(12, 3, 16, 3, 16, 5, 20, 5), pts(30, 5, 36, 5), "api db", "db -", "", ""},
		{"a box and the line to a box that stays: the line stays on both", "dl", 0, 2,
			pts(12, 3, 16, 3, 16, 5, 20, 5), pts(30, 5, 33, 5, 33, 3, 36, 3), "api db", "db -", "", ""},
		{"everything", "adlt", 3, 2,
			pts(15, 5, 23, 5), pts(33, 5, 39, 5), "api db", "db -", "", ""},
		{"a line on its own comes off, and is attached again where it lands", "l", 0, 1,
			pts(12, 4, 20, 4), pts(30, 3, 36, 3), "- -", "db -", "api db", ""},
		{"a line moved off its boxes", "l", 0, -3,
			pts(12, 0, 20, 0), pts(30, 3, 36, 3), "- -", "db -", "- -", ""},
		{"a line moved into a box is attached where it goes in", "l", 3, 0,
			pts(15, 3, 23, 3), pts(30, 3, 36, 3), "- -", "db -", "- db", ""},
		{"a line with a free end on its own", "t", 0, 1,
			pts(12, 3, 20, 3), pts(30, 4, 36, 4), "api db", "- -", "", "db -"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(44, 12)
			api, db, link, tail := joinedWithTail(t, d)
			var shapes []Shape
			for _, c := range tt.pick {
				shapes = append(shapes, map[rune]Shape{'a': api, 'd': db, 'l': link, 't': tail}[c])
			}
			d.MoveShapes(shapes, tt.dx, tt.dy)
			if !slices.Equal(link.Points, tt.link) || !slices.Equal(tail.Points, tt.tail) {
				t.Errorf("link %v, tail %v; want %v and %v", link.Points, tail.Points, tt.link, tt.tail)
			}
			if got := attachedTo(d, link); got != tt.linkOn {
				t.Errorf("link is on %q, want %q", got, tt.linkOn)
			}
			if got := attachedTo(d, tail); got != tt.tailOn {
				t.Errorf("tail is on %q, want %q", got, tt.tailOn)
			}
			if err := checkAttached(d); err != nil {
				t.Error(err)
			}
			d.AttachLines()
			linkThen, tailThen := tt.linkThen, tt.tailThen
			if linkThen == "" {
				linkThen = tt.linkOn
			}
			if tailThen == "" {
				tailThen = tt.tailOn
			}
			if got := attachedTo(d, link); got != linkThen {
				t.Errorf("after AttachLines link is on %q, want %q", got, linkThen)
			}
			if got := attachedTo(d, tail); got != tailThen {
				t.Errorf("after AttachLines tail is on %q, want %q", got, tailThen)
			}
			if err := checkAttached(d); err != nil {
				t.Error(err)
			}
		})
	}

	// The line that went into the box is cut back to the edge when it is
	// attached, which changes nothing that shows.
	d := New(44, 12)
	_, _, link, _ := joinedWithTail(t, d)
	link.Ends[1].Arrow = false // a head would come out from behind the box
	d.MoveShapes([]Shape{link}, 3, 0)
	looked := draw(d)
	d.AttachLines()
	if want := pts(15, 3, 20, 3); !slices.Equal(link.Points, want) || draw(d) != looked {
		t.Errorf("link %v, want %v; drawn:\n%s\nwas:\n%s", link.Points, want, draw(d), looked)
	}

	// A line that has no room to move stays attached.
	d = New(44, 6)
	_, _, link, _ = joinedWithTail(t, d)
	if dx, dy := d.MoveShapes([]Shape{link}, 0, 9); dx != 0 || dy != 2 || attachedTo(d, link) != "- -" {
		t.Errorf("moved %d,%d, on %q", dx, dy, attachedTo(d, link))
	}
	d.AttachLines()
	if dx, dy := d.MoveShapes([]Shape{link}, 0, 9); dx != 0 || dy != 0 || attachedTo(d, link) != "api db" {
		t.Errorf("at the edge: moved %d,%d, on %q", dx, dy, attachedTo(d, link))
	}
}

// A line keeps the route it was given for as long as that is as good a
// route as any, and a drag leaves it as if the boxes had gone straight to
// where they end up.
func TestLineKeepsItsRouteWhereItCan(t *testing.T) {
	d := New(44, 12)
	_, db, line := joined(t, d)
	d.MoveShapes([]Shape{db}, 0, 2)
	if _, err := d.MoveLinePoint(line, 1, -2, 0); err != nil {
		t.Fatal(err)
	}
	own := []Point{{12, 3}, {14, 3}, {14, 5}, {20, 5}}
	if !slices.Equal(line.Points, own) {
		t.Fatalf("line %v, want %v", line.Points, own)
	}
	wantDrawn(t, d, `

  ┌─────────┐
  │         │
  │   api   ├─┐     ┌─────────┐
  │         │ │     │         │
  └─────────┘ └────►│   db    │
                    │         │
                    └─────────┘
`)

	// The part in the middle stays where it was put while the box moves
	// about, as long as it is still between the two boxes.
	d.MoveShapes([]Shape{db}, 3, 1)
	if want := []Point{{12, 3}, {14, 3}, {14, 6}, {23, 6}}; !slices.Equal(line.Points, want) {
		t.Errorf("line %v, want %v", line.Points, want)
	}
	d.MoveShapes([]Shape{db}, -3, -1)
	if !slices.Equal(line.Points, own) {
		t.Errorf("line %v, want %v", line.Points, own)
	}

	// In one drag the box comes so close that the line has to be routed
	// anew, and goes back: the line is as it was.
	g := d.Drag([]Shape{db})
	g.Move(-6, 0)
	if want := []Point{{12, 3}, {13, 3}, {13, 5}, {14, 5}}; !slices.Equal(line.Points, want) {
		t.Errorf("line %v, want %v", line.Points, want)
	}
	g.Move(2, -2)
	if want := []Point{{12, 3}, {16, 3}}; !slices.Equal(line.Points, want) {
		t.Errorf("line %v, want %v", line.Points, want)
	}
	g.Move(4, 2)
	if !slices.Equal(line.Points, own) {
		t.Errorf("after going there and back the line is %v, want %v", line.Points, own)
	}

	// Cancel puts everything back, the lines that followed too.
	g.Move(-9, 5)
	g.Cancel()
	if !slices.Equal(line.Points, own) || db.Rect != (Rect{20, 3, 11, 5}) {
		t.Errorf("after Cancel: box %+v, line %v", db.Rect, line.Points)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// A route with more corners than it takes is not kept.
	line.Points = []Point{{12, 3}, {14, 3}, {14, 9}, {17, 9}, {17, 5}, {20, 5}}
	d.MoveShapes([]Shape{db}, 1, 0)
	if want := []Point{{12, 3}, {16, 3}, {16, 5}, {21, 5}}; !slices.Equal(line.Points, want) {
		t.Errorf("line %v, want %v", line.Points, want)
	}
}

func TestLinesFollowAResizedBox(t *testing.T) {
	tests := []struct {
		name   string
		box    string
		corner Corner
		dx, dy int
		want   string
	}{
		{"growing: a straight line stays straight", "db", BottomRight, 3, 2, `

  ┌─────────┐       ┌────────────┐
  │         │       │            │
  │   api   ├──────►│            │
  │         │       │     db     │
  └─────────┘       │            │
                    │            │
                    └────────────┘
`},
		{"the side moves: the line gets shorter", "db", TopLeft, 4, 0, `

  ┌─────────┐           ┌─────┐
  │         │           │     │
  │   api   ├──────────►│ db  │
  │         │           │     │
  └─────────┘           └─────┘
`},
		{"and longer", "api", BottomRight, -3, 0, `

  ┌──────┐          ┌─────────┐
  │      │          │         │
  │ api  ├─────────►│   db    │
  │      │          │         │
  └──────┘          └─────────┘
`},
		{"a corner comes past: the end goes along in front of it", "db", TopLeft, 0, 2, `

  ┌─────────┐
  │         │
  │   api   ├───┐   ┌─────────┐
  │         │   └──►│   db    │
  └─────────┘       └─────────┘
`},
		{"down to a side of two cells", "db", TopLeft, 0, 3, `

  ┌─────────┐
  │         │
  │   api   ├───┐
  │         │   └──►┌─────────┐
  └─────────┘       └─────────┘
`},
		{"from the other end", "api", BottomRight, 0, -2, `

  ┌─────────┐       ┌─────────┐
  │   api   ├───┐   │         │
  └─────────┘   └──►│   db    │
                    │         │
                    └─────────┘
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(44, 12)
			api, db, _ := joined(t, d)
			b := map[string]*Box{"api": api, "db": db}[tt.box]
			if dx, dy := d.ResizeBoxes([]*Box{b}, tt.corner, tt.dx, tt.dy); dx != tt.dx || dy != tt.dy {
				t.Errorf("resized by %d,%d, want %d,%d", dx, dy, tt.dx, tt.dy)
			}
			if err := checkAttached(d); err != nil {
				t.Error(err)
			}
			wantDrawn(t, d, tt.want)
		})
	}

	// In one drag, a side made short and long again has its line back
	// where it was; once the drag is over, the line stays where it was
	// pushed to.
	d := New(44, 12)
	_, db, line := joined(t, d)
	g := d.Drag([]Shape{db})
	g.Resize([]*Box{db}, TopLeft, 0, 3)
	g.Resize([]*Box{db}, BottomRight, 2, 1)
	g.Resize([]*Box{db}, TopLeft, 0, -3)
	if want := []Point{{12, 3}, {20, 3}}; !slices.Equal(line.Points, want) || line.Ends[1].Attach.Offset != 2 {
		t.Errorf("after shrinking and growing in one drag: line %v, %+v", line.Points, line.Ends[1].Attach)
	}
	d.ResizeBoxes([]*Box{db}, TopLeft, 0, 3)
	d.ResizeBoxes([]*Box{db}, TopLeft, 0, -3)
	if want := []Point{{12, 3}, {16, 3}, {16, 5}, {20, 5}}; !slices.Equal(line.Points, want) {
		t.Errorf("after shrinking and growing in two goes: line %v, want %v", line.Points, want)
	}

	// An end on a corner stays on it while the box changes elsewhere, and
	// stays on its cell when the corner moves away from it.
	d = New(44, 12)
	_, db, line = joined(t, d)
	d.ResizeBoxes([]*Box{db}, TopLeft, 0, 3)
	corner := []Point{{12, 3}, {16, 3}, {16, 4}, {20, 4}}
	if !slices.Equal(line.Points, corner) || line.Ends[1].Attach.Offset != 0 {
		t.Fatalf("on a side of two cells: line %v, %+v", line.Points, line.Ends[1].Attach)
	}
	d.ResizeBoxes([]*Box{db}, BottomRight, 4, 0)
	if !slices.Equal(line.Points, corner) {
		t.Errorf("wider: line %v, want %v", line.Points, corner)
	}
	d.ResizeBoxes([]*Box{db}, BottomRight, 0, 3)
	if !slices.Equal(line.Points, corner) || line.Ends[1].Attach.Offset != 0 {
		t.Errorf("taller: line %v, %+v, want %v still on the corner", line.Points, line.Ends[1].Attach, corner)
	}
	d.ResizeBoxes([]*Box{db}, TopLeft, 0, -2)
	if !slices.Equal(line.Points, corner) || line.Ends[1].Attach.Offset != 2 {
		t.Errorf("the corner moved away: line %v, %+v, want %v", line.Points, line.Ends[1].Attach, corner)
	}
	d.ResizeBoxes([]*Box{db}, TopLeft, 0, 4)
	if want := []Point{{12, 3}, {16, 3}, {16, 7}, {20, 7}}; !slices.Equal(line.Points, want) {
		t.Errorf("the corner came past: line %v, want %v", line.Points, want)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// A divider stays a divider, and lines inside a box that is not the
	// one resized are left alone.
	d = New(44, 12)
	api, _, _ := joined(t, d)
	across := mustLine(t, d, Point{2, 2}, Point{12, 2})
	down := mustLine(t, d, Point{5, 2}, Point{5, 5})
	if n := d.AttachLines(); n != 3 {
		t.Fatalf("AttachLines attached %d ends, want 3", n)
	}
	d.ResizeBoxes([]*Box{api}, BottomRight, -2, 3)
	d.ResizeBoxes([]*Box{api}, TopLeft, -1, -1)
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	if !slices.Equal(across.Points, []Point{{1, 2}, {10, 2}}) || !slices.Equal(down.Points, []Point{{5, 2}, {5, 8}}) {
		t.Errorf("dividers: %v and %v", across.Points, down.Points)
	}
	wantDrawn(t, d, `
 ┌────────┐
 │        │         ┌─────────┐
 ├───┬────┤         │         │
 │   │    ├────────►│   db    │
 │  api   │         │         │
 │   │    │         └─────────┘
 │   │    │
 │   │    │
 └───┴────┘
`)
}

// The end of a line that is attached to a box slides along its side, and
// comes off when it is moved any other way.
func TestMoveAnAttachedEnd(t *testing.T) {
	d := New(44, 12)
	_, _, line := joined(t, d)

	at, err := d.MoveLinePoint(line, 1, 0, 1)
	if want := []Point{{12, 3}, {16, 3}, {16, 4}, {20, 4}}; err != nil || at != 3 || !slices.Equal(line.Points, want) {
		t.Errorf("down one: point %d, %v, line %v", at, err, line.Points)
	}
	if got := attachedTo(d, line); got != "api db" || line.Ends[1].Attach.Offset != 3 {
		t.Errorf("down one: on %q, %+v", got, line.Ends[1].Attach)
	}
	// The corner of the box is as far as it goes.
	at, err = d.MoveLinePoint(line, 3, 0, 1)
	if err != ErrSideEnd || at != 3 || line.Points[3] != (Point{20, 4}) {
		t.Errorf("down again: point %d, %v, line %v", at, err, line.Points)
	}
	// A jump is cut down to what there is room for.
	at, err = d.MoveLinePoint(line, 3, 0, -8)
	if want := []Point{{12, 3}, {16, 3}, {16, 2}, {20, 2}}; err != nil || at != 3 || !slices.Equal(line.Points, want) {
		t.Errorf("up eight: point %d, %v, line %v", at, err, line.Points)
	}
	// The other end slides the same way, and level with the first the line
	// is straight again.
	at, err = d.MoveLinePoint(line, 0, 0, -1)
	if want := []Point{{12, 2}, {20, 2}}; err != nil || at != 0 || !slices.Equal(line.Points, want) {
		t.Errorf("start up one: point %d, %v, line %v", at, err, line.Points)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// A corner of the line moved sideways takes the end along its side;
	// further than the side goes, the end comes off.
	d.MoveLinePoint(line, 1, 0, 2)
	at, err = d.MoveLinePoint(line, 1, 0, -1)
	if want := []Point{{12, 1}, {16, 1}, {16, 4}, {20, 4}}; err != nil || at != 1 || !slices.Equal(line.Points, want) {
		t.Errorf("corner up one: point %d, %v, line %v", at, err, line.Points)
	}
	if got := attachedTo(d, line); got != "api db" || line.Ends[0].Attach.Offset != 0 {
		t.Errorf("corner up one: on %q, %+v", got, line.Ends[0].Attach)
	}
	d.MoveLinePoint(line, 1, 0, -1)
	if got := attachedTo(d, line); got != "- db" || line.Points[0] != (Point{12, 0}) {
		t.Errorf("corner up two: on %q, line %v", got, line.Points)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// Pulled away from the box, or pushed into it, an end comes off, and
	// the line then stays behind when the box moves.
	for _, dx := range []int{-2, 2} {
		d := New(44, 12)
		_, db, line := joined(t, d)
		at, err := d.MoveLinePoint(line, 1, dx, 0)
		if want := []Point{{12, 3}, {20 + dx, 3}}; err != nil || at != 1 || !slices.Equal(line.Points, want) {
			t.Errorf("end moved by %d: point %d, %v, line %v", dx, at, err, line.Points)
		}
		if got := attachedTo(d, line); got != "api -" {
			t.Errorf("end moved by %d: on %q", dx, got)
		}
		d.MoveShapes([]Shape{db}, 0, 3)
		if want := []Point{{12, 3}, {20 + dx, 3}}; !slices.Equal(line.Points, want) {
			t.Errorf("end moved by %d, then the box: line %v", dx, line.Points)
		}
	}
}

func TestRemovingABoxFreesItsLines(t *testing.T) {
	d := New(44, 12)
	api, db, link, tail := joinedWithTail(t, d)
	d.Remove(db.ID())
	if got := attachedTo(d, link) + ", " + attachedTo(d, tail); got != "api -, - -" {
		t.Errorf("lines are on %q", got)
	}
	wantDrawn(t, d, `

  ┌─────────┐
  │         │
  │   api   ├───────►         ───────
  │         │
  └─────────┘
`)
	// They stay where they are when the other box moves away, apart from
	// the end that is on it.
	d.MoveShapes([]Shape{api}, 0, 1)
	if want := []Point{{12, 4}, {16, 4}, {16, 3}, {20, 3}}; !slices.Equal(link.Points, want) {
		t.Errorf("link %v, want %v", link.Points, want)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

func TestCopiesAreAttachedToCopies(t *testing.T) {
	for _, viaClipboard := range []bool{false, true} {
		d := New(44, 24)
		api, db, link, tail := joinedWithTail(t, d)
		shapes := []Shape{link, db, tail}
		if viaClipboard {
			// As the editor does: copies of copies, the first made before
			// the originals are changed.
			for i, s := range shapes {
				shapes[i] = Clone(s)
			}
			d.MoveShapes([]Shape{db}, 0, 1)
			d.MoveShapes([]Shape{db}, 0, -1)
		}
		copies, err := d.Paste(shapes, Point{12, 13})
		if err != nil {
			t.Fatal(err)
		}
		link2, db2, tail2 := copies[0].(*Line), copies[1].(*Box), copies[2].(*Line)
		db2.Label = "copy"
		if got := attachedTo(d, link2) + ", " + attachedTo(d, tail2); got != "- copy, copy -" {
			t.Errorf("clipboard %v: copies are on %q", viaClipboard, got)
		}
		if got := attachedTo(d, link) + ", " + attachedTo(d, tail); got != "api db, db -" {
			t.Errorf("clipboard %v: originals are on %q", viaClipboard, got)
		}
		if err := checkAttached(d); err != nil {
			t.Error(err)
		}
		// Each box takes its own lines along.
		d.MoveShapes([]Shape{db2}, 0, 2)
		d.MoveShapes([]Shape{api}, 0, 2)
		if err := checkAttached(d); err != nil {
			t.Error(err)
		}
		wantDrawn(t, d, `

                    ┌─────────┐
                    │         │
  ┌─────────┐   ┌──►│   db    ├──────
  │         │   │   │         │
  │   api   ├───┘   └─────────┘
  │         │
  └─────────┘







            ───┐    ┌─────────┐  ┌───
               │    │         │  │
               └───►│  copy   ├──┘
                    │         │
                    └─────────┘
`)
	}
}

// A box with a line on it stops a cell short of the canvas edge on that
// side, since the line needs the cell.
func TestBoxKeepsACellForItsLine(t *testing.T) {
	d := New(34, 8)
	_, db, _ := joined(t, d)
	tail := mustLine(t, d, Point{30, 3}, Point{33, 3})
	if n := d.AttachLines(); n != 1 {
		t.Fatalf("AttachLines attached %d ends, want 1", n)
	}
	g := d.Drag([]Shape{db})
	if dx, dy := g.Move(1, 0); dx != 1 || dy != 0 || g.Squeezed {
		t.Errorf("first step: %d,%d squeezed %v", dx, dy, g.Squeezed)
	}
	if dx, dy := g.Move(8, 0); dx != 1 || dy != 0 || !g.Squeezed {
		t.Errorf("a jump: %d,%d squeezed %v, want it cut to 1,0", dx, dy, g.Squeezed)
	}
	// The free end has been pushed along; the line is one cell long.
	if want := []Point{{32, 3}, {33, 3}}; !slices.Equal(tail.Points, want) {
		t.Errorf("tail %v, want %v", tail.Points, want)
	}
	if dx, dy := g.Move(1, 0); dx != 0 || dy != 0 || !g.Squeezed {
		t.Errorf("at the edge: %d,%d squeezed %v", dx, dy, g.Squeezed)
	}
	if dx, dy := g.Resize([]*Box{db}, BottomRight, 1, 1); dx != 0 || dy != 0 || !g.Squeezed {
		t.Errorf("resize at the edge: %d,%d squeezed %v", dx, dy, g.Squeezed)
	}
	if dx, dy := g.Resize([]*Box{db}, BottomRight, 0, 1); dx != 0 || dy != 1 || g.Squeezed {
		t.Errorf("resize downwards: %d,%d squeezed %v", dx, dy, g.Squeezed)
	}
	if dx, dy := g.Move(0, 9); dx != 0 || dy != 1 || g.Squeezed {
		t.Errorf("down to the bottom edge: %d,%d squeezed %v", dx, dy, g.Squeezed)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
	g.Cancel()
	if !slices.Equal(tail.Points, []Point{{30, 3}, {33, 3}}) || db.Rect != (Rect{20, 1, 11, 5}) {
		t.Errorf("after Cancel: tail %v, box %+v", tail.Points, db.Rect)
	}
}

// state writes down everything about the shapes of d that a drag can
// change.
func state(d *Document) string {
	out := ""
	for _, s := range d.Shapes() {
		switch s := s.(type) {
		case *Box:
			out += fmt.Sprintf("box %d %+v\n", s.id, s.Rect)
		case *Line:
			out += fmt.Sprintf("line %d %v %+v\n", s.id, s.Points, s.Ends)
		case *Text:
			out += fmt.Sprintf("text %d %+v\n", s.id, s.At)
		}
	}
	return out
}

// Random boxes joined by random lines, dragged about at random: the lines
// stay lines on the canvas, attached where they say they are, and a file
// gives the drawing back as it is; going back the way it came leaves a drag
// where it was; Cancel undoes all of it.
func TestRandomDrags(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	sides := []Dir{North, East, South, West}
	routed, kept := 0, 0
	for round := 0; round < 150; round++ {
		d := New(20+rng.Intn(40), 10+rng.Intn(20))
		var boxes []*Box
		for i := 2 + rng.Intn(3); i > 0; i-- {
			w, h := 2+rng.Intn(10), 2+rng.Intn(6)
			if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
				boxes = append(boxes, b)
			}
		}
		for i := rng.Intn(6); i > 0; i-- {
			// A stub out of one box, with its far end free or put on
			// another box, or on the same one.
			a := boxes[rng.Intn(len(boxes))]
			from := Attach{Box: a.id, Side: sides[rng.Intn(4)], Inside: rng.Intn(5) == 0}
			from.Offset = rng.Intn(from.length(a))
			at := from.Cell(a)
			l, err := d.AddLine(at, at.to(from.Out()))
			if err != nil {
				continue
			}
			l.Ends[0].Attach = from
			l.Ends[0].Arrow, l.Ends[1].Arrow = rng.Intn(2) == 0, rng.Intn(2) == 0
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
		if err := checkAttached(d); err != nil {
			t.Fatalf("round %d, at the start: %v", round, err)
		}
		if err := checkSaved(d); err != nil {
			t.Fatalf("round %d, at the start: %v", round, err)
		}

		for drag := 0; drag < 6; drag++ {
			var shapes []Shape
			for _, s := range d.Shapes() {
				if rng.Intn(3) == 0 {
					shapes = append(shapes, s)
				}
			}
			var picked []*Box
			for _, s := range shapes {
				if b, ok := s.(*Box); ok {
					picked = append(picked, b)
				}
			}
			before := state(d)
			g := d.Drag(shapes)
			step := func() (dx, dy int) {
				dx, dy = rng.Intn(17)-8, rng.Intn(9)-4
				if rng.Intn(2) == 0 {
					return dx, 0
				}
				return 0, dy
			}
			resizing := len(picked) > 0 && rng.Intn(2) == 0
			corner := Corner(rng.Intn(4))
			do := func(dx, dy int) (int, int) {
				if resizing {
					return g.Resize(picked, corner, dx, dy)
				}
				return g.Move(dx, dy)
			}
			for i := 0; i < 5; i++ {
				if dx, dy := do(step()); dx == 0 && dy == 0 {
					continue // a line moved on its own comes off with its first step
				}
				here := state(d)
				if err := checkAttached(d); err != nil {
					t.Fatalf("round %d: %v\nbefore the drag:\n%s", round, err, before)
				}
				// Half way through a drag included, the drawing is one
				// that a file gives back as it is.
				if err := checkSaved(d); err != nil {
					t.Fatalf("round %d: %v\nbefore the drag:\n%s", round, err, before)
				}
				if err := checkJoins(d); err != nil {
					t.Fatalf("round %d: %v\n%s", round, err, draw(d))
				}
				for _, s := range d.Shapes() {
					if !d.Bounds().ContainsRect(extent(s)) {
						t.Fatalf("round %d: %#v left the canvas", round, s)
					}
				}
				dx, dy := do(step())
				if bx, by := do(-dx, -dy); bx != -dx || by != -dy {
					t.Fatalf("round %d: went %d,%d but came back %d,%d\nbefore the drag:\n%s", round, dx, dy, bx, by, before)
				}
				if got := state(d); got != here {
					t.Fatalf("round %d: there and back by %d,%d changed things:\n%s\nwas:\n%s\nbefore the drag:\n%s", round, dx, dy, got, here, before)
				}
			}
			for _, s := range d.Shapes() {
				if l, ok := s.(*Line); ok && (l.Ends[0].Attach.Box != 0 || l.Ends[1].Attach.Box != 0) {
					routed++
					hint := g.routes[l]
					if hint != nil && len(l.Points) == len(hint) && !slices.Equal(l.Points, hint) {
						kept++
					}
				}
			}
			if rng.Intn(3) == 0 {
				g.Cancel()
				if got := state(d); got != before {
					t.Fatalf("round %d: Cancel left\n%s\nwant\n%s", round, got, before)
				}
			} else {
				d.AttachLines()
				if err := checkAttached(d); err != nil {
					t.Fatalf("round %d, after AttachLines: %v", round, err)
				}
			}
		}
	}
	if routed < 500 || kept < 50 {
		t.Errorf("only %d attached lines were dragged, %d of them changed: the test is not trying much", routed, kept)
	}
}

// Between two boxes with room around them a route never has more than four
// corners, never runs through either box, and leaves each box through the
// cell beside its end.
func TestRoutesAreSimple(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	sides := []Dir{North, East, South, West}
	for round := 0; round < 800; round++ {
		d := New(60, 40)
		a, errA := d.AddBox(Rect{3 + rng.Intn(40), 3 + rng.Intn(25), 3 + rng.Intn(10), 3 + rng.Intn(6)})
		b, errB := d.AddBox(Rect{3 + rng.Intn(40), 3 + rng.Intn(25), 3 + rng.Intn(10), 3 + rng.Intn(6)})
		if errA != nil || errB != nil {
			t.Fatal(errA, errB)
		}
		// Three cells apart leaves a cell to turn in beside each box.
		grown := Rect{a.Rect.X - 3, a.Rect.Y - 3, a.Rect.W + 6, a.Rect.H + 6}
		if grown.Overlaps(b.Rect) {
			continue
		}
		from := Attach{Box: a.id, Side: sides[rng.Intn(4)]}
		from.Offset = 1 + rng.Intn(from.length(a)-2)
		to := Attach{Box: b.id, Side: sides[rng.Intn(4)]}
		to.Offset = 1 + rng.Intn(to.length(b)-2)
		l := mustLine(t, d, from.Cell(a), from.Cell(a).to(from.Out()))
		l.Ends[0].Attach, l.Ends[1].Attach = from, to
		pts, ok := d.reroute(l, l.Points)
		if !ok {
			t.Fatalf("no route from %+v on %+v to %+v on %+v", from, a.Rect, to, b.Rect)
		}
		l.Points = pts
		where := fmt.Sprintf("from %+v on %+v to %+v on %+v: %v", from, a.Rect, to, b.Rect, pts)
		if err := checkAttached(d); err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if len(pts) > 6 {
			t.Errorf("%s: %d corners", where, len(pts)-2)
		}
		for i := 1; i < len(pts); i++ {
			for _, box := range []*Box{a, b} {
				in := cellsIn(pts[i-1], pts[i], box.Rect)
				if i == len(pts)-1 && box == b {
					in-- // the end itself
				}
				if in != 0 {
					t.Errorf("%s: runs through %+v", where, box.Rect)
				}
			}
		}
		// The same again gives the same route, and so does starting from
		// that route: it is the best there is, so it is kept.
		again, _ := d.reroute(l, []Point{from.Cell(a), from.Cell(a).to(from.Out())})
		kept, _ := d.reroute(l, pts)
		if !slices.Equal(again, pts) || !slices.Equal(kept, pts) {
			t.Errorf("%s: routed again %v, kept %v", where, again, kept)
		}
		// The other way round it is as good a route, if not the same one:
		// as many corners, and no more than a few cells' worth between
		// them, which is what two routes can differ by that the search
		// finds as good as each other for where they lie between the ends.
		l.Ends[0].Attach, l.Ends[1].Attach = to, from
		back, ok := d.reroute(l, []Point{to.Cell(b), to.Cell(b).to(to.Out())})
		c := d.course(l, back)
		if !ok || len(back) != len(pts) || abs(c.score(back)-c.score(reversed(pts))) > 6*costCell {
			t.Errorf("%s: the other way round %v", where, back)
		}
	}
}
