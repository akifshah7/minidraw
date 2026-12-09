package diagram

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"minidraw/internal/seeds"
)

// litter draws shapes of every kind all over the place and returns the
// ones that the tests tidy: two boxes with a connector between them, a
// text, a line that is on no box, and a group of two boxes, the connector
// between them and a text. The lock box is locked, and a connector goes
// to it from the group; the far box and the line to it are not among the
// shapes at all.
//
//	┌───────┐                                  ────────
//	│   a   ├───┐
//	└───────┘   │
//	            │   ┌─────────┐
//	            │   │         │
//	            └───┤    b    │                         ┌────┐
//	                │         ├─────────────────────────┤far │
//	                └─────────┘         note            └────┘
//
//	      ┌──────┐
//	      │  c   ├─────┐                      ┌──────┐
//	      └──────┘     │  ┌──────┐            │ lock │
//	                   └──┤  e   ├────────────┤      │
//	        in            │      │            └──────┘
//	                      └──────┘
func litter(t *testing.T, d *Document) (shapes []Shape, lock *Box) {
	t.Helper()
	a := mustBox(t, d, 4, 1, 9, 3, "a")
	b := mustBox(t, d, 24, 4, 11, 5, "b")
	ab := mustLine(t, d, Point{12, 2}, Point{16, 2}, Point{16, 6}, Point{24, 6})
	note := mustText(t, d, 44, 8, "note")
	rule := mustLine(t, d, Point{51, 1}, Point{58, 1})
	c := mustBox(t, d, 10, 10, 8, 3, "c")
	e := mustBox(t, d, 26, 12, 8, 4, "e")
	ce := mustLine(t, d, Point{17, 11}, Point{23, 11}, Point{23, 13}, Point{26, 13})
	in := mustText(t, d, 12, 14, "in")
	lock = mustBox(t, d, 46, 11, 8, 4, "lock")
	mustLine(t, d, Point{33, 13}, Point{46, 13})
	mustBox(t, d, 60, 6, 6, 3, "far")
	mustLine(t, d, Point{34, 7}, Point{60, 7})
	if n := d.AttachLines(); n != 8 {
		t.Fatalf("AttachLines attached %d ends, want 8", n)
	}
	if _, err := d.Group([]Shape{c, e, ce, in}); err != nil {
		t.Fatal(err)
	}
	d.Lock([]Shape{lock}, true)
	return []Shape{a, b, ab, note, rule, c, lock}, lock
}

// where says where the shapes are: the top left corner of each.
func where(shapes ...Shape) string {
	var out []string
	for _, s := range shapes {
		r := extent(s)
		out = append(out, fmt.Sprintf("%d,%d", r.X, r.Y))
	}
	return strings.Join(out, " ")
}

// Shapes are put in line by one of their edges or by their centres. A
// group is one shape, a line that is attached to a box is none, and what
// is locked stays where it is and does not count.
func TestTidyAligns(t *testing.T) {
	for _, c := range []struct {
		how  Tidy
		name string
		// Where a, b, the text, the free line, and c, e and the text of
		// the group are afterwards.
		want    string
		changed int
	}{
		{AlignLeft, "left", "4,1 4,4 4,8 4,1 4,10 20,12 6,14", 4},
		{AlignRight, "right", "50,1 48,4 55,8 51,1 35,10 51,12 37,14", 4},
		{AlignTop, "top", "4,1 24,1 44,1 51,1 10,1 26,3 12,5", 3},
		{AlignBottom, "bottom", "4,13 24,11 44,15 51,15 10,10 26,12 12,14", 4},
		// The group is the widest and the tallest, and has no cell in the
		// middle either way, so the two boxes are half a cell off it.
		{AlignCentre, "centres in a column", "26,1 25,4 29,8 27,1 19,10 35,12 21,14", 5},
		{AlignMiddle, "centres in a row", "4,6 24,5 44,7 51,7 10,5 26,7 12,9", 5},
	} {
		d := New(70, 20)
		shapes, lock := litter(t, d)
		all := d.Shapes()
		a, b, note, rule, cc, e, in, far := all[0], all[1], all[3], all[4], all[5], all[6], all[8], all[11]
		if got, want := where(a, b, note, rule, cc, e, in), "4,1 24,4 44,8 51,1 10,10 26,12 12,14"; got != want {
			t.Fatalf("at the start the shapes are at %s, want %s", got, want)
		}
		done := d.Tidy(shapes, c.how)
		if got := where(a, b, note, rule, cc, e, in); got != c.want {
			t.Errorf("aligned by the %s, the shapes are at %s, want %s\n%s", c.name, got, c.want, draw(d))
		}
		if done.Units != 5 || done.Changed != c.changed || done.Short != 0 {
			t.Errorf("aligned by the %s: %+v, want 5 units, %d of them moved", c.name, done, c.changed)
		}
		if got := where(lock, far); got != "46,11 60,6" {
			t.Errorf("aligned by the %s, the locked box and the box that was not given are at %s", c.name, got)
		}
		if err := checkAttached(d); err != nil {
			t.Errorf("aligned by the %s: %v", c.name, err)
		}
		if err := checkGroups(d); err != nil {
			t.Errorf("aligned by the %s: %v", c.name, err)
		}
		// Done again, there is nothing left to do.
		was := everything(d)
		if again := d.Tidy(shapes, c.how); again.Changed != 0 || everything(d) != was {
			t.Errorf("aligned by the %s a second time: %+v", c.name, again)
		}
	}
}

// One shape, or one group, is nothing to tidy, and neither are lines that
// are attached to boxes, however many.
func TestTidyNeedsTwo(t *testing.T) {
	d := New(70, 20)
	shapes, lock := litter(t, d)
	all := d.Shapes()
	was := everything(d)
	for _, c := range []struct {
		name         string
		shapes       []Shape
		units, sized int
	}{
		{"nothing", nil, 0, 0},
		{"one box", shapes[:1], 1, 1},
		{"one group, by two of its shapes", []Shape{all[5], all[8]}, 1, 1},
		{"three connectors", []Shape{all[2], all[10], all[12]}, 0, 0},
		{"a box and the locked box", []Shape{all[0], lock}, 1, 1},
		{"a text and a line", []Shape{all[3], all[4]}, 2, 0},
		{"a box and a text", []Shape{all[0], all[3]}, 2, 1},
		{"all of them", shapes, 5, 3},
	} {
		if units, sized := d.TidyUnits(c.shapes); units != c.units || sized != c.sized {
			t.Errorf("%s: %d units, %d with a size; want %d and %d", c.name, units, sized, c.units, c.sized)
		}
		if c.units >= 2 {
			continue
		}
		for how := AlignLeft; how <= SameSize; how++ {
			if done := d.Tidy(c.shapes, how); done.Changed != 0 || done.Short != 0 || done.Units != c.units || everything(d) != was {
				t.Errorf("%s, tidied in way %d: %+v", c.name, how, done)
			}
		}
	}
	// Two are not enough to spread, and sizes are for boxes and groups.
	if done := d.Tidy([]Shape{all[0], all[1]}, SpreadAcross); done != (Tidied{Units: 2}) || everything(d) != was {
		t.Errorf("two boxes spread: %+v", done)
	}
	if done := d.Tidy([]Shape{all[3], all[4], all[0]}, SameSize); done != (Tidied{Units: 1}) || everything(d) != was {
		t.Errorf("a text, a line and a box made one size: %+v", done)
	}
}

// gaps returns the room between each of the shapes and the next, across
// or down.
func gaps(down bool, shapes ...Shape) []int {
	var out []int
	for i := 1; i < len(shapes); i++ {
		a, b := extent(shapes[i-1]), extent(shapes[i])
		if down {
			out = append(out, b.Y-a.Bottom()-1)
		} else {
			out = append(out, b.X-a.Right()-1)
		}
	}
	return out
}

// Spreading leaves the two shapes at the ends where they are and puts the
// others between them with the same room from each to the next, or as
// nearly as whole cells allow.
func TestTidySpreads(t *testing.T) {
	d := New(60, 30)
	p := mustBox(t, d, 2, 2, 6, 3, "p")
	s := mustBox(t, d, 40, 3, 8, 3, "s")
	q := mustBox(t, d, 10, 6, 10, 3, "q")
	r := mustBox(t, d, 21, 1, 4, 5, "r")
	all := []Shape{p, s, q, r}
	start := everything(d)

	if done := d.Tidy(all, SpreadAcross); done != (Tidied{Units: 4, Changed: 2}) {
		t.Errorf("spread across: %+v", done)
	}
	if got, want := where(p, q, r, s), "2,2 14,6 30,1 40,3"; got != want {
		t.Errorf("spread across, the boxes are at %s, want %s", got, want)
	}
	if got := fmt.Sprint(gaps(false, p, q, r, s)); got != "[6 6 6]" {
		t.Errorf("the gaps are %s, want three of 6", got)
	}
	if again := d.Tidy(all, SpreadAcross); again.Changed != 0 {
		t.Errorf("spread across a second time: %+v", again)
	}

	// 19 cells do not go into three gaps: they differ by a cell.
	d.Drag([]Shape{s}).Move(1, 0)
	d.Tidy(all, SpreadAcross)
	if got := fmt.Sprint(gaps(false, p, q, r, s)); got != "[6 7 6]" {
		t.Errorf("the gaps are %s, want 6, 7 and 6", got)
	}

	// Down, they are taken from the top by where their middles are. These
	// have less room than they need between the first and the last, and
	// overlap evenly.
	d2 := New(60, 30)
	p, s, q, r = mustBox(t, d2, 2, 2, 6, 3, "p"), mustBox(t, d2, 40, 3, 8, 3, "s"), mustBox(t, d2, 10, 6, 10, 3, "q"), mustBox(t, d2, 21, 1, 4, 5, "r")
	if everything(d2) != start {
		t.Fatal("the second drawing is not like the first")
	}
	if done := d2.Tidy([]Shape{p, s, q, r}, SpreadDown); done != (Tidied{Units: 4, Changed: 2}) {
		t.Errorf("spread down: %+v", done)
	}
	if got, want := where(p, r, s, q), "2,2 21,3 40,5 10,6"; got != want {
		t.Errorf("spread down, the boxes are at %s, want %s", got, want)
	}
	if got := fmt.Sprint(gaps(true, p, r, s, q)); got != "[-2 -3 -2]" {
		t.Errorf("the gaps are %s, want -2, -3 and -2", got)
	}

	// With room, down as across.
	d2.Drag([]Shape{q}).Move(0, 14)
	d2.Tidy([]Shape{p, s, q, r}, SpreadDown)
	if got := fmt.Sprint(gaps(true, p, r, s, q)); got != "[2 3 2]" {
		t.Errorf("the gaps are %s, want 2, 3 and 2", got)
	}
}

// Boxes and groups are made as wide as the widest of them, as tall as the
// tallest, or both, each from its top left corner. A group is resized as
// one shape; texts and lines are left alone.
func TestTidySizes(t *testing.T) {
	scene := func() (d *Document, u, v, w, g1, g2 *Box, note *Text, rule, link *Line, all []Shape) {
		d = New(60, 30)
		u = mustBox(t, d, 2, 2, 6, 3, "u")
		v = mustBox(t, d, 12, 4, 10, 4, "v")
		w = mustBox(t, d, 30, 1, 4, 7, "w")
		note = mustText(t, d, 40, 2, "wider than any box")
		rule = mustLine(t, d, Point{40, 6}, Point{58, 6})
		g1 = mustBox(t, d, 2, 14, 4, 3, "")
		g2 = mustBox(t, d, 8, 14, 4, 3, "")
		link = mustLine(t, d, Point{5, 15}, Point{8, 15})
		if n := d.AttachLines(); n != 2 {
			t.Fatalf("AttachLines attached %d ends, want 2", n)
		}
		if _, err := d.Group([]Shape{g1, g2, link}); err != nil {
			t.Fatal(err)
		}
		return d, u, v, w, g1, g2, note, rule, link, []Shape{u, v, w, note, rule, g1}
	}
	sizes := func(boxes ...*Box) string {
		var out []string
		for _, b := range boxes {
			out = append(out, fmt.Sprintf("%d,%d %dx%d", b.Rect.X, b.Rect.Y, b.Rect.W, b.Rect.H))
		}
		return strings.Join(out, "  ")
	}
	for _, c := range []struct {
		how     Tidy
		name    string
		want    string // u, v, w and the two boxes of the group
		changed int
	}{
		{SameWidth, "width", "2,2 10x3  12,4 10x4  30,1 10x7  2,14 4x3  8,14 4x3", 2},
		{SameHeight, "height", "2,2 6x7  12,4 10x7  30,1 4x7  2,14 4x7  8,14 4x7", 3},
		{SameSize, "size", "2,2 10x7  12,4 10x7  30,1 10x7  2,14 4x7  8,14 4x7", 4},
	} {
		d, u, v, w, g1, g2, note, rule, link, all := scene()
		if got, want := sizes(u, v, w, g1, g2), "2,2 6x3  12,4 10x4  30,1 4x7  2,14 4x3  8,14 4x3"; got != want {
			t.Fatalf("at the start the boxes are %s, want %s", got, want)
		}
		done := d.Tidy(all, c.how)
		if got := sizes(u, v, w, g1, g2); got != c.want {
			t.Errorf("made the same %s, the boxes are %s, want %s\n%s", c.name, got, c.want, draw(d))
		}
		if want := (Tidied{Units: 4, Changed: c.changed}); done != want {
			t.Errorf("made the same %s: %+v, want %+v", c.name, done, want)
		}
		if note.At != (Point{40, 2}) || len(rule.Points) != 2 || rule.Points[1] != (Point{58, 6}) {
			t.Errorf("made the same %s, the text is at %v and the line is %v", c.name, note.At, rule.Points)
		}
		if link.Ends[0].Attach.Box != g1.ID() || link.Ends[1].Attach.Box != g2.ID() || len(link.Points) != 2 {
			t.Errorf("made the same %s, the line in the group is %v, %+v", c.name, link.Points, link.Ends)
		}
		if err := checkAttached(d); err != nil {
			t.Errorf("made the same %s: %v", c.name, err)
		}
		was := everything(d)
		if again := d.Tidy(all, c.how); again.Changed != 0 || everything(d) != was {
			t.Errorf("made the same %s a second time: %+v", c.name, again)
		}
	}

	// A box at the edge of the canvas grows as far as there is room.
	d, u, v, w, _, _, _, _, _, _ := scene()
	edge := mustBox(t, d, 54, 20, 4, 3, "")
	if done := d.Tidy([]Shape{u, v, w, edge}, SameWidth); done != (Tidied{Units: 4, Changed: 3, Short: 1}) {
		t.Errorf("with a box at the edge: %+v", done)
	}
	if got, want := sizes(u, v, w, edge), "2,2 10x3  12,4 10x4  30,1 10x7  54,20 6x3"; got != want {
		t.Errorf("with a box at the edge, the boxes are %s, want %s", got, want)
	}
}

// A connector that ran straight between two boxes is straight after they
// are tidied, where the sides it is on have a row in common: its ends
// slide along them. One that had a bend keeps its ends where they were.
func TestTidyKeepsStraightLinesStraight(t *testing.T) {
	d := New(60, 20)
	a := mustBox(t, d, 2, 1, 8, 4, "a")
	b := mustBox(t, d, 16, 2, 8, 7, "b")
	c := mustBox(t, d, 30, 6, 8, 5, "c")
	ab := mustLine(t, d, Point{9, 3}, Point{16, 3})
	bc := mustLine(t, d, Point{23, 7}, Point{30, 7})
	bent := mustLine(t, d, Point{23, 4}, Point{27, 4}, Point{27, 9}, Point{30, 9})
	if n := d.AttachLines(); n != 6 {
		t.Fatalf("AttachLines attached %d ends, want 6", n)
	}
	d.Tidy([]Shape{a, b, c}, AlignTop)
	wantDrawn(t, d, `

  ┌──────┐      ┌──────┐      ┌──────┐
  │  a   ├──────┤      ├──────┤      │
  │      │      │      ├───┐  │  c   │
  └──────┘      │  b   │   └──┤      │
                │      │      └──────┘
                │      │
                └──────┘
`)
	for _, l := range []*Line{ab, bc} {
		if len(l.Points) != 2 {
			t.Errorf("line %d is %v, want it straight", l.ID(), l.Points)
		}
	}
	if bent.Ends[0].Attach.Offset != 2 || bent.Ends[1].Attach.Offset != 3 {
		t.Errorf("the line with a bend has its ends at %d and %d of their sides, want 2 and 3 as before", bent.Ends[0].Attach.Offset, bent.Ends[1].Attach.Offset)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}

	// One above the other, it is a column that the sides have in common.
	d = New(60, 20)
	a = mustBox(t, d, 2, 1, 8, 3, "a")
	b = mustBox(t, d, 7, 7, 12, 3, "b")
	ab = mustLine(t, d, Point{8, 3}, Point{8, 7})
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	d.Tidy([]Shape{a, b}, AlignCentre)
	wantDrawn(t, d, `

      ┌──────┐
      │  a   │
      └──┬───┘
         │
         │
         │
    ┌────┴─────┐
    │    b     │
    └──────────┘
`)

	// Boxes with no row in common leave the line its step.
	d = New(60, 20)
	a = mustBox(t, d, 2, 1, 8, 3, "a")
	b = mustBox(t, d, 16, 1, 8, 3, "b")
	ab = mustLine(t, d, Point{9, 2}, Point{16, 2})
	c = mustBox(t, d, 30, 9, 8, 3, "c")
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("AttachLines attached %d ends, want 2", n)
	}
	d.Tidy([]Shape{b, c}, AlignBottom)
	if len(ab.Points) != 4 || ab.Ends[0].Attach.Box != a.ID() || ab.Ends[1].Attach.Box != b.ID() {
		t.Errorf("the line is %v, %+v: want it with a step, on both boxes", ab.Points, ab.Ends)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// A group goes as it is, lines and all: one of its lines that hangs from
// one of its boxes keeps its route, however roundabout, and one that is
// on a box outside the group stays on that box, its free end going along,
// as when the group is moved.
func TestTidyTakesTheLinesOfAGroupAlong(t *testing.T) {
	d := New(64, 24)
	api, note, tail, tie, out := moored(t, d, true)
	hook := mustLine(t, d, Point{12, 2}, Point{16, 2}, Point{16, 7}, Point{8, 7})
	if n := d.AttachLines(); n != 1 {
		t.Fatalf("AttachLines attached %d ends, want 1", n)
	}
	if _, err := d.Group([]Shape{api, hook}); err != nil {
		t.Fatal(err)
	}
	low := mustBox(t, d, 20, 16, 6, 3, "low")
	held := fmt.Sprint(tie.Points, tie.Ends)

	// The group is the box and the text, from row 1 to row 8; its bottom
	// goes to row 18, where the bottom of the other box is.
	if done := d.Tidy([]Shape{api, low}, AlignBottom); done != (Tidied{Units: 2, Changed: 1}) {
		t.Errorf("aligned at the bottom: %+v", done)
	}
	if got, want := where(api, note, low), "2,11 3,18 20,16"; got != want {
		t.Errorf("the shapes are at %s, want %s", got, want)
	}
	if got, want := fmt.Sprint(hook.Points), "[{12 12} {16 12} {16 17} {8 17}]"; got != want || hook.Ends[0].Attach.Box != api.ID() {
		t.Errorf("the line that hangs from the box is %s, on box %d; want %s, as it was drawn", got, hook.Ends[0].Attach.Box, want)
	}
	if tail.Points[0] != (Point{30, 13}) || tail.Ends[0].Attach.Box != 0 || tail.Ends[1].Attach.Box != out.ID() {
		t.Errorf("the line to the box outside is %v, %+v: want its free end at 30,13 and its other end on out", tail.Points, tail.Ends)
	}
	if got := fmt.Sprint(tie.Points, tie.Ends); got != held {
		t.Errorf("the line between two boxes outside is %s, want %s as it was", got, held)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// A box that cannot go all the way, because a line attached to it would
// have no cell left to leave it through, goes as far as it can, and the
// others go all the way.
func TestTidyAtTheEdgeOfTheCanvas(t *testing.T) {
	d := New(40, 16)
	a := mustBox(t, d, 0, 6, 6, 3, "a")
	b := mustBox(t, d, 10, 1, 6, 3, "b")
	c := mustBox(t, d, 20, 11, 6, 3, "c")
	// The line was drawn to go round the box it is on, so its end does not
	// turn to another side.
	tail := mustLine(t, d, Point{10, 2}, Point{8, 2}, Point{8, 5}, Point{20, 5})
	if n := d.AttachLines(); n != 1 {
		t.Fatalf("AttachLines attached %d ends, want 1", n)
	}
	if done := d.Tidy([]Shape{a, b, c}, AlignLeft); done != (Tidied{Units: 3, Changed: 2, Short: 1}) {
		t.Errorf("aligned on the left: %+v", done)
	}
	if got, want := where(a, b, c), "0,6 1,1 0,11"; got != want {
		t.Errorf("the boxes are at %s, want %s\n%s", got, want, draw(d))
	}
	if tail.Ends[0].Attach.Box != b.ID() {
		t.Errorf("the line came off its box: %+v", tail.Ends)
	}
	if err := checkAttached(d); err != nil {
		t.Error(err)
	}
}

// Whatever is tidied and however, every shape stays a shape on the canvas,
// every line stays on the boxes it was on, a group moves as one, what is
// locked or was not given stays where it is, and unless something had no
// room the shapes are in line, evenly spread or of one size afterwards,
// so that tidying them the same way again changes nothing.
func TestRandomTidying(t *testing.T) { seeds.Each(t, 4, randomTidying) }

func randomTidying(t *testing.T, rng *rand.Rand) {
	sides := []Dir{North, East, South, West}
	var changed, short, groups, locks, straight, each [SameSize + 1]int
	slid := 0 // lines that were straight and still are because their ends slid
	for round := 0; round < 400; round++ {
		d := New(30+rng.Intn(50), 14+rng.Intn(20))
		var boxes []*Box
		for i := 2 + rng.Intn(6); i > 0; i-- {
			w, h := 2+rng.Intn(10), 2+rng.Intn(6)
			if b, err := d.AddBox(Rect{rng.Intn(d.w - w + 1), rng.Intn(d.h - h + 1), w, h}); err == nil {
				boxes = append(boxes, b)
			}
		}
		for i := rng.Intn(7); i > 0; i-- {
			a := boxes[rng.Intn(len(boxes))]
			from := Attach{Box: a.id, Side: sides[rng.Intn(4)], Inside: rng.Intn(8) == 0}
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
				to := Attach{Box: b.id, Side: sides[rng.Intn(4)], Inside: rng.Intn(8) == 0}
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
		// Lines straight across from one box to the next, where there are
		// two with a row in common.
		for _, a := range boxes {
			for _, b := range boxes {
				first, last := max(a.Rect.Y, b.Rect.Y)+1, min(a.Rect.Bottom(), b.Rect.Bottom())-1
				if a.Rect.Right()+1 < b.Rect.X && first <= last && rng.Intn(2) == 0 {
					y := first + rng.Intn(last-first+1)
					if l, err := d.AddLine(Point{a.Rect.Right(), y}, Point{b.Rect.X, y}); err == nil {
						l.Ends[0].Attach, l.Ends[1].Attach = attachAt(a, East, false, l.Points[0]), attachAt(b, West, false, l.Points[1])
					}
				}
			}
		}
		for i := rng.Intn(4); i > 0; i-- {
			d.AddText(Point{rng.Intn(d.w - 4), rng.Intn(d.h)}, "text")
			from := Point{rng.Intn(d.w), rng.Intn(d.h)}
			d.AddLine(from, Point{rng.Intn(d.w), from.Y})
		}
		for i := rng.Intn(4); i > 0; i-- {
			var some []Shape
			for _, s := range d.Shapes() {
				if rng.Intn(4) == 0 {
					some = append(some, s)
				}
			}
			d.Group(some)
		}
		if rng.Intn(3) == 0 {
			d.Lock([]Shape{d.Shapes()[rng.Intn(len(d.Shapes()))]}, true)
		}
		if err := checkAttached(d); err != nil {
			t.Fatalf("round %d, at the start: %v", round, err)
		}

		for step := 0; step < 6; step++ {
			var shapes []Shape
			for _, s := range d.Shapes() {
				if rng.Intn(3) > 0 {
					shapes = append(shapes, s)
				}
			}
			how := Tidy(rng.Intn(int(SameSize) + 1))
			before := draw(d)
			fail := func(format string, a ...any) {
				t.Helper()
				t.Fatalf("round %d, step %d, way %d of %s: %s\nbefore:\n%s\nafter:\n%s", round, step, how, idsOf(shapes), fmt.Sprintf(format, a...), before, draw(d))
			}

			units := d.units(shapes)
			in := map[ID]int{} // the unit each shape is in
			for i, u := range units {
				for _, s := range u.shapes {
					in[s.ID()] = i + 1
				}
				if len(u.shapes) > 1 {
					groups[how]++
				}
			}
			was, ends := map[ID]Rect{}, map[ID][2]ID{}
			lines, offsets := map[ID]int{}, map[ID][2]int{} // how many points each line has, and where on their sides its ends are
			for _, s := range d.Shapes() {
				was[s.ID()] = extent(s)
				if l, ok := s.(*Line); ok {
					lines[l.id], offsets[l.id] = len(l.Points), [2]int{l.Ends[0].Attach.Offset, l.Ends[1].Attach.Offset}
					ends[l.id] = [2]ID{l.Ends[0].Attach.Box, l.Ends[1].Attach.Box}
					if len(l.Points) == 2 && ends[l.id][0] != 0 && ends[l.id][1] != 0 {
						straight[how]++
					}
				}
				if d.Locked(s) {
					locks[how]++
				}
			}

			done := d.Tidy(shapes, how)
			each[how]++
			if done.Changed > 0 {
				changed[how]++
			}
			if done.Short > 0 {
				short[how]++
			}
			if done.Changed == 0 && draw(d) != before {
				fail("nothing was changed, it says, and the drawing is another")
			}
			for _, s := range d.Shapes() {
				if err := d.check(s); err != nil {
					fail("shape %d: %v", s.ID(), err)
				}
				l, isLine := s.(*Line)
				if isLine && ends[l.id] != [2]ID{l.Ends[0].Attach.Box, l.Ends[1].Attach.Box} {
					fail("line %d was on boxes %v and is on %d and %d", l.id, ends[l.id], l.Ends[0].Attach.Box, l.Ends[1].Attach.Box)
				}
				if isLine && (ends[l.id][0] != 0 || ends[l.id][1] != 0) {
					// A connector goes where its boxes take it.
					if lines[l.id] == 2 && len(l.Points) == 2 && offsets[l.id] != [2]int{l.Ends[0].Attach.Offset, l.Ends[1].Attach.Offset} {
						slid++
					}
					continue
				}
				if now := extent(s); in[s.ID()] == 0 && now != was[s.ID()] {
					fail("shape %d is locked or was not given, and went from %+v to %+v", s.ID(), was[s.ID()], now)
				} else if !how.sizes() && (now.W != was[s.ID()].W || now.H != was[s.ID()].H) {
					fail("shape %d changed its size from %+v to %+v", s.ID(), was[s.ID()], now)
				}
			}
			if err := checkAttached(d); err != nil {
				fail("%v", err)
			}
			if err := checkGroups(d); err != nil {
				fail("%v", err)
			}
			after := d.units(shapes)
			if len(after) != len(units) {
				fail("there were %d units and are %d", len(units), len(after))
			}
			for i, u := range after {
				// A unit moves as one.
				dx, dy := u.area.X-units[i].area.X, u.area.Y-units[i].area.Y
				for _, s := range u.body {
					if now := extent(s); !how.sizes() && (now.X-was[s.ID()].X != dx || now.Y-was[s.ID()].Y != dy) {
						fail("shape %d went from %+v to %+v, and what it is grouped with by %d,%d", s.ID(), was[s.ID()], now, dx, dy)
					}
				}
				if how.sizes() && (dx != 0 || dy != 0) {
					fail("the top left corner of unit %d went from %+v to %+v", i, units[i].area, u.area)
				}
			}
			if done.Short > 0 || len(units) < how.Needs() {
				continue
			}

			// What it was for.
			all := units[0].area
			for _, u := range units[1:] {
				all = union(all, u.area)
			}
			w, h, widest, tallest := 0, 0, 0, 0
			for i, u := range units {
				if u.sized {
					w, h = max(w, u.area.W), max(h, u.area.H)
				}
				if u.area.W > units[widest].area.W {
					widest = i
				}
				if u.area.H > units[tallest].area.H {
					tallest = i
				}
			}
			for i, u := range after {
				ok := true
				switch how {
				case AlignLeft:
					ok = u.area.X == all.X
				case AlignRight:
					ok = u.area.Right() == all.Right()
				case AlignTop:
					ok = u.area.Y == all.Y
				case AlignBottom:
					ok = u.area.Bottom() == all.Bottom()
				case AlignCentre:
					// In half cells: none is further left than a whole one.
					off := 2*u.area.X + u.area.W - (2*all.X + all.W)
					ok = off <= 0 && off >= -2 && u.area.X >= after[widest].area.X && u.area.Right() <= after[widest].area.Right()
				case AlignMiddle:
					off := 2*u.area.Y + u.area.H - (2*all.Y + all.H)
					ok = off <= 0 && off >= -2 && u.area.Y >= after[tallest].area.Y && u.area.Bottom() <= after[tallest].area.Bottom()
				case SameWidth:
					ok = !u.sized || u.area.W == w
				case SameHeight:
					ok = !u.sized || u.area.H == h
				case SameSize:
					ok = !u.sized || (u.area.W == w && u.area.H == h)
				}
				if !ok {
					fail("unit %d is at %+v, of all in %+v, the largest %dx%d", i, u.area, all, w, h)
				}
			}
			if how == SpreadAcross || how == SpreadDown {
				key := func(r Rect) (start, length int) {
					if how == SpreadDown {
						return r.Y, r.H
					}
					return r.X, r.W
				}
				order := make([]int, len(units))
				for i := range order {
					order[i] = i
				}
				// As Tidy takes them: by their middles as they were.
				for i := 1; i < len(order); i++ {
					for j := i; j > 0; j-- {
						s, n := key(units[order[j]].area)
						ps, pn := key(units[order[j-1]].area)
						if 2*ps+pn <= 2*s+n {
							break
						}
						order[j], order[j-1] = order[j-1], order[j]
					}
				}
				first, last := order[0], order[len(order)-1]
				if after[first].area != units[first].area || after[last].area != units[last].area {
					fail("the first or the last of them moved")
				}
				least, most := 1<<30, -1<<30
				for i := 1; i < len(order); i++ {
					s, _ := key(after[order[i]].area)
					ps, pn := key(after[order[i-1]].area)
					least, most = min(least, s-ps-pn), max(most, s-ps-pn)
				}
				if most-least > 1 {
					fail("the gaps are from %d to %d", least, most)
				}
				if least < 0 {
					continue // overlapping, they may be in another order now
				}
			}
			now := everything(d)
			if again := d.Tidy(shapes, how); again.Changed != 0 || everything(d) != now {
				fail("tidied the same way again, %+v", again)
			}
		}
	}
	for how := AlignLeft; how <= SameSize; how++ {
		if changed[how] < 20 || groups[how] < 20 || locks[how] < 20 || straight[how] < 20 {
			t.Errorf("way %d was tried %d times and changed something %d times, with %d groups, %d locked shapes and %d straight connectors about: hardly tried",
				how, each[how], changed[how], groups[how], locks[how], straight[how])
		}
	}
	total := 0
	for _, n := range short {
		total += n
	}
	if total < 10 {
		t.Errorf("something had no room %d times, so that was hardly tried", total)
	}
	if slid < 25 {
		t.Errorf("a straight line had its ends slid to stay straight %d times, so that was hardly tried", slid)
	}
	t.Logf("tried %v, changed %v, with groups %v, with locked shapes %v, with straight connectors %v, short %v, straight lines kept straight by sliding %d", each, changed, groups, locks, straight, short, slid)
}
