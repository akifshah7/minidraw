package lang

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"minidraw/internal/diagram"
)

const shop = `# the shop, as it is today

box web    "Web shop"
box api    "API server"   # one process
box db     "orders\ndatabase"
box cache
	box quoted "say \"hi\" \\ #1"
box größe  "受注 📦"
box _2     ""
box order-service
box auth-gw "auth\ngateway"
`

// arrows goes after shop: arrows between its boxes.
const arrows = `
web -> api
api -> db
	api -> cache   # twice a day
db -> web
auth-gw   ->   order-service
`

func TestParse(t *testing.T) {
	want := []Box{
		{"web", "Web shop", 3},
		{"api", "API server", 4},
		{"db", "orders\ndatabase", 5},
		{"cache", "cache", 6},
		{"quoted", `say "hi" \ #1`, 7},
		{"größe", "受注 📦", 8},
		{"_2", "", 9},
		{"order-service", "order-service", 10},
		{"auth-gw", "auth\ngateway", 11},
	}
	for name, text := range map[string]string{
		"as written":             shop,
		"with Windows line ends": strings.ReplaceAll(shop, "\n", "\r\n"),
		"with a byte order mark": "\ufeff" + shop,
		"with no last new line":  strings.TrimSuffix(shop, "\n"),
		"with spaces at the end": strings.ReplaceAll(shop, "\n", " \t\n"),
	} {
		d, err := Parse([]byte(text))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !reflect.DeepEqual(d.Boxes, want) || d.Arrows != nil {
			t.Errorf("%s: the boxes are\n%+v\nwant\n%+v\nand the arrows %+v, want none", name, d.Boxes, want, d.Arrows)
		}
	}
}

func TestParseArrows(t *testing.T) {
	want := []Arrow{
		{"web", "api", 13},
		{"api", "db", 14},
		{"api", "cache", 15},
		{"db", "web", 16},
		{"auth-gw", "order-service", 17},
	}
	d, err := Parse([]byte(shop + arrows))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.Arrows, want) || len(d.Boxes) != 9 {
		t.Errorf("%d boxes and the arrows\n%+v\nwant 9 and\n%+v", len(d.Boxes), d.Arrows, want)
	}

	// An arrow may come before its boxes, and be the first thing there is.
	d, err = Parse([]byte("a -> b-2\nbox b-2\n# and\nb-2 -> a\nbox a \"A\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []Arrow{{"a", "b-2", 1}, {"b-2", "a", 4}}; !reflect.DeepEqual(d.Arrows, want) || len(d.Boxes) != 2 || d.Boxes[0].Name != "b-2" {
		t.Errorf("the boxes are %+v and the arrows %+v, want %+v", d.Boxes, d.Arrows, want)
	}
}

// Whatever is not a description is refused with the line and what was
// expected there, and nothing is passed over.
func TestParseRefuses(t *testing.T) {
	const neither = `not a minidraw drawing or a description of one: it begins with neither "minidraw 1" nor "box" nor an arrow`
	tests := []struct {
		name, text string
		line       int
		want       string
	}{
		{"some other text", "remember the milk\n", 1, neither},
		{"some other text after a comment", "# Notes\n\nremember the milk\n", 3, neither},
		{"a binary file", "\x89PNG\r\n\x1a\n\x00\x00", 1, neither},
		{"a drawing without its first line", "canvas 400x200\n\nbox 1 at 2,1 size 12x5\nend\n", 1, neither},
		{"a first word that only begins with box", "boxes a\n", 1, neither},
		{"a quote where the first word should be", `"a" box` + "\n", 1, neither},
		{"nothing but comments", "# one\n  # two\n", 0, "a description with no box in it: there is nothing but comments"},
		{"nothing at all", "", 0, "a description with no box in it"},
		{"the line of a box in a drawing", "box 1 at 2,1 size 12x5 label \"api\"\n", 1, `"1" cannot be the name of a box: a name is made of letters, digits, _ and - and begins with a letter or _`},
		{"another statement", "box a\nline a b\n", 2, `expected a box (box NAME) or an arrow (NAME -> NAME), found "line"`},
		{"a label with no box", "box a\n\"A\"\n", 2, `expected a box (box NAME) or an arrow (NAME -> NAME), found the text "A"`},
		{"a name with nothing after it", "box a\na\n", 2, `expected a box (box NAME) or an arrow (NAME -> NAME), found "a"`},
		{"no name", "box a\nbox\n", 2, "expected the name of the box, found the end of the line"},
		{"no name before a comment", "box # a\n", 1, "expected the name of the box, found the end of the line"},
		{"a label and no name", "box \"API\"\n", 1, `expected the name of the box, found the text "API"`},
		{"a name with a dot", "box api.server\n", 1, `"api.server" cannot be the name of a box`},
		{"a name that begins with a hyphen", "box -service\n", 1, `"-service" cannot be the name of a box: a name is made of letters, digits, _ and - and begins with a letter or _`},
		{"an arrow for a name", "box ->\n", 1, `"->" cannot be the name of a box`},
		{"an arrow in a name", "box web->order-service\n", 1, `"web->order-service" is one word: an arrow has a space on either side of it, as in  web -> api`},
		{"an arrow to no box", "box a\na -> b\n", 2, `there is no box "b": a box that an arrow names has a line of its own, box b`},
		{"an arrow from no box", "box b\n# so\nab -> b\n", 3, `there is no box "ab": a box that an arrow names has a line of its own, box ab`},
		{"an arrow and no boxes", "see -> below\n", 1, `there is no box "see"`},
		{"an arrow with no spaces around it", "box a\nbox b\na->b\n", 3, `"a->b" is one word: an arrow has a space on either side of it, as in  web -> api`},
		{"an arrow with a space before it only", "box a\nbox b\na ->b\n", 3, `"->b" is one word: an arrow has a space on either side of it`},
		{"an arrow with a space after it only", "box a\nbox b\na-> b\n", 3, `"a->" is one word: an arrow has a space on either side of it`},
		{"an arrow to nothing", "box a\na ->\n", 2, "expected the name of the box the arrow goes to, found the end of the line"},
		{"an arrow to a label", "box a\nbox b\na -> \"b\"\n", 3, `expected the name of the box the arrow goes to, found the text "b"`},
		{"an arrow from a label", "box a\nbox b\n\"a\" -> b\n", 3, `expected the name of a box before "->", found the text "a"`},
		{"an arrow from nothing", "box a\n-> a\n", 2, `expected a box (box NAME) or an arrow (NAME -> NAME), found "->"`},
		{"an arrow with a label", "box a\nbox b\na -> b \"reads\"\n", 3, `expected the end of the line, found the text "reads"`},
		{"arrows in a row", "box a\nbox b\nbox c\na -> b -> c\n", 4, `expected the end of the line, found "->"`},
		{"an arrow back to its own box", "box a\na -> a\n", 2, `an arrow goes from one box to another, and this one comes back to "a"`},
		{"an arrow twice", "box a\nbox b\na -> b\nb -> a\na -> b\n", 5, `there is an arrow from "a" to "b" on line 3 already`},
		{"an arrow with no spaces to begin with", "a->b\nbox a\nbox b\n", 1, `"a->b" is one word: an arrow has a space on either side of it`},
		{"a longer arrow", "box a\nbox b\na --> b\n", 3, `expected a box (box NAME) or an arrow (NAME -> NAME), found "a"`},
		{"an arrow the other way", "box a\nbox b\na <- b\n", 3, `expected a box (box NAME) or an arrow (NAME -> NAME), found "a"`},
		{"a line with no head", "box a\nbox b\na -- b\n", 3, `expected a box (box NAME) or an arrow (NAME -> NAME), found "a"`},
		{"a hyphen that is not the one on the keyboard", "box order\u2013service\n", 1, `"order–service" cannot be the name of a box`},
		{"a name with a # in it", "box a#b\n", 1, `"a#b" cannot be the name of a box`},
		{"a name that is the keyword", "box box \"Box\"\n", 1, `"box" cannot be the name of a box: it is a word of the language`},
		{"a name of a letter that does not show by itself", "box \u11a8\n", 1, `"?" cannot be the name of a box: character U+11A8 has nothing before it to go on`},
		{"a name used twice", "box a\n# and\nbox b\nbox a \"again\"\n", 4, `there is a box "a" on line 1 already`},
		{"a label without quotes", "box a API\n", 1, `expected the label of box "a" between " and ", found "API"`},
		{"two labels", "box a \"A\" \"B\"\n", 1, `expected the end of the line, found the text "B"`},
		{"a word after the label", "box a \"A\" wide\n", 1, `expected the end of the line, found "wide"`},
		{"a label that is not closed", "box a \"A\n", 1, `the text that starts with "A has no closing "`},
		{"a label closed inside a word", "box a \"A\"B\n", 1, `expected a space after the closing ", found "B"`},
		{"an escape that means nothing", `box a "A\tB"` + "\n", 1, `\t means nothing here`},
		{"a tab in a label", "box a \"A\tB\"\n", 1, `box "a": in its label, character '\t' cannot be shown`},
		{"a line that is not text", "box a\nbox b \"\xff\"\n", 2, "this line is not text (not valid UTF-8)"},
		{"a very long name", "box " + strings.Repeat("a.", 400) + "\n", 1, `"a.a.a.a.a.a.a.a.a.a.a.a.…" cannot be the name of a box`},
	}
	for _, tt := range tests {
		d, err := Parse([]byte(tt.text))
		var fe *diagram.FormatError
		switch {
		case err == nil:
			t.Errorf("%s: read as %+v", tt.name, d.Boxes)
		case d != nil || !errors.As(err, &fe):
			t.Errorf("%s: %v (%T) with description %v", tt.name, err, err, d)
		case fe.Line != tt.line || !strings.Contains(fe.Msg, tt.want):
			t.Errorf("%s:\n got line %d: %s\nwant line %d: %s", tt.name, fe.Line, fe.Msg, tt.line, tt.want)
		}
	}
}

func mustDraw(t *testing.T, text string) *diagram.Document {
	t.Helper()
	d, err := Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := d.Drawing()
	if err != nil {
		t.Fatal(err)
	}
	if err := check(d, doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// layersOf works out again, the long way round, what layers says: the
// layer of each box, and which of the arrows point up. An arrow points up
// if the arrows before it that do not themselves point up lead from the
// box it goes to back to the box it comes from. Any other arrow puts the
// box it goes to in a layer below the box it comes from, and a box is in
// the first layer that all of those leave it.
func layersOf(d *Description) (layer []int, up []bool) {
	index := map[string]int{}
	for i, b := range d.Boxes {
		index[b.Name] = i
	}
	down := map[int][]int{}
	var leads func(at, to int, seen map[int]bool) bool
	leads = func(at, to int, seen map[int]bool) bool {
		if at == to {
			return true
		}
		if seen[at] {
			return false
		}
		seen[at] = true
		return slices.ContainsFunc(down[at], func(next int) bool { return leads(next, to, seen) })
	}
	up = make([]bool, len(d.Arrows))
	for n, a := range d.Arrows {
		from, to := index[a.From], index[a.To]
		if up[n] = leads(to, from, map[int]bool{}); !up[n] {
			down[from] = append(down[from], to)
		}
	}
	layer = make([]int, len(d.Boxes))
	for moved := true; moved; {
		moved = false
		for from, tos := range down {
			for _, to := range tos {
				if layer[to] <= layer[from] {
					layer[to], moved = layer[from]+1, true
				}
			}
		}
	}
	return layer, up
}

// check reports what is wrong with the drawing made from d: its boxes are
// those of d in the same order, each on the canvas, in the row of its
// layer, clear of the others and showing its whole label, after them
// comes a connector for each of its arrows, from the one box to the other
// with a head on that one, a box is below the boxes that point at it, and
// the drawing can be saved and opened.
func check(d *Description, doc *diagram.Document) error {
	boxes, shapes := doc.Boxes(), doc.Shapes()
	if len(boxes) != len(d.Boxes) || len(shapes) != len(boxes)+len(d.Arrows) {
		return fmt.Errorf("%d boxes among %d shapes, want %d boxes and %d lines", len(boxes), len(shapes), len(d.Boxes), len(d.Arrows))
	}
	drawn := map[[2]string]bool{}
	for i, s := range shapes {
		if i < len(boxes) {
			if s != diagram.Shape(boxes[i]) {
				return fmt.Errorf("shape %d is not a box: the boxes come first", i+1)
			}
			continue
		}
		l, ok := s.(*diagram.Line)
		if !ok {
			return fmt.Errorf("shape %d is %T, want a line", i+1, s)
		}
		var names [2]string
		for e, end := range l.Ends {
			b := doc.Box(end.Attach.Box)
			at := l.Points[e*(len(l.Points)-1)]
			switch {
			case b == nil || end.Attach.Inside:
				return fmt.Errorf("line %d %v: end %d is attached as %+v", l.ID(), l.Points, e, end.Attach)
			case end.Arrow != (e == 1):
				return fmt.Errorf("line %d %v: the arrow heads are %v and %v", l.ID(), l.Points, l.Ends[0].Arrow, l.Ends[1].Arrow)
			case end.Attach.Cell(b) != at || !b.OnEdge(at):
				return fmt.Errorf("line %d %v: end %d is not where it is attached to box %+v", l.ID(), l.Points, e, b.Rect)
			}
			names[e] = d.Boxes[b.ID()-1].Name
		}
		if drawn[names] {
			return fmt.Errorf("there are two lines from %q to %q", names[0], names[1])
		}
		drawn[names] = true
	}
	for _, a := range d.Arrows {
		if !drawn[[2]string{a.From, a.To}] {
			return fmt.Errorf("there is no line from %q to %q", a.From, a.To)
		}
	}
	if c := doc.Bounds(); c.W != CanvasW || c.H < CanvasH || c.H > diagram.MaxSide {
		return fmt.Errorf("the canvas is %dx%d", c.W, c.H)
	}
	for i, b := range boxes {
		name := fmt.Sprintf("box %q", d.Boxes[i].Name)
		switch {
		case b.ID() != diagram.ID(i+1):
			return fmt.Errorf("%s has the number %d, want %d", name, b.ID(), i+1)
		case b.Label != d.Boxes[i].Label:
			return fmt.Errorf("%s is labelled %q, want %q", name, b.Label, d.Boxes[i].Label)
		case b.Style != diagram.Single || b.Locked() || b.Group() != 0:
			return fmt.Errorf("%s is not a plain box: %+v", name, b)
		case !doc.Bounds().ContainsRect(b.Rect):
			return fmt.Errorf("%s is at %+v, off the canvas of %+v", name, b.Rect, doc.Bounds())
		case b.Rect.X < marginX || b.Rect.Y < marginY || b.Rect.W > maxBoxW:
			return fmt.Errorf("%s is at %+v", name, b.Rect)
		}
		if cut := b.LabelLayout(0, 0).Cut(); cut != "" {
			return fmt.Errorf("%s at %+v does not show %q of its label", name, b.Rect, cut)
		}
	}

	// A box is below the boxes that point at it, but for the arrows that
	// close a circle, which point up.
	layer, up := layersOf(d)
	index := map[string]int{}
	for i, b := range d.Boxes {
		index[b.Name] = i
	}
	for n, a := range d.Arrows {
		from, to := boxes[index[a.From]].Rect, boxes[index[a.To]].Rect
		switch {
		case !up[n] && to.Y <= from.Bottom()+gapY:
			return fmt.Errorf("line %d: box %q at %+v is not below box %q at %+v, which points at it", a.Line, a.To, to, a.From, from)
		case up[n] && from.Y <= to.Bottom()+gapY:
			return fmt.Errorf("line %d: box %q at %+v is not below box %q at %+v: the arrow closes a circle and points up", a.Line, a.From, from, a.To, to)
		}
	}

	// The boxes in the order they are put down in: layer after layer, and
	// those of a layer as they are written. Each is the next of its row,
	// or the first of the row after it, which is under the tallest box of
	// that one, so a box that is clear of the one before it is clear of
	// them all.
	order := make([]int, len(boxes))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return layer[i] - layer[j] })
	type span struct{ left, right int }
	spans := map[int]*span{}
	bottom := 0
	for n, i := range order {
		b, name := boxes[i].Rect, fmt.Sprintf("box %q in layer %d", d.Boxes[i].Name, layer[i])
		in := spans[layer[i]]
		if in == nil {
			in = &span{b.X, b.Right()}
			spans[layer[i]] = in
			if want := bottom + 1 + gapY; n == 0 && b.Y != marginY || n > 0 && b.Y != want {
				return fmt.Errorf("%s is at %+v: the first of its layer, after a row that ends on row %d", name, b, bottom)
			}
			bottom = b.Bottom()
			continue
		}
		prev, shift := boxes[order[n-1]].Rect, in.left-marginX
		switch {
		case b.Y == prev.Y && b.X == prev.Right()+1+gapX && b.Right()+1-shift <= rowEnd:
			bottom = max(bottom, b.Bottom())
		case b.Y == bottom+1+gapY && b.X == in.left && prev.Right()+1+gapX+b.W-shift > rowEnd:
			bottom = b.Bottom()
		default:
			return fmt.Errorf("%s is at %+v, after a box at %+v in a row that ends on row %d", name, b, prev, bottom)
		}
		in.right = max(in.right, b.Right())
	}
	// The widest layer begins at the margin, and the others have their
	// middles where it has.
	widest := 0
	for _, in := range spans {
		widest = max(widest, in.right-in.left+1)
	}
	for l, in := range spans {
		if want := marginX + (widest-(in.right-in.left+1))/2; in.left != want {
			return fmt.Errorf("layer %d begins at column %d and ends at %d, want it to begin at %d: the widest layer has %d columns", l, in.left, in.right, want, widest)
		}
	}
	for n, i := range order {
		for _, o := range order[max(n-40, 0):n] {
			r := boxes[o].Rect
			if boxes[i].Rect.Overlaps(diagram.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}) {
				return fmt.Errorf("box %q at %+v touches the box at %+v", d.Boxes[i].Name, boxes[i].Rect, boxes[o].Rect)
			}
		}
	}
	file := doc.Encode()
	if !bytes.HasPrefix(file, []byte("minidraw 1\n")) {
		return fmt.Errorf("the drawing is not format 1:\n%.40s", file)
	}
	back, err := diagram.Decode(file)
	if err != nil {
		return fmt.Errorf("the drawing does not open again: %v", err)
	}
	if !bytes.Equal(back.Encode(), file) {
		return errors.New("the drawing opens again as another")
	}
	return nil
}

// A box is in the layer under the lowest of the boxes that point at it,
// and in the first if none does. An arrow that closes a circle of the
// arrows written before it points up, and puts no box under another.
func TestLayers(t *testing.T) {
	for _, tt := range []struct {
		name, arrows string
		want         string // the layer of a, b, c, d and e
	}{
		{"no arrows", "", "00000"},
		{"a row of them", "a -> b\nb -> c\nc -> d\nd -> e", "01234"},
		{"written backwards", "d -> e\nc -> d\nb -> c\na -> b", "01234"},
		{"the other way", "e -> d\nd -> c\nc -> b\nb -> a", "43210"},
		{"one to many", "a -> b\na -> c\na -> d", "01110"},
		{"many to one", "a -> d\nb -> d\nc -> d", "00010"},
		{"the longest way counts", "a -> b\nb -> c\na -> c", "01200"},
		{"and so it does when written first", "a -> c\na -> b\nb -> c", "01200"},
		{"two ways of different lengths", "a -> b\nb -> c\nc -> e\na -> d\nd -> e", "01213"},
		{"two diagrams in one", "a -> b\nc -> d\nd -> e", "01012"},
		{"there and back", "a -> b\nb -> a", "01000"},
		{"back and there", "b -> a\na -> b", "10000"},
		{"a circle", "a -> b\nb -> c\nc -> a", "01200"},
		{"a circle closed by another arrow", "b -> c\nc -> a\na -> b", "20100"},
		{"a circle with a way out", "a -> b\nb -> c\nc -> a\nc -> d\ne -> a", "12340"},
		{"an arrow up puts no box lower", "a -> b\nb -> c\nc -> a\nd -> c", "01200"},
		{"two circles through one box", "a -> b\nb -> a\nb -> c\nc -> a\nc -> d\nd -> b", "01230"},
		{"up, since an arrow up does not count", "a -> b\nb -> c\nc -> a\na -> d\nd -> c", "01210"},
	} {
		d, err := Parse([]byte("box a\nbox b\nbox c\nbox d\nbox e\n" + tt.arrows))
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		got := ""
		for _, l := range d.layers() {
			got += fmt.Sprint(l)
		}
		if got != tt.want {
			t.Errorf("%s: the layers of a to e are %s, want %s", tt.name, got, tt.want)
		}
		if other, _ := layersOf(d); !reflect.DeepEqual(other, d.layers()) {
			t.Errorf("%s: the layers are %v, and %v worked out the long way", tt.name, d.layers(), other)
		}
		mustDraw(t, "box a\nbox b\nbox c\nbox d\nbox e\n"+tt.arrows)
	}
}

// The boxes are in layers from the top down, each box below the boxes
// that point at it and the boxes that nothing points at in the first, and
// the arrows are connectors between them: straight down where the one box
// is above the other, round the boxes in the way where it is not. The
// arrow from db to web closes a circle, so it is the one that points up.
func TestDrawing(t *testing.T) {
	doc := mustDraw(t, shop+arrows)
	const want = `
┌──────────┐    ┌───────────────┐    ┌─────────┐    ┌──┐    ┌─────────┐
│ Web shop │    │ say "hi" \ #1 │    │ 受注 📦 │    │  │    │  auth   │
└─────┬────┘    └───────────────┘    └─────────┘    └──┘    │ gateway │
     ▲│                                                     └────┬────┘
     ││                                                          │
     ││                                                          │
     ││                                                          │
     ││                                                          │
     ││           ┌────────────┐    ┌───────────────┐            │
     │└──────────►│ API server ├───┐│ order-service │◄───────────┘
     │            └────────┬───┘   │└───────────────┘
     │                     │       │
     │                     │       │
     │                     │       │
     │                     ▼       │
     │                 ┌──────────┐│   ┌───────┐
     │                 │  orders  │└──►│ cache │
     └─────────────────┤ database │    └───────┘
                       └──────────┘
`
	if got := "\n" + diagram.PlainText(doc.Shapes(), false); got != want {
		t.Errorf("the drawing is\n%s\nwant\n%s", got, want)
	}
	first := doc.Boxes()[0].Rect
	if want := (diagram.Rect{X: 2, Y: 1, W: 12, H: 3}); first != want {
		t.Errorf("the first box is at %+v, want %+v", first, want)
	}
	if c := doc.Bounds(); c.W != 400 || c.H != 200 {
		t.Errorf("the canvas is %dx%d, want that of a new drawing, 400x200", c.W, c.H)
	}
}

// With no arrows nothing points at any box, so they are all in the first
// layer: one row, in the order they are written in.
func TestDrawingWithoutArrows(t *testing.T) {
	doc := mustDraw(t, shop)
	const want = `
┌──────────┐    ┌────────────┐    ┌──────────┐    ┌───────┐    ┌───────────────┐    ┌─────────┐    ┌──┐    ┌───────────────┐    ┌─────────┐
│ Web shop │    │ API server │    │  orders  │    │ cache │    │ say "hi" \ #1 │    │ 受注 📦 │    │  │    │ order-service │    │  auth   │
└──────────┘    └────────────┘    │ database │    └───────┘    └───────────────┘    └─────────┘    └──┘    └───────────────┘    │ gateway │
                                  └──────────┘                                                                                  └─────────┘
`
	if got := "\n" + diagram.PlainText(doc.Shapes(), false); got != want {
		t.Errorf("the drawing is\n%s\nwant\n%s", got, want)
	}
}

// The widest layer begins at the margin and the others have their middles
// where it has: a box with three under it is above the second of them.
func TestDrawingCentresTheLayers(t *testing.T) {
	doc := mustDraw(t, `box lb "Load balancer"
box web-1 "web 1"
box web-2 "web 2"
box web-3 "web 3"
box db "database"
box cache
lb -> web-1
lb -> web-2
lb -> web-3
web-1 -> db
web-2 -> db
web-3 -> db
web-2 -> cache
`)
	const want = `
         ┌───────────────┐
    ┌────┤ Load balancer ├────┐
    │    └───────┬───────┘    │
    │            │            │
    │            │            │
    │            │            │
    ▼            ▼            ▼
┌───────┐    ┌───────┐    ┌───────┐
│ web 1 │    │ web 2 ├───┐│ web 3 │
└─────┬─┘    └┬──────┘   │└───┬───┘
      │       │          │    │
      │    ┌──│──────────│────┘
      │    │  │          │
      ▼    ▼  ▼          ▼
     ┌──────────┐    ┌───────┐
     │ database │    │ cache │
     └──────────┘    └───────┘
`
	if got := "\n" + diagram.PlainText(doc.Shapes(), false); got != want {
		t.Errorf("the drawing is\n%s\nwant\n%s", got, want)
	}
	for i, want := range []diagram.Rect{
		{X: 11, Y: 1, W: 17, H: 3},
		{X: 2, Y: 8, W: 9, H: 3}, {X: 15, Y: 8, W: 9, H: 3}, {X: 28, Y: 8, W: 9, H: 3},
		{X: 7, Y: 15, W: 12, H: 3}, {X: 23, Y: 15, W: 9, H: 3},
	} {
		if got := doc.Boxes()[i].Rect; got != want {
			t.Errorf("box %d is at %+v, want %+v", i+1, got, want)
		}
	}
}

// The arrows that are straight lines have their places first, whatever
// the order they are written in: an arrow that has to go round does not
// take a cell on the side of a box that a straight one needs. The first
// box here has two cells on its lower side, for the arrow down to the box
// under it and the arrow back up.
func TestDrawingStraightArrowsFirst(t *testing.T) {
	const boxes = `box hub ""
box data
box idle
box l
`
	const want = `
┌──┐    ┌──────┐
│  ├──┐ │ idle │
└┬─┘  │ └──────┘
 │▲   │
 ││   └───────┐
 ││           │
 ▼│           ▼
┌─┴────┐    ┌───┐
│ data │    │ l │
└──────┘    └───┘
`
	for _, arrows := range []string{"hub -> data\nhub -> l\ndata -> hub\n", "hub -> l\nhub -> data\ndata -> hub\n", "hub -> data\ndata -> hub\nhub -> l\n"} {
		doc := mustDraw(t, boxes+arrows)
		if got := "\n" + diagram.PlainText(doc.Shapes(), false); got != want {
			t.Errorf("%q: the drawing is\n%s\nwant\n%s", arrows, got, want)
		}
	}
}

// A label with a line too long for a box as wide as a screen is broken
// into rows by its box, which is as high as the label needs.
func TestDrawingBreaksALongLabel(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("all work and no play ", 9))
	doc := mustDraw(t, "box a\nbox long \""+long+"\"\nbox b\nbox word \""+strings.Repeat("w", 200)+"\"\na -> long\nlong -> b\nb -> word\n")
	boxes := doc.Boxes()
	for i, want := range []diagram.Rect{
		{X: 37, Y: 1, W: 5, H: 3},
		{X: 2, Y: 8, W: 76, H: 5},
		{X: 37, Y: 17, W: 5, H: 3},
		{X: 2, Y: 24, W: 76, H: 5},
	} {
		if boxes[i].Rect != want {
			t.Errorf("box %d is at %+v, want %+v", i+1, boxes[i].Rect, want)
		}
	}
	picture := diagram.PlainText(doc.Shapes(), false)
	if got := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if strings.ContainsRune("┌┐└┘─│┬▼", r) {
			return ' '
		}
		return r
	}, picture)), " "); !strings.Contains(got, long) {
		t.Errorf("the long label does not show in full:\n%s", picture)
	}
	for _, row := range strings.Split(picture, "\n") {
		if n := len([]rune(row)); n > 76 {
			t.Errorf("a row of the picture is %d wide: %s", n, row)
		}
	}
}

// A layer with more boxes than the canvas is wide goes on in a second
// row, under its first and above the next layer.
func TestDrawingFoldsAWideLayer(t *testing.T) {
	var text strings.Builder
	text.WriteString("box top\nbox last\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&text, "box b%d \"b%05d\"\ntop -> b%d\nb%d -> last\n", i, i, i, i)
	}
	d, err := Parse([]byte(text.String()))
	if err != nil {
		t.Fatal(err)
	}
	// Without the arrows, which take their time in such a crowd.
	rects, end, err := d.place()
	if err != nil {
		t.Fatal(err)
	}
	// Twenty-eight boxes of ten columns to a row of the canvas.
	for i, want := range map[int]diagram.Rect{
		0:  {X: 192, Y: 1, W: 7, H: 3}, // top
		2:  {X: 2, Y: 8, W: 10, H: 3},
		29: {X: 380, Y: 8, W: 10, H: 3},
		30: {X: 2, Y: 15, W: 10, H: 3},
		31: {X: 16, Y: 15, W: 10, H: 3},
		1:  {X: 192, Y: 22, W: 8, H: 3}, // last
	} {
		if rects[i] != want {
			t.Errorf("box %q is at %+v, want %+v", d.Boxes[i].Name, rects[i], want)
		}
	}
	if end != 25 {
		t.Errorf("the boxes end before row %d, want 25", end)
	}

	// A row of boxes with no arrows is folded the same way, and drawn.
	text.Reset()
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&text, "box b%d \"b%05d\"\n", i, i)
	}
	doc := mustDraw(t, text.String())
	for i, want := range map[int]diagram.Rect{27: {X: 380, Y: 1, W: 10, H: 3}, 28: {X: 2, Y: 8, W: 10, H: 3}, 56: {X: 2, Y: 15, W: 10, H: 3}} {
		if got := doc.Boxes()[i].Rect; got != want {
			t.Errorf("box %d of 60 is at %+v, want %+v", i+1, got, want)
		}
	}
}

// The canvas is as high as the boxes need, up to the highest there is, and
// a box that would be below that is refused by its line.
func TestDrawingMakesRoom(t *testing.T) {
	var text strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&text, "box b%d\n", i)
	}
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&text, "b%d -> b%d\n", i-1, i)
	}
	doc := mustDraw(t, text.String())
	// Forty layers of three rows, four rows between two, and a row above
	// the first and under the last.
	if c := doc.Bounds(); c.W != 400 || c.H != 40*3+39*4+2 {
		t.Errorf("the canvas for 40 boxes in a row is %dx%d, want 400x%d", c.W, c.H, 40*3+39*4+2)
	}
	if last := doc.Boxes()[39].Rect; last.Bottom() != doc.Bounds().H-2 {
		t.Errorf("the last box is at %+v on a canvas of %d rows, want one row free under it", last, doc.Bounds().H)
	}

	// Three boxes of 3330 rows, one under the other, are 9998 rows, and
	// end on the last row but one of the highest canvas.
	tall := func(rows int) string {
		return fmt.Sprintf("box a \"%[1]s\"\nbox b \"%[1]s\"\nbox c \"%[1]s\"\n\na -> b\nb -> c\n", strings.Repeat(`\n`, rows-3))
	}
	d, err := Parse([]byte(tall(3330)))
	if err != nil {
		t.Fatal(err)
	}
	full, err := d.Drawing()
	if err != nil {
		t.Fatal(err)
	}
	if err := check(d, full); err != nil {
		t.Error(err)
	}
	if c := full.Bounds(); c.H != diagram.MaxSide {
		t.Errorf("the canvas for three boxes of 3330 rows is %dx%d, want the highest there is", c.W, c.H)
	}
	// With a row more to each, the third does not fit.
	d, err = Parse([]byte(tall(3331)))
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Drawing()
	var fe *diagram.FormatError
	if !errors.As(err, &fe) || fe.Line != 3 || !strings.Contains(fe.Msg, `there is no room for box "c": it would end on row 10001, and the highest canvas has 10000 rows`) {
		t.Errorf("three boxes of 3331 rows: %v; want the third refused on line 3", err)
	}

	// One box alone can be too high.
	d, err = Parse([]byte("box a\nbox tall \"" + strings.Repeat(`\n`, 10000) + "\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.Drawing(); !errors.As(err, &fe) || fe.Line != 2 || !strings.Contains(fe.Msg, `there is no room for box "tall"`) {
		t.Errorf("a box of 10001 rows: %v; want it refused on line 2", err)
	}
}

// Descriptions made up at random, of boxes of all sizes with arrows
// between any two of them, are drawn as check says a description is: in
// layers, each box below the boxes that point at it.
func TestRandomDescriptions(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	labels := []string{"", "x", "web", "API server", "orders\ndatabase", "受注 📦", "a\nb\nc\nd", strings.Repeat("wide ", 20)}
	deep, up, loose := 0, 0, 0
	for round := 0; round < 300; round++ {
		d := &Description{}
		for i := 0; i < 1+rng.Intn(12); i++ {
			d.Boxes = append(d.Boxes, Box{Name: fmt.Sprintf("b%d", i), Label: labels[rng.Intn(len(labels))], Line: i + 1})
		}
		n := len(d.Boxes)
		there := map[[2]int]bool{}
		for i := rng.Intn(2 * n); i > 0; i-- {
			from, to := rng.Intn(n), rng.Intn(n)
			if rng.Intn(3) > 0 && from > to {
				from, to = to, from // more of them down the file than up
			}
			if from == to || there[[2]int{from, to}] {
				continue
			}
			there[[2]int{from, to}] = true
			d.Arrows = append(d.Arrows, Arrow{From: d.Boxes[from].Name, To: d.Boxes[to].Name, Line: n + len(d.Arrows) + 1})
		}
		doc, err := d.Drawing()
		if err != nil {
			t.Fatalf("round %d: %v\n%+v", round, err, d)
		}
		if err := check(d, doc); err != nil {
			t.Fatalf("round %d: %v\n%+v\n%s", round, err, d, diagram.PlainText(doc.Shapes(), false))
		}
		layer, ups := layersOf(d)
		if !reflect.DeepEqual(layer, d.layers()) {
			t.Fatalf("round %d: the layers are %v, and %v worked out the long way\n%+v", round, d.layers(), layer, d)
		}
		if slices.Max(layer) >= 3 {
			deep++
		}
		if slices.Contains(ups, true) {
			up++
		}
		touched := map[string]bool{}
		for _, a := range d.Arrows {
			touched[a.From], touched[a.To] = true, true
		}
		if len(touched) > 0 && len(touched) < n {
			loose++
		}
	}
	if deep < 30 || up < 30 || loose < 30 {
		t.Errorf("%d drawings of four layers or more, %d with an arrow that points up and %d with arrows and a box that has none: one of them was hardly tried", deep, up, loose)
	}
}

// damaged returns text with one thing about it changed at random.
func damaged(rng *rand.Rand, text string) string {
	b := []byte(text)
	at := rng.Intn(len(b))
	switch rng.Intn(6) {
	case 0:
		b[at] = byte(rng.Intn(256))
	case 1:
		b[at] = "\"\\#\n \tbox_9->é"[rng.Intn(14)]
	case 2:
		b = append(b[:at], b[at+1:]...)
	case 3:
		b = b[:at]
	case 4:
		lines := strings.SplitAfter(text, "\n")
		i, j := rng.Intn(len(lines)), rng.Intn(len(lines))
		lines[i], lines[j] = lines[j], lines[i]
		b = []byte(strings.Join(lines, ""))
	case 5:
		other := rng.Intn(len(b))
		b = append(b[:at:at], append([]byte(text[min(at, other):max(at, other)]), b[at:]...)...)
	}
	return string(b)
}

// survive checks that text is refused in the way Parse refuses, or is a
// description that makes a drawing as it should be.
func survive(t *testing.T, text string) (ok bool) {
	t.Helper()
	d, err := Parse([]byte(text))
	if err != nil {
		var fe *diagram.FormatError
		if d != nil || !errors.As(err, &fe) {
			t.Fatalf("%q: %v (%T) with description %v", text, err, err, d)
		}
		if n := strings.Count(text, "\n") + 1; fe.Line < 0 || fe.Line > n {
			t.Fatalf("%q: refused on line %d of %d: %v", text, fe.Line, n, err)
		}
		return false
	}
	doc, err := d.Drawing()
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	if err := check(d, doc); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return true
}

// A description that is cut short, or has bytes and lines changed, dropped,
// doubled and swapped, is refused with a line of the file or is still a
// description, of a drawing that is as it should be.
func TestParseSurvivesDamage(t *testing.T) {
	whole := shop + arrows
	for i := range whole {
		survive(t, whole[:i])
	}
	rng := rand.New(rand.NewSource(1))
	read, refused := 0, 0
	for i := 0; i < 8000; i++ {
		text := whole
		for n := 1 + rng.Intn(3); n > 0 && text != ""; n-- {
			text = damaged(rng, text)
		}
		if survive(t, text) {
			read++
		} else {
			refused++
		}
	}
	if read < 800 || refused < 800 {
		t.Errorf("%d read and %d refused, so one of the two was hardly tried", read, refused)
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(shop))
	f.Add([]byte(shop + arrows))
	f.Add([]byte("a -> b\nbox a\nbox b\nb -> a"))
	f.Add([]byte("box a"))
	f.Add([]byte("box a \"" + strings.Repeat("long ", 40) + "\"\nbox b \"\\n\\n\""))
	f.Add([]byte("minidraw 1\ncanvas 30x10\nbox 1 at 4,2 size 10x5\nend\n"))
	f.Fuzz(func(t *testing.T, file []byte) {
		survive(t, string(file))
	})
}

// serviceMap returns a description of the kind that is written for the
// services of a company: boxes in tiers, from the ones the outside world
// reaches down to the stores, each called by one a tier or two up, with
// more arrows down the tiers between any two and a few back up.
func serviceMap(boxes, arrows int) *Description {
	rng := rand.New(rand.NewSource(7))
	d := &Description{}
	var tiers [][]string
	for _, tier := range []struct {
		kind  string
		share float64
	}{{"edge", 0.04}, {"gateway", 0.07}, {"api", 0.2}, {"service", 0.35}, {"worker", 0.15}, {"store", 0.19}} {
		var names []string
		for i := max(int(tier.share*float64(boxes)), 1); i > 0 && len(d.Boxes) < boxes; i-- {
			name := fmt.Sprintf("%s-%d", tier.kind, len(d.Boxes)+1)
			label := name
			if rng.Intn(4) == 0 {
				label += "\nteam " + []string{"core", "growth", "infra"}[rng.Intn(3)]
			}
			d.Boxes = append(d.Boxes, Box{Name: name, Label: label, Line: len(d.Boxes) + 1})
			names = append(names, name)
		}
		tiers = append(tiers, names)
	}
	there := map[[2]string]bool{}
	add := func(from, to string) {
		if from != to && !there[[2]string{from, to}] && !there[[2]string{to, from}] && len(d.Arrows) < arrows {
			there[[2]string{from, to}] = true
			d.Arrows = append(d.Arrows, Arrow{From: from, To: to, Line: len(d.Boxes) + len(d.Arrows) + 1})
		}
	}
	pick := func(tier int) string { return tiers[tier][rng.Intn(len(tiers[tier]))] }
	for t := 1; t < len(tiers); t++ {
		for _, name := range tiers[t] {
			add(pick(max(t-1-rng.Intn(4)/3, 0)), name)
		}
	}
	for tries := 0; len(d.Arrows) < arrows && tries < 100*arrows; tries++ {
		from := rng.Intn(len(tiers))
		to := min(from+1+rng.Intn(5)/3, len(tiers)-1)
		if rng.Intn(25) == 0 {
			to = rng.Intn(from + 1)
		}
		add(pick(from), pick(to))
	}
	rng.Shuffle(len(d.Arrows), func(i, j int) {
		d.Arrows[i], d.Arrows[j] = d.Arrows[j], d.Arrows[i]
		d.Arrows[i].Line, d.Arrows[j].Line = d.Arrows[j].Line, d.Arrows[i].Line
	})
	return d
}

// A description of two hundred boxes with three hundred arrows, which is
// where the lines are crowded and are routed side by side, is drawn as
// check says a description is.
func TestDrawingOfALargeDescription(t *testing.T) {
	d := serviceMap(200, 300)
	if len(d.Boxes) != 200 || len(d.Arrows) != 300 {
		t.Fatalf("%d boxes and %d arrows", len(d.Boxes), len(d.Arrows))
	}
	doc, err := d.Drawing()
	if err != nil {
		t.Fatal(err)
	}
	if err := check(d, doc); err != nil {
		t.Fatalf("%v\n%s", err, diagram.PlainText(doc.Shapes(), false))
	}
}

// What opening such a description takes, less the reading of its file:
// go test -bench Drawing ./internal/lang
func BenchmarkDrawingOfALargeDescription(b *testing.B) {
	d := serviceMap(200, 300)
	for i := 0; i < b.N; i++ {
		if _, err := d.Drawing(); err != nil {
			b.Fatal(err)
		}
	}
}
