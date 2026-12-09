package editor_test

import (
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

func TestSetStyleOfTheSelection(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.play("<Up*4>s") // inside the api box
	s.wantSelected(api)

	for _, tt := range []struct {
		key   string
		style diagram.Style
		name  string
	}{
		{"2", diagram.Double, "Double"},
		{"3", diagram.Rounded, "Rounded"},
		{"4", diagram.Heavy, "Heavy"},
		{"5", diagram.Dashed, "Dashed"},
		{"1", diagram.Single, "Single"},
		{"4", diagram.Heavy, "Heavy"},
	} {
		s.play(tt.key)
		if api.Style != tt.style {
			t.Errorf("after %s the style is %v, want %v", tt.key, api.Style, tt.style)
		}
		s.wantStatus(" NORMAL │ " + tt.name + ": 1 single  2 double  3 rounded  4 heavy  5 dashed")
		s.wantSelected(api)
		s.wantMode(editor.Normal)
	}
	if db.Style != diagram.Single {
		t.Errorf("the box that was not selected became %v", db.Style)
	}
	// The marks leave the corners and most of each side to show the style.
	s.wantCanvas(`

  ┏━━━━◆━━━━┓       ┌─────────┐
  ┃         ┃       │         │
  ◆   api   ◆───────┤   db    │
  ┃         ┃       │         │
  ┗━━━━◆━━━━┛       └─────────┘

    notes
`)

	// Everything selected: the boxes take the style, the line and the text
	// have none to take and stay selected.
	s.play("<Esc><Up*3><Left*4>v<Right*40><Down*9><Enter>2")
	s.wantSelected(api, line, db, notes)
	if api.Style != diagram.Double || db.Style != diagram.Double {
		t.Errorf("styles after 2 on everything: %v and %v", api.Style, db.Style)
	}
	s.play("<Esc>")
	s.wantCanvas(`

  ╔═════════╗       ╔═════════╗
  ║         ║       ║         ║
  ║   api   ╟───────╢   db    ║
  ║         ║       ║         ║
  ╚═════════╝       ╚═════════╝

    notes
`)
}

func TestStyleKeysWithNothingSelected(t *testing.T) {
	s, api, _, line, notes := startScene(t)

	// On a box: it is taken, as m and r take it.
	s.play("<Up*4>3")
	s.wantSelected(api)
	if api.Style != diagram.Rounded {
		t.Errorf("style is %v, want rounded", api.Style)
	}

	// On a text or a line: there is no style to set.
	s.play("<Esc><Down*4>3")
	s.wantSelected(notes)
	s.wantStatus(" NORMAL  4,7  1 selected │ Only boxes have a style: select a box")
	s.play("<Esc><Up*4><Right*10>5")
	s.wantSelected(line)
	s.wantStatus(" NORMAL  14,3  1 selected │ Only boxes have a style")

	// On nothing.
	s.play("<Esc><Down*6>4")
	s.wantSelected()
	s.wantStatus(" NORMAL  14,9 │ Nothing selected")

	// The other digits mean nothing, and while typing all of them are just
	// characters.
	s.play("<Up*6><Left*10>s")
	before := s.Screen()
	s.play("06789")
	if after := s.Screen(); after != before || api.Style != diagram.Rounded {
		t.Errorf("screen after 0, 6, 7, 8 and 9:\n%s\nwas:\n%s", after, before)
	}
	s.play("<Down*6>t12345<Esc>")
	if text := s.Editor.Doc().Shapes()[4].(*diagram.Text); text.Content != "12345" {
		t.Errorf("typed text is %q", text.Content)
	}
	if api.Style != diagram.Rounded {
		t.Errorf("typing digits changed the style to %v", api.Style)
	}

	// A box being placed is single, whatever was styled before.
	s.play("<Right*30>b<Right*4><Down*2>4<Enter>x<Esc>")
	if box := s.Editor.Doc().Shapes()[5].(*diagram.Box); box.Style != diagram.Single {
		t.Errorf("new box has style %v, want single", box.Style)
	}
}

// The style belongs to the box: it is still there after moving, resizing,
// duplicating, copying and cutting, and each copy has it too.
func TestStyleIsKeptByTheBox(t *testing.T) {
	s, _, db, _, _ := startSceneOn(t, 80, 22)
	s.play("<Up*3><Right*25>s2") // the db box, by its bottom right corner: double
	s.play("m<Down*7><Left*18><Enter>")
	s.play("r<Right*3><Down><Enter>")
	if db.Style != diagram.Double || db.Rect != (diagram.Rect{X: 2, Y: 8, W: 14, H: 6}) {
		t.Fatalf("moved and resized: %+v", db)
	}
	// Esc during a move or a resize puts the place and size back and
	// leaves the style.
	s.play("m<Right*5><Esc>r<Up><Esc>")
	if db.Style != diagram.Double || db.Rect != (diagram.Rect{X: 2, Y: 8, W: 14, H: 6}) {
		t.Fatalf("after two Escs: %+v", db)
	}

	s.play("+")
	dup := s.Editor.Doc().Shapes()[4].(*diagram.Box)
	s.wantSelected(dup)
	if dup.Style != diagram.Double || dup.Label != "db" {
		t.Errorf("duplicate: %+v", dup)
	}

	// A copy takes the style it had when copied, not a later one.
	s.play("c5")
	if dup.Style != diagram.Dashed {
		t.Fatalf("style after 5: %v", dup.Style)
	}
	s.play("<S-Right*4>p")
	pasted := s.Editor.Doc().Shapes()[5].(*diagram.Box)
	s.wantSelected(pasted)
	if pasted.Style != diagram.Double {
		t.Errorf("pasted copy: %+v, want it double", pasted)
	}

	// Cut and pasted, it is the same box in a new place.
	s.play("3x")
	s.wantShapes(5)
	s.play("<Up*8>p")
	cut := s.Editor.Doc().Shapes()[5].(*diagram.Box)
	if cut.Style != diagram.Rounded || cut.Rect != (diagram.Rect{X: 49, Y: 6, W: 14, H: 6}) {
		t.Errorf("cut and pasted: %+v, want it rounded", cut)
	}
	s.play("<Esc>")
	// The line from the api box is still on the first db box, which was
	// moved to below it: on the sides of the two that face each other.
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   │
  │         │
  └────┬────┘
       │                                         ╭────────────╮
    notes                                        │            │
  ╔════╧═══════╗                                 │     db     │
  ║ ┌┄┄┄┄┄┄┄┄┄┄╨┄┐                               │            │
  ║ ┆            ┆                               │            │
  ║ ┆     db     ┆                               ╰────────────╯
  ║ ┆            ┆
  ╚═╡            ┆
    └┄┄┄┄┄┄┄┄┄┄┄┄┘
`)
}

// The marks of a selected text go either side of each of its lines, as far
// as there is canvas for them.
func TestMarksOnATextAtTheCanvasEdge(t *testing.T) {
	s := start(t, 40, 8).play("tab<A-Enter>c<Esc>s")
	s.wantCanvas(`
ab◆
c◆
`)
	s.play("m<Right*2><Down>")
	s.wantCanvas(`

 ◆ab◆
 ◆c◆
`)
}
