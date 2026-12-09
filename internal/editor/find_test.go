package editor_test

import (
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// deployFile is a drawing to look for things in. Its shapes are not in
// the order they are in on the canvas, and one box is far from the rest:
//
//	┌──────────┐                                             the gateway is new
//	│   web    ├──────────────►
//	└──────────┘
//
//	┌──────────────────┐                  ┌──────────────┐
//	│       Auth       │                  │ API gateway  │
//	│     gateway      │                  └──────────────┘
//	└──────────────────┘
const deployFile = `minidraw 1
canvas 400x200

box 1 at 40,10 size 16x3 label "API gateway"
box 2 at 2,1 size 12x3 label "web"
box 3 at 2,10 size 20x4 label "Auth\ngateway"
box 4 at 300,150 size 22x3 label "billing-service"
text 5 at 60,1 "the gateway is new"
line 6 from 13,2 on box 2 to 28,2 arrow
box 7 at 100,60 size 10x3
box 8 at 150,100 size 120x40 label "region"
end
`

func startOnDeploy(t *testing.T, w, h int) *session {
	t.Helper()
	files := newShelf()
	files.files["deploy.mdr"] = deployFile
	s := startOnShelf(t, files, w, h).play("odeploy.mdr<Enter>")
	if got := len(s.Editor.Doc().Shapes()); got != 8 {
		t.Fatalf("deploy.mdr opened with %d shapes, want 8: %v", got, s.Screen())
	}
	return s
}

// :find and part of a label put the cursor on the first shape that has it
// in its label: the one highest up, and of those in a row the one furthest
// left, whatever order they were drawn in.
func TestColonFind(t *testing.T) {
	s := startOnDeploy(t, 100, 24)
	s.wantCursorOn(2, 1)
	undo, redo := s.Editor.History()

	// Nothing happens before Enter.
	s.play(":find API gate")
	s.wantStatusLine(commandLead + "find API gate")
	s.wantCursorOn(2, 1)
	s.play("<Enter>").wantMode(editor.Normal)
	s.wantCursorOn(40, 10)
	s.wantStatusLine(` NORMAL  40,10  deploy.mdr │ Found "API gate"`)
	// The cursor is on the corner of the box, where s selects it and e
	// types into its label.
	s.wantCursor(40, 10)
	s.play("s")
	s.wantStatus(" NORMAL  40,10  1 selected  deploy.mdr │ ")
	if sel := s.Editor.Selected(); len(sel) != 1 || sel[0].ID() != 1 {
		t.Errorf("s after :find selected %v, want box 1", sel)
	}
	s.play("<Esc>e").wantMode(editor.TypeLabel)
	s.play("<Esc>")

	// Of several the first from the top is taken, and of those in one
	// row the first from the left. A text counts as a label does.
	s.play(":find gateway<Enter>")
	s.wantCursorOn(60, 1)
	s.wantStatusLine(` NORMAL  60,1  deploy.mdr │ Found "gateway": the first of 3, from the top`)
	// Asked again it is the same one.
	s.play(":find gateway<Enter>")
	s.wantCursorOn(60, 1)
	// "way" is in the same three; "th gate" only in the box whose label
	// has a line break there, which counts as a space.
	s.play(":find th gate<Enter>")
	s.wantCursorOn(2, 10)
	s.wantStatusLine(` NORMAL  2,10  deploy.mdr │ Found "th gate"`)
	s.play("<Right*50>:find ateway<Enter>")
	s.wantCursorOn(60, 1)

	// Capitals and small letters are the same, both ways.
	s.play(":find WEB<Enter>")
	s.wantCursorOn(2, 1)
	s.wantStatusLine(` NORMAL  2,1  deploy.mdr │ Found "WEB"`)
	s.play(":find api GATEWAY<Enter>")
	s.wantCursorOn(40, 10)

	// The spaces around what is looked for do not count; the ones in it
	// do.
	s.play(":  find    is new   <Enter>")
	s.wantCursorOn(60, 1)
	s.wantStatusLine(` NORMAL  60,1  deploy.mdr │ Found "is new"`)
	s.play(":find is  new<Enter>")
	s.wantCursorOn(60, 1)
	s.wantStatusLine(` NORMAL  60,1  deploy.mdr │ Not found: no label or text has "is  new" in it`)

	// What is in no label is not found, and the cursor stays: a word
	// that is nowhere, the kind of a shape, a line, a box with no label.
	s.play(":find web<Enter>")
	for _, what := range []string{"gatewya", "box", "line", "arrow", "100,60", "1"} {
		s.play(":find " + what + "<Enter>").wantMode(editor.Normal)
		s.wantCursorOn(2, 1)
		s.wantStatusLine(` NORMAL  2,1  deploy.mdr │ Not found: no label or text has "` + what + `" in it`)
	}

	// With nothing to look for it says what to type.
	for _, typed := range []string{":find<Enter>", ":find   <Enter>"} {
		s.play(typed).wantMode(editor.Normal)
		s.wantCursorOn(2, 1)
		s.wantStatusLine(" NORMAL  2,1  deploy.mdr │ Find what? Type part of a label after it, as in :find gateway")
	}

	// A long one is quoted by its start.
	s.play(":find a gateway that nobody has drawn yet<Enter>")
	s.wantStatusLine(` NORMAL  2,1  deploy.mdr │ Not found: no label or text has "a gateway that nobody has dra…" in it`)

	// Finding changes nothing: not the drawing, not what undo has, not
	// the selection.
	s.play("s:find api<Enter>")
	s.wantStatusLine(` NORMAL  40,10  1 selected  deploy.mdr │ Found "api"`)
	if sel := s.Editor.Selected(); len(sel) != 1 || sel[0].ID() != 2 {
		t.Errorf("after :find the selection is %v, want box 2 still", sel)
	}
	s.wantFile("deploy.mdr", false)
	if u, r := s.Editor.History(); u != undo || r != redo {
		t.Errorf("undo has %d steps and redo %d, want %d and %d", u, r, undo, redo)
	}
}

// What is found is brought into view: all of it, with the usual room
// beyond it, by the shortest way, and the view stays where it is if the
// shape is in it already.
func TestColonFindBringsTheShapeIntoView(t *testing.T) {
	s := startOnDeploy(t, 80, 24)
	if v := s.Editor.View(); v != (diagram.Point{}) {
		t.Fatalf("the view starts at %v", v)
	}

	// In view already: nothing moves.
	s.play(":find api<Enter>")
	s.wantCursorOn(40, 10)
	if v := s.Editor.View(); v != (diagram.Point{}) {
		t.Errorf("the view went to %v for a box that was in it", v)
	}

	// Far off to the right and down: the whole box is on screen, its
	// far corner four columns and two rows from the edge.
	s.play(":find billing<Enter>")
	s.wantCursorOn(300, 150)
	s.wantStatusLine(` NORMAL  300,150  deploy.mdr │ Found "billing"`)
	if v, want := s.Editor.View(), (diagram.Point{X: 246, Y: 132}); v != want {
		t.Errorf("the view is at %v, want %v", v, want)
	}
	rows := strings.Split(s.canvas(), "\n")
	for i, want := range []string{"┌────────────────────┐", "│  billing-service   │", "└────────────────────┘"} {
		if got := []rune(rows[18+i]); len(got) != 76 || string(got[54:]) != want {
			t.Errorf("row %d of the screen is %q, want it to end %q in column 75", 18+i, string(got), want)
		}
	}
	s.wantCursor(54, 18)

	// And back to the left and up, where the first box is.
	s.play(":find web<Enter>")
	s.wantCursorOn(2, 1)
	if v := s.Editor.View(); v != (diagram.Point{}) {
		t.Errorf("the view is at %v, want it back at the corner of the canvas", v)
	}

	// A box larger than the screen shows from the corner the cursor is
	// on.
	s.play(":find region<Enter>")
	s.wantCursorOn(150, 100)
	if v, want := s.Editor.View(), (diagram.Point{X: 146, Y: 98}); v != want {
		t.Errorf("the view is at %v, want %v", v, want)
	}
	s.wantCursor(4, 2)

	// The view that :find went to is the one the window comes back to.
	s.play("<Resize 20x6><Resize 80x24>")
	if v, want := s.Editor.View(), (diagram.Point{X: 146, Y: 98}); v != want {
		t.Errorf("after the window was small the view is at %v, want %v", v, want)
	}

	// On a screen of a few cells the cursor is still on the shape and in
	// view.
	s.play("<Resize 12x4>:find billing<Enter>")
	s.wantCursorOn(300, 150)
	scr := s.Term.Screen()
	if !scr.CursorShown || scr.At(scr.CursorX, scr.CursorY).Text() != "┌" {
		t.Errorf("at 12x4 the cursor is at %d,%d (shown %v) on %q, want it on the corner of the box:\n%s", scr.CursorX, scr.CursorY, scr.CursorShown, scr.At(scr.CursorX, scr.CursorY).Text(), s.Screen())
	}
}
