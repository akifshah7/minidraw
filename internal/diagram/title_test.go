package diagram

import (
	"reflect"
	"testing"
)

func TestTitleLayout(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		label string
		want  []PlacedText
		caret Point
	}{
		{"one cell in from the corner", 12, 5, "vpc", []PlacedText{{Point{2, 1}, "vpc"}}, Point{5, 1}},
		{"lines one under the other", 12, 5, "vpc\nprod", []PlacedText{{Point{2, 1}, "vpc"}, {Point{2, 2}, "prod"}}, Point{6, 2}},
		{"just fits with the margin", 7, 3, "abcd", []PlacedText{{Point{2, 1}, "abcd"}}, Point{5, 1}},
		{"needs the margin cell", 7, 3, "abcde", []PlacedText{{Point{1, 1}, "abcde"}}, Point{5, 1}},
		{"too wide wraps", 7, 4, "abcdefgh", []PlacedText{{Point{2, 1}, "abcd"}, {Point{2, 2}, "efgh"}}, Point{5, 2}},
		{"too wide for the rows is cut with an ellipsis", 7, 3, "abcdefgh", []PlacedText{{Point{2, 1}, "abc…"}}, Point{5, 1}},
		{"wraps at a space", 9, 4, "vpc prod", []PlacedText{{Point{2, 1}, "vpc"}, {Point{2, 2}, "prod"}}, Point{6, 2}},
		{"margin cell saves a row for all", 7, 4, "abcde\nx", []PlacedText{{Point{1, 1}, "abcde"}, {Point{1, 2}, "x"}}, Point{2, 2}},
		{"too many lines shows the first ones", 8, 4, "a\nb\nc", []PlacedText{{Point{2, 1}, "a"}, {Point{2, 2}, "b…"}}, Point{3, 2}},
		{"new line started", 8, 5, "ab\n", []PlacedText{{Point{2, 1}, "ab"}, {Point{2, 2}, ""}}, Point{2, 2}},
		{"no label", 8, 5, "", []PlacedText{{Point{2, 1}, ""}}, Point{2, 1}},
		{"one cell of interior", 3, 4, "long", []PlacedText{{Point{1, 1}, "l"}, {Point{1, 2}, "…"}}, Point{1, 2}},
		{"one cell of interior, no label", 3, 4, "", []PlacedText{{Point{1, 1}, ""}}, Point{1, 1}},
		{"no interior", 2, 4, "x", []PlacedText{}, Point{0, 0}},
	}
	for _, tt := range tests {
		b := &Box{Rect: Rect{0, 0, tt.w, tt.h}, Label: tt.label}
		// As many rows as the box has, as when the boxes inside are low down.
		layout := b.LabelLayout(tt.h, 0)
		if got := layout.Placed(); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: placed %v, want %v", tt.name, got, tt.want)
		}
		if got := layout.Cell(len([]rune(tt.label))); got != tt.caret {
			t.Errorf("%s: cell after the last character = %v, want %v", tt.name, got, tt.caret)
		}
		if b.Label != tt.label {
			t.Errorf("%s: layout changed the label to %q", tt.name, b.Label)
		}
	}
}

func TestIsContainer(t *testing.T) {
	d := New(40, 20)
	outer := mustBox(t, d, 0, 0, 20, 10, "")
	inner := mustBox(t, d, 2, 2, 5, 3, "")    // inside outer
	nested := mustBox(t, d, 3, 3, 3, 2, "")   // 3,3 to 5,4: not inside inner, whose interior is one row high
	onWall := mustBox(t, d, 0, 5, 4, 3, "")   // shares outer's left wall
	across := mustBox(t, d, 15, 4, 10, 4, "") // sticks out through outer's right wall
	apart := mustBox(t, d, 30, 1, 5, 5, "")   // away from the others, inside holdsApart
	holdsApart := mustBox(t, d, 28, 0, 12, 8, "")

	for _, tt := range []struct {
		name string
		box  *Box
		want bool
	}{
		{"outer", outer, true},
		{"inner", inner, false},
		{"nested", nested, false},
		{"onWall", onWall, false},
		{"across", across, false},
		{"apart", apart, false},
		{"holdsApart", holdsApart, true},
	} {
		if got := d.IsContainer(tt.box); got != tt.want {
			t.Errorf("IsContainer(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}

	// Only boxes count; a text or a line inside does not make a container.
	e := New(20, 10)
	box := mustBox(t, e, 0, 0, 12, 6, "")
	mustText(t, e, 2, 2, "note")
	mustLine(t, e, Point{2, 3}, Point{8, 3})
	if e.IsContainer(box) {
		t.Error("a box holding only a text and a line counts as a container")
	}
}

func TestContainerTitles(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		build func(d *Document)
		want  string
	}{
		{"container drawn after the boxes inside", 17, 6, func(d *Document) {
			mustBox(t, d, 2, 2, 5, 3, "a")
			mustBox(t, d, 8, 2, 5, 3, "b")
			mustBox(t, d, 0, 0, 17, 6, "vpc")
		}, `
┌───────────────┐
│ vpc           │
│ ┌───┐ ┌───┐   │
│ │ a │ │ b │   │
│ └───┘ └───┘   │
└───────────────┘
`},
		{"container drawn before them", 17, 6, func(d *Document) {
			mustBox(t, d, 0, 0, 17, 6, "vpc")
			mustBox(t, d, 2, 2, 5, 3, "a")
			mustBox(t, d, 8, 2, 5, 3, "b")
		}, `
┌───────────────┐
│ vpc           │
│ ┌───┐ ┌───┐   │
│ │ a │ │ b │   │
│ └───┘ └───┘   │
└───────────────┘
`},
		{"box with nothing inside keeps its label centred", 17, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 17, 5, "vpc")
		}, `
┌───────────────┐
│               │
│      vpc      │
│               │
└───────────────┘
`},
		{"container inside a container", 19, 9, func(d *Document) {
			mustBox(t, d, 0, 0, 19, 9, "vpc")
			mustBox(t, d, 2, 2, 15, 6, "cluster")
			mustBox(t, d, 4, 4, 5, 3, "a")
		}, `
┌─────────────────┐
│ vpc             │
│ ┌─────────────┐ │
│ │ cluster     │ │
│ │ ┌───┐       │ │
│ │ │ a │       │ │
│ │ └───┘       │ │
│ └─────────────┘ │
└─────────────────┘
`},
		{"box in the title row does not cover the title", 11, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 11, 5, "vpc")
			mustBox(t, d, 2, 1, 7, 3, "a")
		}, `
┌─────────┐
│ vpc───┐ │
│ │  a  │ │
│ └─────┘ │
└─────────┘
`},
		{"title keeps to the rows above the boxes inside", 11, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 11, 5, "vpc\nprod")
			mustBox(t, d, 2, 1, 7, 3, "abcde")
		}, `
┌─────────┐
│ vpc…──┐ │
│ │abcde│ │
│ └─────┘ │
└─────────┘
`},
		{"title wraps where the boxes inside leave it rows", 13, 7, func(d *Document) {
			mustBox(t, d, 0, 0, 13, 7, "vpc for prod and test")
			mustBox(t, d, 2, 3, 7, 3, "a")
		}, `
┌───────────┐
│ vpc for   │
│ prod and… │
│ ┌─────┐   │
│ │  a  │   │
│ └─────┘   │
└───────────┘
`},
		{"box overlapping but not inside leaves the label centred and covers it", 16, 5, func(d *Document) {
			mustBox(t, d, 0, 0, 13, 5, "vpc")
			mustBox(t, d, 5, 1, 11, 3, "")
		}, `
┌───────────┐
│    ┌──────┴──┐
│    │         │
│    └──────┬──┘
└───────────┘
`},
		{"title is covered by a later box that is not inside", 14, 6, func(d *Document) {
			mustBox(t, d, 0, 0, 14, 6, "vpc")
			mustBox(t, d, 8, 2, 4, 3, "")
			mustBox(t, d, 1, 0, 5, 3, "")
		}, `
┌┬───┬───────┐
││   │       │
│└───┘  ┌──┐ │
│       │  │ │
│       └──┘ │
└────────────┘
`},
		{"text shows over a label drawn after it", 8, 3, func(d *Document) {
			mustText(t, d, 3, 1, "TT")
			mustBox(t, d, 0, 0, 8, 3, "abcdef")
		}, `
┌──────┐
│abTTef│
└──────┘
`},
		{"text shows over a title", 14, 6, func(d *Document) {
			mustText(t, d, 3, 1, "T")
			mustBox(t, d, 0, 0, 14, 6, "vpc")
			mustBox(t, d, 2, 2, 4, 3, "")
		}, `
┌────────────┐
│ vTc        │
│ ┌──┐       │
│ │  │       │
│ └──┘       │
└────────────┘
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
