package editor_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
)

// click presses the left mouse button on a cell of the screen and lets it
// go.
func (s *session) click(x, y int) *session {
	s.t.Helper()
	return s.play(fmt.Sprintf("<Click %d,%d>", x, y))
}

// overlapping is the scene with a text on the api box and a line that
// passes behind that box:
//
//	     │
//	┌────┴────┐       ┌─────────┐
//	│         │       │         │
//	│ hiapi   ├───────┤   db    │
//	│         │       │         │
//	└────┬────┘       └─────────┘
//	     │
//	  notes
//	     │
const overlapping = scene + "<Up*4>thi<Esc><Up*3><Right*3>l<Down*8><Enter>"

// A click on a cell does what s does with the cursor on that cell, to the
// last character of the screen: the same shape is picked, the same marks
// show, the status line says the same, and a second click on the cell goes
// on to the shape underneath as a second s does.
func TestClickSelectsWhatSSelects(t *testing.T) {
	keys := start(t, 80, 14).play(overlapping)
	mouse := start(t, 80, 14).play(overlapping)
	picked := map[diagram.ID]bool{}
	for i, c := range []diagram.Point{
		{X: 4, Y: 3}, {X: 4, Y: 3}, {X: 4, Y: 3}, // the text, the box it is on, the text again
		{X: 7, Y: 3}, {X: 7, Y: 3}, // inside the box, then the line hidden behind it
		{X: 12, Y: 3}, {X: 12, Y: 3}, // where the line joins the border: the box, then the line
		{X: 13, Y: 3},              // the line on its own cells
		{X: 20, Y: 3},              // the other box, by its border
		{X: 7, Y: 1}, {X: 7, Y: 1}, // a border with a line behind it
		{X: 23, Y: 2}, {X: 23, Y: 2}, // a box alone, twice
		{X: 5, Y: 7},  // the text below
		{X: 7, Y: 8},  // the end of a line
		{X: 2, Y: 1},  // a corner
		{X: 7, Y: 0},  // the top row of the screen
		{X: 12, Y: 5}, // another corner
	} {
		keys.goTo(c.X, c.Y).play("s")
		mouse.click(c.X, c.Y)
		if got, want := mouse.Screen(), keys.Screen(); got != want {
			t.Fatalf("click %d, on %v, shows:\n%s\ns there shows:\n%s", i+1, c, got, want)
		}
		if got, want := mouse.shot(), keys.shot(); got != want {
			t.Fatalf("click %d, on %v, leaves the cursor at %d,%d of the screen, s there at %d,%d", i+1, c, got.x, got.y, want.x, want.y)
		}
		if got, want := ids(mouse.Editor.Selected()), ids(keys.Editor.Selected()); got != want {
			t.Fatalf("click %d, on %v, selects %s, s there %s", i+1, c, got, want)
		}
		mouse.wantCursorOn(c.X, c.Y)
		for _, sh := range mouse.Editor.Selected() {
			picked[sh.ID()] = true
		}
	}
	if n := len(mouse.Editor.Doc().Shapes()); len(picked) != n {
		t.Errorf("the clicks picked %d of the %d shapes, want every one of them", len(picked), n)
	}
}

// The message that a click leaves is still up when the button has been let
// go, and the keys that act on the selection act on what was clicked.
func TestClickThenKeys(t *testing.T) {
	s := start(t, 80, 14).play(overlapping)
	shapes := s.Editor.Doc().Shapes()
	api, hi := shapes[0], shapes[4]

	s.click(4, 3)
	s.wantSelected(hi)
	s.wantStatus(" NORMAL  4,3  1 selected │ Text \"hi\": 1 of 2 here, s again for the next")
	// s goes on from a click, and a click from s.
	s.play("s")
	s.wantSelected(api)
	s.click(4, 3)
	s.wantSelected(hi)
	s.click(4, 3)
	s.wantSelected(api)
	s.wantStatus(" NORMAL  4,3  1 selected │ Box \"api\": 2 of 2 here")

	// A click somewhere else starts from what shows there.
	s.click(3, 3).click(4, 3)
	s.wantSelected(hi)

	s.click(22, 2).play("m<Right*3><Enter>")
	s.wantCanvas(`
       │
  ┌────┴────┐          ┌────◆────┐
  │         │          │         │
  │ hiapi   ├──────────◆   db    ◆
  │         │          │         │
  └────┬────┘          └────◆────┘
       │
    notes
       │
`)
	s.click(14, 3).play("d")
	s.wantStatus(" NORMAL  14,3 │ Deleted line: u undoes it")
	s.wantShapes(5)
}

// A group is picked whole by a click on any shape of it, and what is
// locked is not picked: the status line says why, as it does for s.
func TestClickPicksGroupsAndPassesOverLocks(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	s.click(3, 2).play("<Right*20>a<Esc>")
	s.click(3, 2).click(22, 2)
	s.wantSelected(db)
	s.play("<Left*19>ag<Esc>")

	s.click(25, 5)
	s.wantSelected(api, db)
	s.wantStatus(" NORMAL  25,5  2 selected │ Group of 2 shapes: G ungroups it")
	s.click(12, 3) // the border where the line joins: the group, then the line
	s.wantSelected(api, db)
	s.click(12, 3)
	s.wantSelected(line)

	s.click(5, 7).play("k")
	if !notes.Locked() {
		t.Fatal("k did not lock the text that was clicked")
	}
	s.click(22, 2).click(6, 7)
	s.wantCursorOn(6, 7)
	s.wantSelected(api, db) // the click on the locked text picked nothing new
	s.wantStatus(" NORMAL  6,7  2 selected │ Text \"notes\" is locked: K unlocks it")
	s.play("K")
	s.wantSelected(notes)
}

// A click where there is nothing moves the cursor there and that is all:
// the selection stays, as it does when s finds nothing, and there is
// nothing to say.
func TestClickOnNothingMovesTheCursor(t *testing.T) {
	s, api, _, _, _ := startScene(t)
	s.click(40, 9)
	s.wantCursorOn(40, 9)
	s.wantCursor(40, 9)
	s.wantSelected()
	s.wantStatus(" NORMAL  40,9 │ b box")

	s.click(2, 5).click(40, 9)
	s.wantSelected(api)
	s.wantStatus(" NORMAL  40,9  1 selected │ m move")

	// The cursor is where the next shape starts.
	s.play("<Esc>").click(34, 1).play("b<Right*5><Down*2><Enter>q<Esc>")
	shapes := s.Editor.Doc().Shapes()
	if r := shapes[len(shapes)-1].(*diagram.Box).Rect; r != (diagram.Rect{X: 34, Y: 1, W: 6, H: 3}) {
		t.Errorf("the box begun where the click was is at %+v, want it from 34,1", r)
	}
}

// A click leaves the view where it is, also on a cell that the cursor
// could not be moved to with the keys without the view going along: the
// shape must not slide from under the mouse. From there the view follows
// the cursor a cell at a time, and no more than it has to.
func TestClickLeavesTheViewWhereItIs(t *testing.T) {
	s, _, db, _, notes := startSceneOn(t, 30, 10)
	s.goTo(33, 8)
	s.wantView(8, 2)
	s.wantCanvas(`
    │       │         │
i   ├───────┤   db    │
    │       │         │
────┘       └─────────┘

s
`)

	// The first column of the screen, where the last letter of the text
	// is: with the keys, the view would have gone four columns on.
	s.click(0, 5)
	s.wantSelected(notes)
	s.wantView(8, 2)
	s.wantCursor(0, 5)
	s.wantCursorOn(8, 7)
	s.wantCanvas(`
    │       │         │
i   ├───────┤   db    │
    │       │         │
────┘       └─────────┘

s◆
`)
	// So a second click in the same place is on the same cell.
	s.click(0, 5)
	s.wantCursorOn(8, 7)
	s.wantView(8, 2)

	// Towards the edge the view goes a column at a time, with the cursor
	// still in the first column. Away from it and back the view stays.
	s.play("<Left>")
	s.wantView(7, 2)
	s.wantCursor(0, 5)
	s.play("<Right*3>")
	s.wantView(7, 2)
	s.wantCursor(3, 5)
	s.play("<Left*3>")
	s.wantView(7, 2)
	s.wantCursor(0, 5)
	// Once the cursor has been four columns in, the view follows it as
	// it always does.
	s.play("<Right*4><Left*4>")
	s.wantView(3, 2)
	s.wantCursor(4, 5)

	// The top row and the last row of the canvas on screen, and the last
	// column.
	s.goTo(0, 0).goTo(33, 8)
	s.wantView(8, 2)
	s.click(12, 0)
	s.wantSelected(db)
	s.wantView(8, 2)
	s.wantCursorOn(20, 2)
	s.click(29, 8)
	s.wantView(8, 2)
	s.wantCursorOn(37, 10)
	s.wantSelected(db)
	s.play("<Left><Up><Right><Down>")
	s.wantView(8, 2)
	s.play("<Right><Down>")
	s.wantView(9, 3)
	s.wantCursor(29, 8)

	// A window made small and large again shows the same as before.
	s.goTo(0, 0).goTo(33, 8).click(12, 0)
	before := s.shot()
	s.play("<Resize 9x4><Resize 30x10>")
	if after := s.shot(); after != before {
		t.Errorf("after the window was made small and large again:\n%v\nwant:\n%v", after, before)
	}
	s.wantView(8, 2)
}

// Undo shows the screen as it was before the change, also where a click
// had put the cursor nearer the edge of the view than the keys can.
func TestUndoGoesBackToWhereAClickWas(t *testing.T) {
	s, _, db, _, _ := startSceneOn(t, 30, 10)
	s.goTo(33, 8).click(12, 0)
	s.wantSelected(db)
	s.wantView(8, 2)
	// The box that comes back is another object with the same ID.
	wantDB := func() {
		t.Helper()
		if got, want := ids(s.Editor.Selected()), ids([]diagram.Shape{db}); got != want {
			t.Errorf("selected: %s, want %s", got, want)
		}
	}
	before := s.shot()
	s.play("d")
	after := s.shot()
	s.play("<S-Right*12><S-Down*6>")

	s.play("u")
	if got := s.shot(); got != before {
		t.Errorf("after undo:\n%v\nwant, as before the delete:\n%v", got, before)
	}
	s.wantView(8, 2)
	wantDB()
	s.play("<S-Left*2>U")
	if got := s.shot(); got != after {
		t.Errorf("after redo:\n%v\nwant, as after the delete:\n%v", got, after)
	}
	s.wantView(8, 2)

	// A change made after a click away from the edges is as it always was.
	s.play("u").goTo(33, 8).click(14, 3)
	wantDB()
	before = s.shot()
	s.play("d<S-Left*4>u")
	if got := s.shot(); got != before {
		t.Errorf("after undo:\n%v\nwant, as before the delete:\n%v", got, before)
	}
	s.wantView(8, 2)
	wantDB()
}

// Clicks that mean nothing so far change nothing, the message that is up
// included: on the status line, with a modifier held, and in every mode
// but NORMAL, where a click must not be taken for a key either.
func TestClicksThatChangeNothing(t *testing.T) {
	unchanged := func(s *session, clicks string) {
		t.Helper()
		before, shot, mode := s.Screen(), s.shot(), s.Editor.Mode()
		drawing, selected := s.drawing(), ids(s.Editor.Selected())
		s.play(clicks)
		if after := s.Screen(); after != before {
			t.Errorf("%s changed the screen:\n%s\nwas:\n%s", clicks, after, before)
		}
		if after := s.shot(); after != shot {
			t.Errorf("%s moved the cursor to %d,%d of the screen, from %d,%d", clicks, after.x, after.y, shot.x, shot.y)
		}
		if got := s.Editor.Mode(); got != mode {
			t.Errorf("%s changed the mode to %v, from %v", clicks, got, mode)
		}
		if got := s.drawing(); got != drawing {
			t.Errorf("%s changed the drawing:\n%s\nwas:\n%s", clicks, got, drawing)
		}
		if got := ids(s.Editor.Selected()); got != selected {
			t.Errorf("%s changed the selection to %s, from %s", clicks, got, selected)
		}
	}

	s, api, _, _, _ := startScene(t)
	s.play("<Down*2>s")
	s.wantStatus(" NORMAL  4,9 │ Nothing here to select")
	unchanged(s, "<Click 3,13><Click 79,13>")                   // the status line
	unchanged(s, "<Click 80,3><Click 3,14><Click 500,500>")     // not on the screen
	unchanged(s, "<C-Click 3,2><A-Click 3,2><S-Click 3,2>")     // held for what is to come
	unchanged(s, "<C-A-Click 22,2><C-S-Click 5,7><Click 3,13>") // and again

	for _, into := range []string{
		"b<Right*3><Down*2>", "<Esc>l<Right*3>", "<Esc>thi", "<Esc><Up*6>e",
		"<Esc>v<Right*30>", "<Esc><Click 3,1>m<Right>", "<Esc>r<Right>", "<Esc><Right*20>aT", "<Esc>#", "s",
		"<Esc>q", "<Esc>w", "<Esc>o", "<Esc>E", "t",
	} {
		s.play(into)
		if s.Editor.Mode() == editor.Normal {
			t.Fatalf("%s left the editor in NORMAL mode", into)
		}
		unchanged(s, "<Click 3,2>")
		unchanged(s, "<Click 22,2><Click 40,9><Click 3,13>")
	}
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.click(3, 1)
	s.wantSelected(api)
}

// With the rulers showing, the cell clicked is the one under the mouse and
// the rulers themselves are not canvas. Where the screen is larger than
// the canvas, neither is what lies beyond its edge.
func TestClickBesideTheCanvas(t *testing.T) {
	s, api, db, _, _ := startScene(t)
	s.play("#u")
	if row := s.Term.Screen().Row(2); !strings.HasPrefix(row, "  1   ┌─────────┐") {
		t.Fatalf("the row under the ruler is %q, want the number of row 1 and the box four columns in", row)
	}
	s.click(6, 2)
	s.wantCursorOn(2, 1)
	s.wantSelected(api)
	for _, ruler := range [][2]int{{24, 0}, {0, 0}, {1, 4}, {3, 4}, {3, 2}} {
		before := s.Screen()
		s.click(ruler[0], ruler[1])
		if after := s.Screen(); after != before {
			t.Errorf("a click on the ruler at %v changed the screen:\n%s\nwas:\n%s", ruler, after, before)
		}
	}
	s.click(24, 4)
	s.wantCursorOn(20, 3)
	s.wantSelected(db)
	s.click(4, 1)
	s.wantCursorOn(0, 0)

	// A canvas of 12 by 5 on a screen of 30 by 10.
	s = startOn(t, diagram.New(12, 5), 30, 10).play("b<Right*11><Down*4><Enter>x<Esc>")
	s.wantCanvas(`
┌──────────┐░░░░░░░░░░░░░░░░░░
│          │░░░░░░░░░░░░░░░░░░
│    x     │░░░░░░░░░░░░░░░░░░
│          │░░░░░░░░░░░░░░░░░░
└──────────┘░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
`)
	for _, beyond := range [][2]int{{12, 0}, {11, 5}, {29, 8}, {12, 4}} {
		s.click(beyond[0], beyond[1])
		s.wantCursorOn(11, 4)
		s.wantSelected()
	}
	s.click(11, 0)
	s.wantCursorOn(11, 0)
	s.wantSelected(s.theBox())

	// A screen of one row has no status line: the row is canvas.
	s.play("<Esc><Resize 30x1>").click(5, 0)
	s.wantSelected(s.theBox())
}

// A click on either cell of a character two cells wide picks the text it
// is in, and the cursor is on the cell that was clicked.
func TestClickOnAWideCharacter(t *testing.T) {
	for x := 2; x <= 7; x++ {
		s := start(t, 40, 6).play("<Right*2><Down>t日本語<Esc>")
		s.wantCanvas("\n\n  日本語")
		s.click(x, 1)
		s.wantCursorOn(x, 1)
		s.wantSelected(s.Editor.Doc().Shapes()[0])
		s.wantCanvas("\n\n ◆日本語◆")
	}
}

// Random clicks among random keys, on screens of several sizes, one of
// them larger than the canvas. A click never changes the drawing or moves
// the view. One on a cell of the canvas in NORMAL mode puts the cursor
// under the mouse and leaves selected what was, or else one thing that is
// in that cell, whole if it is a group and not locked. Every other click
// leaves the screen exactly as it was.
func TestRandomClicks(t *testing.T) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>",
		"s", "a", "a", "v", "m", "r", "d", "c", "x", "p", "+", "g", "g", "G", "k", "K", "K", "u", "u", "U",
		"b", "l", "t", "e", "q", "T", "<Tab>", "<Enter>", "<Enter>", "<Esc>", "<Esc>", "<Esc>",
		"<Resize 30x10>", "<Resize 12x5>", "<Resize 80x20>", "<Resize 30x1>",
	}
	rng := rand.New(rand.NewSource(3))
	live, dead, picks, again, edge, grouped, passed := 0, 0, 0, 0, 0, 0, 0
	for round := 0; round < 21; round++ {
		s := startOn(t, diagram.New(60, 16), 30, 10).play(overlapping)
		// Random keys seldom make a group or lock a shape and leave it
		// so, so two rounds in three begin with the two boxes grouped,
		// and one of those with the text locked.
		if round%3 > 0 {
			s.click(3, 1).play("<Right*18>ag<Esc>")
		}
		if round%3 > 1 {
			s.click(5, 7).play("k")
		}
		var script strings.Builder
		x, y := 0, 0
		// pickedAt is the cell where the last click picked something, if
		// no key has been pressed since.
		pickedAt := diagram.Point{X: -1, Y: -1}
		for i := 0; i < 300; i++ {
			if rng.Intn(3) == 0 {
				pickedAt = diagram.Point{X: -1, Y: -1}
				k := keys[rng.Intn(len(keys))]
				if s.Editor.Mode() != editor.Normal && rng.Intn(2) == 0 {
					k = "<Esc>" // or most clicks would come in the middle of something
				}
				script.WriteString(k)
				steps, err := input.ParseScript(k)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.Step(steps[0]); err != nil {
					t.Fatal(err)
				}
				if err := s.Check(); err != nil {
					t.Fatalf("round %d: %v\nscript: %s", round, err, script.String())
				}
				continue
			}

			// The same place again, or where the shapes are if that is in
			// view, or anywhere, now and then off the screen.
			w, h := s.Editor.Size()
			shapes := diagram.Point{X: 2 + rng.Intn(29) - s.Editor.View().X, Y: rng.Intn(9) - s.Editor.View().Y}
			switch r := rng.Intn(8); {
			case r < 3:
			case r < 6 && shapes.X >= 0 && shapes.Y >= 0:
				x, y = shapes.X, shapes.Y
			default:
				x, y = rng.Intn(w+2), rng.Intn(h+2)
			}
			k := input.Key{Code: input.Press, X: x, Y: y}
			if rng.Intn(10) == 0 {
				k.Mod = []input.Mod{input.Ctrl, input.Alt, input.Shift}[rng.Intn(3)]
			}
			fmt.Fprintf(&script, "<Click %d,%d (modifiers %d)>", x, y, k.Mod)
			fail := func(format string, args ...any) {
				t.Helper()
				t.Fatalf("round %d: %s\nscript: %s\nscreen:\n%s", round, fmt.Sprintf(format, args...), script.String(), s.Screen())
			}

			scr := s.Term.Screen()
			canvasRows := h
			if h >= 2 {
				canvasRows = h - 1 // the last row is the status line
			}
			onCanvas := x < w && y < canvasRows && scr.At(x, y).Ch != '░'
			wantLive := onCanvas && k.Mod == 0 && s.Editor.Mode() == editor.Normal
			before, drawing, view, mode := s.Screen(), s.drawing(), s.Editor.View(), s.Editor.Mode()
			cursor, selected := s.shot(), ids(s.Editor.Selected())

			// The button goes down and is let go.
			for _, code := range []input.Code{input.Press, input.Release} {
				k.Code = code
				if err := s.Step(input.Step{Key: k}); err != nil {
					t.Fatal(err)
				}
				if err := s.Check(); err != nil {
					fail("%v", err)
				}
			}
			{
			}
			if got := s.drawing(); got != drawing {
				fail("the click changed the drawing to:\n%s\nfrom:\n%s", got, drawing)
			}
			if got := s.Editor.View(); got != view {
				fail("the click moved the view to %v, from %v", got, view)
			}
			if got := s.Editor.Mode(); got != mode {
				fail("the click changed the mode to %v, from %v", got, mode)
			}
			if !wantLive {
				dead++
				if got := s.Screen(); got != before {
					fail("a click that means nothing changed the screen, which was:\n%s", before)
				}
				if got := s.shot(); got.x != cursor.x || got.y != cursor.y {
					fail("a click that means nothing moved the cursor to %d,%d of the screen, from %d,%d", got.x, got.y, cursor.x, cursor.y)
				}
				if got := ids(s.Editor.Selected()); got != selected {
					fail("a click that means nothing selected %s, where it was %s", got, selected)
				}
				continue
			}

			live++
			if x < 4 || y < 2 || x >= w-4 || y >= canvasRows-2 {
				edge++ // where the keys would have had the view move
			}
			if got := s.shot(); got.x != x || got.y != y {
				fail("the cursor is at %d,%d of the screen, not under the mouse", got.x, got.y)
			}
			at := s.Editor.Cursor()
			if want := (diagram.Point{X: view.X + x, Y: view.Y + y}); at != want {
				fail("the cursor is on %v of the canvas, want %v", at, want)
			}
			// What can be picked in the cell: a shape, or all of its group.
			doc := s.Editor.Doc()
			var units []string
			for _, sh := range doc.Pick(at) {
				if unit := ids(doc.Together(sh)); !doc.Locked(sh) && !slices.Contains(units, unit) {
					units = append(units, unit)
				}
			}
			now := ids(s.Editor.Selected())
			if len(units) == 0 {
				if now != selected {
					fail("the click selected %s where nothing can be picked; %s was selected", now, selected)
				}
				if len(doc.Pick(at)) > 0 {
					passed++
				}
				continue
			}
			picks++
			if !slices.Contains(units, now) {
				fail("the click selected %s, which is not one of the things under it: %q", now, units)
			}
			if len(s.Editor.Selected()) > 1 {
				grouped++
			}
			if len(units) > 1 && at == pickedAt {
				// A second click on the cell: the next thing under it.
				again++
				if now == selected {
					fail("a second click on a cell with %d things in it left %s selected", len(units), now)
				}
			}
			pickedAt = at
		}
	}
	if live < 1000 || dead < 1000 || edge < 300 {
		t.Errorf("%d clicks were on the canvas in NORMAL mode, %d of them near the edge of the view, and %d meant nothing, so those were hardly tried", live, edge, dead)
	}
	if picks < 200 || again < 20 || grouped < 20 || passed < 20 {
		t.Errorf("%d clicks picked something, %d of them a second thing in the same cell and %d a group, and %d passed over what was locked, so those were hardly tried", picks, again, grouped, passed)
	}
}

// drag presses the left button on one cell of the screen, moves the mouse
// to another as a terminal reports it, a cell at a time and some cells
// twice, and lets the button go there.
func (s *session) drag(x0, y0, x1, y1 int) *session {
	s.t.Helper()
	return s.play(fmt.Sprintf("<Press %d,%d>%s<Release %d,%d>", x0, y0, mousePath(x0, y0, x1, y1), x1, y1))
}

// mousePath is the reports of the mouse moving from one cell of the screen
// to another with the button held: one for each cell on the way, across
// and down at once for as long as it has both ways to go, and every third
// of them twice.
func mousePath(x0, y0, x1, y1 int) string {
	path := ""
	for n := 1; x0 != x1 || y0 != y1; n++ {
		x0 += min(max(x1-x0, -1), 1)
		y0 += min(max(y1-y0, -1), 1)
		path += fmt.Sprintf("<Drag %d,%d>", x0, y0)
		if n%3 == 0 {
			path += fmt.Sprintf("<Drag %d,%d>", x0, y0)
		}
	}
	return path
}

// A shape is moved by pressing the button on it and moving the mouse: it
// is in MOVE mode while the button is down, the lines on it follow, and
// letting go finishes the move, which is one step for undo.
func TestDragMovesTheShape(t *testing.T) {
	s, _, db, line, _ := startScene(t)
	s.play("<Press 22,1>")
	s.wantSelected(db)
	s.wantMode(editor.Normal)
	s.play("<Drag 23,2><Drag 23,2><Drag 24,3><Drag 26,4>")
	s.wantMode(editor.Move)
	s.wantStatus(" MOVE  26,4  +4,+3 │ Enter done  Esc put back")
	s.wantCursor(26, 4)
	s.wantCanvas(`

  ┌─────────┐
  │         │
  │   api   ├─────┐
  │         │     │     ┌────◆────┐
  └─────────┘     │     │         │
                  └─────◆   db    ◆
    notes               │         │
                        └────◆────┘
`)
	s.wantHistory(6, 0)

	s.play("<Release 26,4>")
	s.wantMode(editor.Normal)
	s.wantSelected(db)
	s.wantStatus(" NORMAL  26,4  1 selected │ m move")
	s.wantCursorOn(26, 4)
	if db.Rect != (diagram.Rect{X: 24, Y: 4, W: 11, H: 5}) {
		t.Errorf("the box is at %+v, want it 4 columns right and 3 rows down of 20,1", db.Rect)
	}
	if why := misattached(s.Editor.Doc(), line); why != "" || line.Ends[1].Attach.Box != db.ID() {
		t.Errorf("the line %v is no longer on the box it was on: %s", line.Points, why)
	}
	s.wantHistory(7, 0)

	// Undo goes back to where the button went down, with the box selected.
	s.play("<Right*9>u")
	s.wantStatus(" NORMAL  22,1  1 selected │ Undid move: U redoes it")
	if db.Rect != (diagram.Rect{X: 20, Y: 1, W: 11, H: 5}) {
		t.Errorf("after undo the box is at %+v, want it back at 20,1", db.Rect)
	}
	s.play("U")
	s.wantStatus(" NORMAL  26,4  1 selected │ Redid move: u undoes it")
	if db.Rect != (diagram.Rect{X: 24, Y: 4, W: 11, H: 5}) {
		t.Errorf("after redo the box is at %+v, want it at 24,4", db.Rect)
	}
}

// A drag does what s, m, the arrow keys and Enter do: the same drawing,
// the same screen and the same cursor, however the terminal reports the
// way the mouse went.
func TestDragDoesWhatMDoes(t *testing.T) {
	type cell struct{ x, y int }
	tests := []struct {
		name     string
		before   string // played in both editors first
		from, to cell
		selected bool // before leaves selected what is dragged
		stopped  bool // the canvas ends before the mouse does
	}{
		{name: "a box with a line on it", from: cell{22, 1}, to: cell{30, 6}},
		{name: "the other box, by the cell beside its corner", from: cell{2, 2}, to: cell{5, 4}},
		{name: "a box past the box it is joined to", from: cell{25, 5}, to: cell{6, 9}},
		{name: "a box as far as the line on it lets it go", from: cell{25, 5}, to: cell{2, 9}, stopped: true},
		{name: "a line, which comes off its boxes", from: cell{15, 3}, to: cell{15, 8}},
		{name: "a text", from: cell{5, 7}, to: cell{40, 10}},
		{name: "a box to the edge of the canvas", from: cell{3, 1}, to: cell{1, 0}},
		{name: "a box past the edge of the canvas", from: cell{3, 1}, to: cell{0, 0}, stopped: true},
		{name: "two shapes that are selected", before: "<Up*6>s<Down*6>a", from: cell{3, 1}, to: cell{6, 2}, selected: true},
		{name: "a group", before: "<Up*6>s<Right*20>ag<Esc>", from: cell{24, 5}, to: cell{29, 8}},
		{name: "a selected line under a box", before: overlapping[len(scene):] + "<Up*5>ss", from: cell{7, 3}, to: cell{10, 3}, selected: true},
	}
	for _, tt := range tests {
		for _, report := range []string{"every cell", "the last cell", "the button let go"} {
			t.Run(tt.name+", "+report, func(t *testing.T) {
				keys := start(t, 80, 14).play(scene + tt.before)
				mouse := start(t, 80, 14).play(scene + tt.before)

				keys.goTo(tt.from.x, tt.from.y)
				if !tt.selected {
					keys.play("s")
				}
				keys.play("m")
				for _, arrows := range []struct {
					key string
					n   int
				}{{"Right", tt.to.x - tt.from.x}, {"Left", tt.from.x - tt.to.x}, {"Down", tt.to.y - tt.from.y}, {"Up", tt.from.y - tt.to.y}} {
					if arrows.n > 0 {
						keys.play(fmt.Sprintf("<%s*%d>", arrows.key, arrows.n))
					}
				}
				keys.play("<Enter>")

				path := ""
				switch report {
				case "every cell":
					path = mousePath(tt.from.x, tt.from.y, tt.to.x, tt.to.y)
				case "the last cell":
					path = fmt.Sprintf("<Drag %d,%d>", tt.to.x, tt.to.y)
				}
				mouse.play(fmt.Sprintf("<Press %d,%d>%s<Release %d,%d>", tt.from.x, tt.from.y, path, tt.to.x, tt.to.y))

				if got, want := mouse.drawing(), keys.drawing(); got != want {
					t.Fatalf("the drag leaves the drawing:\n%s\nthe keys:\n%s", got, want)
				}
				if got, want := ids(mouse.Editor.Selected()), ids(keys.Editor.Selected()); got != want {
					t.Errorf("the drag leaves %s selected, the keys %s", got, want)
				}
				mouse.wantMode(editor.Normal)
				mouse.wantCursorOn(tt.to.x, tt.to.y)
				if u, _ := mouse.Editor.History(); u != func() int { u, _ := keys.Editor.History(); return u }() {
					t.Errorf("the drag is %d steps for undo, not as many as the keys make", u)
				}
				if tt.stopped {
					return // the keys leave the cursor with the shape, the mouse under the mouse
				}
				if got, want := mouse.Screen(), keys.Screen(); got != want {
					t.Errorf("the drag shows:\n%s\nthe keys show:\n%s", got, want)
				}
				if got, want := mouse.shot(), keys.shot(); got != want {
					t.Errorf("the drag leaves the cursor at %d,%d of the screen, the keys at %d,%d", got.x, got.y, want.x, want.y)
				}
			})
		}
	}
}

// What is dragged is what is selected, not what a second click would have
// gone on to: a box that was just clicked moves, and not the line behind
// it. The line is dragged once a second click has picked it.
func TestDragTakesWhatIsSelected(t *testing.T) {
	s := start(t, 80, 14).play(overlapping)
	shapes := s.Editor.Doc().Shapes()
	api, behind := shapes[0].(*diagram.Box), shapes[5].(*diagram.Line)

	s.click(7, 3)
	s.wantSelected(api)
	s.wantStatus(" NORMAL  7,3  1 selected │ Box \"api\": 1 of 2 here")
	s.drag(7, 3, 7, 5)
	s.wantSelected(api)
	if api.Rect.Y != 3 || behind.Points[0] != (diagram.Point{X: 7, Y: 0}) {
		t.Errorf("the box is on row %d and the line starts at %v, want the box two rows down and the line where it was", api.Rect.Y, behind.Points[0])
	}

	// A click on the cell is still a click, also from a terminal that
	// reports the cell again while the button is down.
	s.click(7, 5)
	s.wantSelected(api)
	s.play("<Press 7,5><Drag 7,5><Drag 7,5><Release 7,5>")
	s.wantSelected(behind)
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  7,5  1 selected │ Line: 2 of 2 here")
	s.wantHistory(9, 0)

	s.drag(7, 5, 9, 4)
	s.wantSelected(behind)
	if api.Rect.Y != 3 || behind.Points[0] != (diagram.Point{X: 9, Y: 0}) {
		t.Errorf("the box is on row %d and the line starts at %v, want the box where it was and the line two columns on", api.Rect.Y, behind.Points[0])
	}

	// With several shapes selected, a press on one of them keeps them
	// all for the drag, and a click on it picks it alone, as s does.
	s.play("<Esc>").click(4, 7).play("<Right*20><Up*5>a")
	s.wantSelected(shapes[2], shapes[3])
	s.drag(5, 7, 6, 8)
	s.wantSelected(shapes[2], shapes[3])
	if at, db := shapes[3].(*diagram.Text).At, shapes[2].(*diagram.Box).Rect; at != (diagram.Point{X: 5, Y: 8}) || db.X != 21 || db.Y != 2 {
		t.Errorf("the text is at %v and the box at %+v, want both a column right and a row down", at, db)
	}
	s.click(6, 8)
	s.wantSelected(shapes[3])
}

// A drag that is given up with Esc leaves everything as it was, and what
// the mouse does after that, until its button goes down again, is not
// part of any drag. A key that moves the selection takes over from the
// mouse in the same way.
func TestEscPutsADragBack(t *testing.T) {
	s, _, db, _, _ := startScene(t)
	s.click(22, 1)
	before, shot, drawing := s.Screen(), s.shot(), s.drawing()

	s.play("<Press 22,1><Drag 25,3><Drag 30,6>")
	s.wantMode(editor.Move)
	s.play("<Esc>")
	if got := s.drawing(); got != drawing {
		t.Errorf("after Esc the drawing is:\n%s\nwant:\n%s", got, drawing)
	}
	if got := s.shot(); got != shot {
		t.Errorf("after Esc:\n%v\nwant:\n%v", got, shot)
	}
	s.wantSelected(db)
	s.wantHistory(6, 0)
	s.play("<Drag 31,6><Drag 40,9><Release 40,9>")
	if got := s.Screen(); got != before {
		t.Errorf("the mouse went on after Esc and the screen shows:\n%s\nwant:\n%s", got, before)
	}

	// An arrow key in the middle of a drag: the keys have the move now.
	s.play("<Press 22,1><Drag 24,1><Right>")
	s.wantStatus(" MOVE  25,1  +3,+0 │ ")
	s.play("<Drag 30,5><Release 30,5>")
	s.wantStatus(" MOVE  25,1  +3,+0 │ ")
	s.play("<Down><Enter>")
	s.wantMode(editor.Normal)
	if db.Rect.X != 23 || db.Rect.Y != 2 {
		t.Errorf("the box is at %d,%d, want 23,2", db.Rect.X, db.Rect.Y)
	}

	// If the terminal never says that the button was let go, as when it
	// is let go outside the window, the move is still on. The next time
	// the button is let go ends it.
	s.play("<Press 25,2><Drag 26,2>")
	s.wantMode(editor.Move)
	s.play("<Press 40,9>")
	s.wantMode(editor.Move)
	s.wantStatus(" MOVE  26,2  +1,+0 │ ")
	s.play("<Release 27,3>")
	s.wantMode(editor.Normal)
	if db.Rect.X != 25 || db.Rect.Y != 3 {
		t.Errorf("the box is at %d,%d, want 25,3", db.Rect.X, db.Rect.Y)
	}
}

// A drag there and back is no change, and no click either: what was
// selected stays selected.
func TestDragThereAndBack(t *testing.T) {
	s, api, _, _, notes := startScene(t)
	s.play("<Up*6>s<Down*6>a")
	s.wantSelected(api, notes)
	drawing := s.drawing()
	s.play("<Press 3,1><Drag 4,2><Drag 9,6><Drag 3,2><Drag 3,1><Release 3,1>")
	s.wantMode(editor.Normal)
	s.wantSelected(api, notes)
	s.wantHistory(6, 0)
	if got := s.drawing(); got != drawing {
		t.Errorf("the drawing is:\n%s\nwant it as it was:\n%s", got, drawing)
	}
	s.wantStatus(" NORMAL  3,1  2 selected │ m move")
}

// A drag that does not begin on a shape that can be picked moves nothing,
// and the cursor stays where the button went down.
func TestDragFromNothing(t *testing.T) {
	s, api, _, _, notes := startScene(t)
	drawing := s.drawing()
	s.play("<Press 40,9><Drag 41,9><Drag 30,4><Release 22,2>")
	s.wantMode(editor.Normal)
	s.wantCursorOn(40, 9)
	s.wantSelected()

	// With something selected somewhere else, too.
	s.click(3, 1).play("<Press 40,9><Drag 41,9><Drag 30,4><Release 22,2>")
	s.wantCursorOn(40, 9)
	s.wantSelected(api)

	s.click(5, 7).play("k")
	s.play("<Press 6,7><Drag 7,7><Drag 9,9><Release 9,9>")
	s.wantCursorOn(6, 7)
	s.wantStatus(" NORMAL  6,7 │ Text \"notes\" is locked: K unlocks it")
	s.play("K")
	if got := s.drawing(); got != drawing {
		t.Errorf("the drawing is:\n%s\nwant it as it was:\n%s", got, drawing)
	}
	s.wantSelected(notes)

	// The button with a modifier held, and a drag while a box is placed.
	before := s.Screen()
	s.play("<C-Press 3,1><C-Drag 5,2><C-Release 5,2>")
	if got := s.Screen(); got != before {
		t.Errorf("a drag with Ctrl held changed the screen:\n%s\nwas:\n%s", got, before)
	}
	s.play("<Esc>b<Right*3><Down*2>")
	before = s.Screen()
	s.play("<Press 3,1><Drag 5,2><Release 5,2>")
	if got := s.Screen(); got != before {
		t.Errorf("a drag in BOX mode changed the screen:\n%s\nwas:\n%s", got, before)
	}
}

// The selection stops at the edge of the canvas and comes away from it
// when the mouse comes back. The mouse can go on beyond the canvas, onto
// the status line and off the screen; the cursor stays on the nearest
// cell of the canvas.
func TestDragStopsAtTheEdgeOfTheCanvas(t *testing.T) {
	s := startOn(t, diagram.New(40, 12), 100, 16).play("<Right*2><Down>b<Right*5><Down*2><Enter>a<Esc>")
	box := s.theBox()
	at := func(x, y int) {
		t.Helper()
		if box.Rect.X != x || box.Rect.Y != y {
			t.Errorf("the box is at %d,%d, want %d,%d", box.Rect.X, box.Rect.Y, x, y)
		}
	}
	s.play("<Press 3,1><Drag 2,1><Drag 0,0>")
	at(0, 0)
	s.wantStatus(" MOVE  0,0  -2,-1 │ No room: the selection has reached the edge of the canvas")
	s.play("<Drag 0,0>")
	s.wantStatus(" MOVE  0,0  -2,-1 │ No room: the selection has reached the edge of the canvas")
	s.play("<Drag 1,1>")
	at(0, 1)
	s.wantStatus(" MOVE  1,1  -2,+0 │ Enter done")
	s.play("<Drag 5,3>")
	at(4, 3)

	// Beyond the canvas, where the screen shows none of it.
	s.play("<Drag 55,13>")
	at(34, 9)
	s.wantCursorOn(39, 11)
	s.wantStatus(" MOVE  39,11  +32,+8 │ No room")
	// On the status line and off the screen.
	s.play("<Drag 20,15>")
	at(19, 9)
	s.wantCursorOn(20, 11)
	s.play("<Drag 70,40>")
	at(34, 9)
	s.play("<Release 10,15>")
	at(9, 9)
	s.wantMode(editor.Normal)
	s.wantCursorOn(10, 11)
	s.wantHistory(3, 0)
}

// A drag does not move the view, wherever on the screen it goes, so what
// is dragged stays under the mouse.
func TestDragLeavesTheViewWhereItIs(t *testing.T) {
	s, _, db, _, _ := startSceneOn(t, 30, 10)
	s.goTo(33, 8).click(12, 0)
	s.wantSelected(db)
	s.wantView(8, 2)
	before := s.shot()

	s.play("<Press 12,0>" + mousePath(12, 0, 29, 8))
	s.wantView(8, 2)
	s.wantCursor(29, 8)
	s.wantStatus(" MOVE  37,10  +17,+8")
	s.play(mousePath(29, 8, 0, 0))
	s.wantView(8, 2)
	s.wantCursor(0, 0)
	s.play("<Esc>")
	if got := s.shot(); got != before {
		t.Errorf("after Esc:\n%v\nwant:\n%v", got, before)
	}
	s.wantView(8, 2)

	s.drag(12, 0, 1, 8)
	s.wantView(8, 2)
	s.wantCursor(1, 8)
	if db.Rect.X != 9 || db.Rect.Y != 9 {
		t.Errorf("the box is at %d,%d, want 9,9", db.Rect.X, db.Rect.Y)
	}
	// And Esc in a move with the keys, begun where a click put the
	// cursor, puts the view back as well.
	s.click(1, 8)
	before = s.shot()
	s.play("m<Right*12><Up*3><Esc>")
	if got := s.shot(); got != before {
		t.Errorf("after Esc in a move with the keys:\n%v\nwant:\n%v", got, before)
	}
	s.wantView(8, 2)
}

// With the grid on, what is dragged goes from line to line as the arrow
// keys take it, to the line nearest to where the mouse would have it.
func TestDragOnTheGrid(t *testing.T) {
	s, api, db, _, _ := startScene(t)
	s.play("#g")
	at := func(b *diagram.Box, x, y int) {
		t.Helper()
		if b.Rect.X != x || b.Rect.Y != y {
			t.Errorf("the box is at %d,%d, want %d,%d", b.Rect.X, b.Rect.Y, x, y)
		}
	}
	// Across, the lines are four columns apart, and the box is on one.
	s.play("<Press 22,1><Drag 23,1>")
	s.wantStatus(" MOVE  23,1  +0,+0 │ ")
	at(db, 20, 1)
	s.play("<Drag 24,1>") // half way to the next line
	s.wantStatus(" MOVE  24,1  +4,+0 │ ")
	at(db, 24, 1)
	s.play("<Drag 25,1><Drag 26,1><Drag 27,1>")
	at(db, 24, 1)
	s.play("<Drag 28,1>")
	at(db, 28, 1)
	// Back the same way it is the same lines for the same cells: half
	// way between two lines belongs to the one on the right.
	s.play("<Drag 27,1>")
	at(db, 24, 1)
	s.play("<Drag 28,1><Drag 28,1>")
	at(db, 28, 1)
	s.play("<Drag 26,1>")
	at(db, 24, 1)
	// Several lines at once, both ways.
	s.play("<Drag 41,1>")
	at(db, 40, 1)
	s.play("<Drag 22,1>")
	at(db, 20, 1)
	// Down, the lines are two rows apart, and the box is between two.
	s.play("<Drag 22,2>")
	at(db, 20, 2)
	s.wantStatus(" MOVE  22,2  +0,+1 │ ")
	s.play("<Drag 22,3>")
	at(db, 20, 4)
	// Back in the row it set out from, it is on its own row again, which
	// is on no line, and the same goes for the column.
	s.play("<Drag 22,1>")
	at(db, 20, 1)
	s.wantStatus(" MOVE  22,1  +0,+0 │ ")
	s.play("<Drag 30,0>")
	at(db, 28, 0)
	s.play("<Drag 22,0>")
	at(db, 20, 0)
	s.play("<Drag 27,6><Release 27,6>")
	at(db, 24, 6)
	s.wantMode(editor.Normal)
	s.wantCursorOn(27, 6)

	// The other box is two columns from the edge, with the next line on
	// the edge: one column is not half way, two are, and further there
	// is no line.
	s.play("<Press 3,1><Drag 2,1>")
	at(api, 2, 1)
	s.play("<Drag 1,1>")
	at(api, 0, 1)
	s.wantStatus(" MOVE  1,1  -2,+0 │ ")
	s.play("<Drag 0,1>")
	at(api, 0, 1)
	s.wantStatus(" MOVE", "No grid line or guide further that way")
	s.play("<Esc>")
	at(api, 2, 1)

	// Where a shape began is a place to stop at like a line, whichever
	// side the mouse comes from. With lines eight columns apart this box
	// has one two columns to its left and one six to its right.
	s.play("<Esc>#s<C-u>8x4<Enter>")
	for _, to := range []struct{ mouse, box int }{
		{3, 2}, {4, 2}, {5, 2}, {6, 8}, {9, 8}, {5, 2}, {9, 8}, {4, 2}, {2, 2}, {1, 0}, {2, 2},
		{20, 16}, {5, 2}, {20, 16}, {2, 2}, {0, 0}, {5, 2}, {0, 0}, {6, 8}, {1, 0}, {3, 2},
	} {
		s.play("<Press 3,1>" + fmt.Sprintf("<Drag %d,1>", to.mouse))
		at(api, to.box, 1)
	}
	for _, to := range []struct{ mouse, box int }{{9, 8}, {5, 2}, {20, 16}, {4, 2}, {0, 0}, {5, 2}, {1, 0}, {2, 2}, {3, 2}} {
		s.play(fmt.Sprintf("<Drag %d,1>", to.mouse))
		at(api, to.box, 1)
	}
}

// A box is resized by pressing the button on one of its corners and
// moving the mouse: it is in RESIZE mode while the button is down, the
// corner goes with the mouse and the opposite corner stays, the lines on
// the box follow, and letting go finishes it, which is one step for undo.
func TestDragACornerResizesTheBox(t *testing.T) {
	s, _, db, line, _ := startScene(t)
	s.play("<Press 30,5>")
	s.wantSelected(db)
	s.wantMode(editor.Normal)
	s.play("<Drag 31,6><Drag 31,6><Drag 33,7>")
	s.wantMode(editor.Resize)
	s.wantStatus(" RESIZE  33,7  14x7 │ Enter done  Esc put back  Tab next corner")
	s.wantCursor(33, 7)
	s.wantCanvas(`

  ┌─────────┐       ┌─────◆──────┐
  │         │       │            │
  │   api   ├───────┤            │
  │         │       ◆     db     ◆
  └─────────┘       │            │
                    │            │
    notes           └─────◆──────┘
`)
	s.wantHistory(6, 0)

	s.play("<Release 33,7>")
	s.wantMode(editor.Normal)
	s.wantSelected(db)
	s.wantStatus(" NORMAL  33,7  1 selected │ m move")
	s.wantCursorOn(33, 7)
	if db.Rect != (diagram.Rect{X: 20, Y: 1, W: 14, H: 7}) {
		t.Errorf("the box is %+v, want it 3 columns wider and 2 rows taller than 11 by 5 at 20,1", db.Rect)
	}
	if why := misattached(s.Editor.Doc(), line); why != "" || line.Ends[1].Attach.Box != db.ID() {
		t.Errorf("the line %v is no longer on the box it was on: %s", line.Points, why)
	}
	s.wantHistory(7, 0)

	// Undo goes back to where the button went down, with the box selected.
	s.play("<Left*9>u")
	s.wantStatus(" NORMAL  30,5  1 selected │ Undid resize: U redoes it")
	if db.Rect != (diagram.Rect{X: 20, Y: 1, W: 11, H: 5}) {
		t.Errorf("after undo the box is %+v, want it 11 by 5 again", db.Rect)
	}
	s.play("U")
	s.wantStatus(" NORMAL  33,7  1 selected │ Redid resize: u undoes it")
	if db.Rect != (diagram.Rect{X: 20, Y: 1, W: 14, H: 7}) {
		t.Errorf("after redo the box is %+v, want it 14 by 7", db.Rect)
	}

	// A corner that comes past the end of a line pushes it along in front
	// of it, and a box too small for its label says so.
	s.play("<Press 20,1><Drag 22,5>")
	s.wantStatus(" RESIZE  22,5  12x3 │ Enter done")
	s.play("<Drag 22,6>")
	s.wantStatus(" RESIZE  22,6  12x2 │ Label does not fit the box. Cut: \"db\"")
	s.play("<Release 22,6>")
	s.wantStatus(" NORMAL  22,6  1 selected │ Label does not fit the box. Cut: \"db\"")
	if db.Rect != (diagram.Rect{X: 22, Y: 6, W: 12, H: 2}) {
		t.Errorf("the box is %+v, want its top left corner at 22,6 and the bottom right where it was", db.Rect)
	}
	if why := misattached(s.Editor.Doc(), line); why != "" || line.Ends[1].Attach.Box != db.ID() {
		t.Errorf("the line %v is no longer on the box it was on: %s", line.Points, why)
	}
}

// A drag by a corner does what s, r, the arrow keys and Enter do with the
// cursor on that corner: the same drawing, the same screen and the same
// cursor, however the terminal reports the way the mouse went.
func TestDragACornerDoesWhatRDoes(t *testing.T) {
	type cell struct{ x, y int }
	tests := []struct {
		name     string
		before   string // played in both editors first
		from, to cell
		selected bool // before leaves selected what is dragged
		stopped  bool // the corner can go no further before the mouse stops
	}{
		{name: "the bottom right corner, out", from: cell{30, 5}, to: cell{36, 8}},
		{name: "the bottom right corner, in", from: cell{30, 5}, to: cell{26, 4}},
		{name: "the top left corner, past the line on that side", from: cell{20, 1}, to: cell{23, 4}},
		{name: "the top right corner, up and out", from: cell{30, 1}, to: cell{34, 0}},
		{name: "the bottom left corner, down and out", from: cell{2, 5}, to: cell{0, 8}},
		{name: "the top right corner of the other box, towards the box it is joined to", from: cell{12, 1}, to: cell{17, 2}},
		{name: "a corner to the corner of the canvas", from: cell{2, 1}, to: cell{0, 0}},
		{name: "a corner past the opposite corner", from: cell{30, 5}, to: cell{15, 0}, stopped: true},
		{name: "a corner across only", from: cell{30, 5}, to: cell{40, 5}},
		{name: "two boxes that are selected, by a corner of the first", before: "<Up*6>s<Right*20>a", from: cell{12, 5}, to: cell{14, 7}, selected: true},
		{name: "two boxes that are selected, by a corner of the second", before: "<Up*6>s<Right*20>a", from: cell{20, 5}, to: cell{18, 8}, selected: true},
		{name: "a group, by a corner of all of it", before: "<Up*6>s<Right*20>ag<Esc>", from: cell{30, 5}, to: cell{38, 8}},
		{name: "a group, by another corner of all of it, made smaller", before: "<Up*6>s<Right*20>ag<Esc>", from: cell{2, 1}, to: cell{8, 2}},
		{name: "a selected box by a corner that a text is on", before: "<Up*6><Left*7>thi<Esc><Left*2><Down>s<Up>", from: cell{2, 1}, to: cell{1, 0}, selected: true},
	}
	for _, tt := range tests {
		for _, report := range []string{"every cell", "the last cell", "the button let go"} {
			t.Run(tt.name+", "+report, func(t *testing.T) {
				keys := start(t, 80, 14).play(scene + tt.before)
				mouse := start(t, 80, 14).play(scene + tt.before)

				keys.goTo(tt.from.x, tt.from.y)
				if !tt.selected {
					keys.play("s")
				}
				keys.play("r")
				keys.wantMode(editor.Resize)
				keys.wantCursorOn(tt.from.x, tt.from.y)
				for _, arrows := range []struct {
					key string
					n   int
				}{{"Right", tt.to.x - tt.from.x}, {"Left", tt.from.x - tt.to.x}, {"Down", tt.to.y - tt.from.y}, {"Up", tt.from.y - tt.to.y}} {
					if arrows.n > 0 {
						keys.play(fmt.Sprintf("<%s*%d>", arrows.key, arrows.n))
					}
				}
				keys.play("<Enter>")

				path := ""
				switch report {
				case "every cell":
					path = mousePath(tt.from.x, tt.from.y, tt.to.x, tt.to.y)
				case "the last cell":
					path = fmt.Sprintf("<Drag %d,%d>", tt.to.x, tt.to.y)
				}
				was := mouse.drawing()
				mouse.play(fmt.Sprintf("<Press %d,%d>%s", tt.from.x, tt.from.y, path))
				if path != "" {
					mouse.wantMode(editor.Resize)
				}
				mouse.play(fmt.Sprintf("<Release %d,%d>", tt.to.x, tt.to.y))

				if got := mouse.drawing(); got == was {
					t.Fatalf("the drag has changed nothing:\n%s", got)
				}
				if got, want := mouse.drawing(), keys.drawing(); got != want {
					t.Fatalf("the drag leaves the drawing:\n%s\nthe keys:\n%s", got, want)
				}
				if got, want := ids(mouse.Editor.Selected()), ids(keys.Editor.Selected()); got != want {
					t.Errorf("the drag leaves %s selected, the keys %s", got, want)
				}
				mouse.wantMode(editor.Normal)
				mouse.wantCursorOn(tt.to.x, tt.to.y)
				if u, _ := mouse.Editor.History(); u != func() int { u, _ := keys.Editor.History(); return u }() {
					t.Errorf("the drag is %d steps for undo, not as many as the keys make", u)
				}
				mouse.play("u")
				mouse.wantStatus(" NORMAL", "Undid resize")
				if got := mouse.drawing(); got != was {
					t.Errorf("after undo the drawing is:\n%s\nwant:\n%s", got, was)
				}
				mouse.play("U")
				if tt.stopped {
					return // the keys leave the cursor on the corner, the mouse under the mouse
				}
				keys.play("uU")
				if got, want := mouse.Screen(), keys.Screen(); got != want {
					t.Errorf("the drag shows:\n%s\nthe keys show:\n%s", got, want)
				}
				if got, want := mouse.shot(), keys.shot(); got != want {
					t.Errorf("the drag leaves the cursor at %d,%d of the screen, the keys at %d,%d", got.x, got.y, want.x, want.y)
				}
			})
		}
	}
}

// Only a corner that r could have hold of is one for the mouse: the four
// corner cells of a box that is selected, or that the button going down
// selects. Everywhere else on a shape a drag is a move.
func TestDragBesideACornerMoves(t *testing.T) {
	s, api, db, line, notes := startScene(t)
	size := func(b *diagram.Box, w, h int) {
		t.Helper()
		if b.Rect.W != w || b.Rect.H != h {
			t.Errorf("the box is %d by %d, want %d by %d", b.Rect.W, b.Rect.H, w, h)
		}
	}
	// The cells next to a corner, on the border and inside.
	for _, from := range []diagram.Point{{X: 29, Y: 5}, {X: 30, Y: 4}, {X: 29, Y: 4}, {X: 21, Y: 1}, {X: 20, Y: 2}} {
		s.play(fmt.Sprintf("<Press %d,%d><Drag %d,%d>", from.X, from.Y, from.X+1, from.Y+1))
		s.wantMode(editor.Move)
		s.play("<Esc>")
		size(db, 11, 5)
	}
	// The end of a line, and the first letter of a text.
	s.play("<Press 13,3><Drag 13,4>")
	s.wantSelected(line)
	s.wantMode(editor.Move)
	s.play("<Esc><Press 4,7><Drag 5,7>")
	s.wantSelected(notes)
	s.wantMode(editor.Move)
	s.play("<Esc>")

	// A text that is on the corner is what the button picks there, and
	// what the drag moves. The box under it is picked by a second click,
	// and then the corner is the box's.
	s.play("<Esc>").goTo(30, 5).play("tx<Esc>")
	x := s.Editor.Doc().Shapes()[4]
	s.drag(30, 5, 32, 6)
	s.wantSelected(x)
	size(db, 11, 5)
	if at := x.(*diagram.Text).At; at != (diagram.Point{X: 32, Y: 6}) {
		t.Errorf("the text is at %v, want it at 32,6, where it was dragged", at)
	}
	s.play("u").click(30, 5).click(30, 5)
	s.wantSelected(db)
	s.play("<Press 30,5><Drag 32,6>")
	s.wantMode(editor.Resize)
	s.play("<Release 32,6>")
	size(db, 13, 6)
	s.play("u")

	// With a group selected, which r resizes as one by the corners of the
	// area it takes up, those are the corners: a drag by another corner
	// of one of its boxes moves the group.
	s.play("<Esc>").click(3, 1).play("<Right*20>ag<Esc>")
	s.play("<Press 12,5><Drag 13,6>")
	s.wantSelected(api, db)
	s.wantMode(editor.Move)
	s.play("<Esc><Press 20,1><Drag 21,2>")
	s.wantMode(editor.Move)
	s.play("<Esc><Press 2,5><Drag 1,6>")
	s.wantMode(editor.Resize)
	s.wantStatus(" RESIZE  1,6  30x6 │ ")
	s.play("<Esc>G<Esc>")

	// A box that is locked is not picked, so there is nothing to drag,
	// and a modifier held with the button leaves the corner alone.
	s.click(22, 2).play("k")
	before := s.drawing()
	s.play("<Press 30,1><Drag 32,0><Release 32,0>")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  30,1 │ Box \"db\" is locked: K unlocks it")
	s.play("<C-Press 2,1><C-Drag 1,0><C-Release 1,0>")
	if got := s.drawing(); got != before {
		t.Errorf("the drawing is:\n%s\nwant it as it was:\n%s", got, before)
	}
}

// A box of 2 by 2 is nothing but corners, so a drag on it resizes it by
// the corner under the mouse and never moves it.
func TestDragABoxThatIsAllCorners(t *testing.T) {
	s := startOn(t, diagram.New(40, 12), 60, 14).play("<Right*10><Down*5>b<Right><Down><Enter><Esc>")
	box := s.theBox()
	for _, tt := range []struct {
		from, to diagram.Point
		want     diagram.Rect
	}{
		{diagram.Point{X: 11, Y: 6}, diagram.Point{X: 14, Y: 8}, diagram.Rect{X: 10, Y: 5, W: 5, H: 4}},
		{diagram.Point{X: 10, Y: 5}, diagram.Point{X: 8, Y: 4}, diagram.Rect{X: 8, Y: 4, W: 4, H: 3}},
		{diagram.Point{X: 11, Y: 5}, diagram.Point{X: 12, Y: 3}, diagram.Rect{X: 10, Y: 3, W: 3, H: 4}},
		{diagram.Point{X: 10, Y: 6}, diagram.Point{X: 7, Y: 6}, diagram.Rect{X: 7, Y: 5, W: 5, H: 2}},
		{diagram.Point{X: 10, Y: 6}, diagram.Point{X: 11, Y: 5}, diagram.Rect{X: 10, Y: 5, W: 2, H: 2}},
	} {
		s.play(fmt.Sprintf("<Press %d,%d><Drag %d,%d>", tt.from.X, tt.from.Y, tt.to.X, tt.to.Y))
		s.wantMode(editor.Resize)
		if box.Rect != tt.want {
			t.Errorf("dragged by %v to %v the box is %+v, want %+v", tt.from, tt.to, box.Rect, tt.want)
		}
		s.play("<Esc>")
	}
	s.play("m<Right*3><Enter>")
	if box.Rect != (diagram.Rect{X: 13, Y: 5, W: 2, H: 2}) {
		t.Errorf("after m the box is %+v, want it three columns on", box.Rect)
	}
}

// A drag by a corner that is given up with Esc leaves everything as it
// was, and what the mouse does after that, until its button goes down
// again, is not part of any drag. An arrow key or Tab takes over from the
// mouse in the same way.
func TestEscPutsACornerDragBack(t *testing.T) {
	s, _, db, _, _ := startScene(t)
	s.click(30, 5)
	before, shot, drawing := s.Screen(), s.shot(), s.drawing()

	s.play("<Press 30,5><Drag 33,6><Drag 40,9>")
	s.wantMode(editor.Resize)
	s.play("<Esc>")
	if got := s.drawing(); got != drawing {
		t.Errorf("after Esc the drawing is:\n%s\nwant:\n%s", got, drawing)
	}
	if got := s.shot(); got != shot {
		t.Errorf("after Esc:\n%v\nwant:\n%v", got, shot)
	}
	s.wantSelected(db)
	s.wantHistory(6, 0)
	s.play("<Drag 41,9><Drag 45,11><Release 45,11>")
	if got := s.Screen(); got != before {
		t.Errorf("the mouse went on after Esc and the screen shows:\n%s\nwant:\n%s", got, before)
	}

	// There and back is no change, and no click: the box stays selected.
	s.play("<Press 30,5><Drag 35,8><Drag 31,5><Drag 30,5><Release 30,5>")
	s.wantMode(editor.Normal)
	s.wantSelected(db)
	s.wantHistory(6, 0)
	if got := s.drawing(); got != drawing {
		t.Errorf("after a drag there and back the drawing is:\n%s\nwant:\n%s", got, drawing)
	}

	// An arrow key in the middle of a drag: the keys have the corner now.
	s.play("<Press 30,5><Drag 32,5><Right>")
	s.wantStatus(" RESIZE  33,5  14x5 │ ")
	s.play("<Drag 40,9><Release 40,9>")
	s.wantStatus(" RESIZE  33,5  14x5 │ ")
	// And Tab goes on to the next corner, the bottom left one.
	s.play("<Tab><Left*2><Enter>")
	s.wantMode(editor.Normal)
	if db.Rect != (diagram.Rect{X: 18, Y: 1, W: 16, H: 5}) {
		t.Errorf("the box is %+v, want it at 18,1 and 16 by 5", db.Rect)
	}

	// If the terminal never says that the button was let go, the resize
	// is still on. The next time the button is let go ends it.
	s.play("<Press 33,5><Drag 34,6>")
	s.wantMode(editor.Resize)
	s.play("<Press 50,9>")
	s.wantMode(editor.Resize)
	s.wantStatus(" RESIZE  34,6  17x6 │ ")
	s.play("<Release 36,7>")
	s.wantMode(editor.Normal)
	if db.Rect != (diagram.Rect{X: 18, Y: 1, W: 19, H: 7}) {
		t.Errorf("the box is %+v, want it at 18,1 and 19 by 7", db.Rect)
	}
}

// The corner stops where the box is 2 by 2 and at the edge of the canvas,
// and comes away when the mouse comes back. The mouse can go on past the
// opposite corner, beyond the canvas, onto the status line and off the
// screen; the box is not turned over, and the cursor stays on the nearest
// cell of the canvas.
func TestDragACornerStops(t *testing.T) {
	s := startOn(t, diagram.New(40, 12), 100, 16).play("<Right*10><Down*3>b<Right*5><Down*2><Enter>a<Esc>")
	box := s.theBox()
	is := func(x, y, w, h int) {
		t.Helper()
		if box.Rect != (diagram.Rect{X: x, Y: y, W: w, H: h}) {
			t.Errorf("the box is %+v, want it at %d,%d and %d by %d", box.Rect, x, y, w, h)
		}
	}
	const small = "No room: a box stays on the canvas and at least 2 by 2"
	s.play("<Press 15,5><Drag 12,4>")
	is(10, 3, 3, 2)
	s.wantStatus(" RESIZE  12,4  3x2 │ Label does not fit the box. Cut: \"a\"")
	s.play("<Drag 11,4>")
	is(10, 3, 2, 2)
	s.play("<Drag 10,3>")
	is(10, 3, 2, 2)
	s.wantStatus(" RESIZE  10,3  2x2 │ " + small)
	s.wantCursorOn(10, 3)
	// Past the opposite corner, and back out on one side only.
	s.play("<Drag 4,0>")
	is(10, 3, 2, 2)
	s.wantStatus(" RESIZE  4,0  2x2 │ " + small)
	s.play("<Drag 4,7>")
	is(10, 3, 2, 5)
	s.wantStatus(" RESIZE  4,7  2x5 │ " + small)
	s.play("<Drag 17,7>")
	is(10, 3, 8, 5)
	s.wantStatus(" RESIZE  17,7  8x5 │ Enter done")

	// Beyond the canvas, where the screen shows none of it.
	s.play("<Drag 55,13>")
	is(10, 3, 30, 9)
	s.wantCursorOn(39, 11)
	s.wantStatus(" RESIZE  39,11  30x9 │ Enter done")
	// On the status line and off the screen.
	s.play("<Drag 20,15>")
	is(10, 3, 11, 9)
	s.wantCursorOn(20, 11)
	s.play("<Drag 70,40>")
	is(10, 3, 30, 9)
	s.play("<Release 12,15>")
	is(10, 3, 3, 9)
	s.wantMode(editor.Normal)
	s.wantCursorOn(12, 11)
	s.wantHistory(3, 0)

	// The top left corner goes to the corner of the canvas and no
	// further, with the mouse on it and beyond the rulers' side of it.
	s.play("<Press 10,3><Drag 0,0>")
	is(0, 0, 13, 12)
	s.wantStatus(" RESIZE  0,0  13x12 │ Enter done")
	s.play("<Drag 12,13><Release 12,13>")
	is(11, 10, 2, 2)
	s.wantCursorOn(12, 11)
}

// A drag by a corner does not move the view, wherever on the screen it
// goes, so the corner stays under the mouse.
func TestDragACornerLeavesTheViewWhereItIs(t *testing.T) {
	s, _, db, _, _ := startSceneOn(t, 30, 10)
	// The bottom right corner of the box is at 22,3 of the screen.
	s.goTo(33, 8).click(12, 0).click(22, 3)
	s.wantSelected(db)
	s.wantView(8, 2)
	before := s.shot()

	s.play("<Press 22,3>" + mousePath(22, 3, 29, 8))
	s.wantMode(editor.Resize)
	s.wantView(8, 2)
	s.wantCursor(29, 8)
	s.wantStatus(" RESIZE  37,10  18x10")
	s.play(mousePath(29, 8, 0, 0))
	s.wantView(8, 2)
	s.wantCursor(0, 0)
	s.play("<Esc>")
	if got := s.shot(); got != before {
		t.Errorf("after Esc:\n%v\nwant:\n%v", got, before)
	}
	s.wantView(8, 2)

	s.drag(22, 3, 29, 0)
	s.wantView(8, 2)
	s.wantCursor(29, 0)
	if db.Rect != (diagram.Rect{X: 20, Y: 1, W: 18, H: 2}) {
		t.Errorf("the box is %+v, want it at 20,1 and 18 by 2", db.Rect)
	}
}

// With the grid on, the corner goes from line to line as the arrow keys
// take it in RESIZE mode, to the line nearest to where the mouse would
// have it.
func TestDragACornerOnTheGrid(t *testing.T) {
	s, api, db, _, _ := startScene(t)
	s.play("#g")
	corner := func(b *diagram.Box, x, y int) {
		t.Helper()
		if got := b.Corner(diagram.BottomRight); got != (diagram.Point{X: x, Y: y}) || b.Rect.X != 20 && b.Rect.X != 2 || b.Rect.Y != 1 {
			t.Errorf("the box is %+v, want its bottom right corner on %d,%d and the top left where it was", b.Rect, x, y)
		}
	}
	// Across, the lines are four columns apart, and the corner is half
	// way between two of them. Half way belongs to the line on the right,
	// so one column to the right is on that line, and one column to the
	// left is not yet on the other.
	s.play("<Press 30,5><Drag 31,5>")
	s.wantStatus(" RESIZE  31,5  13x5 │ ")
	corner(db, 32, 5)
	s.play("<Drag 29,5>")
	corner(db, 30, 5)
	s.play("<Drag 28,5>")
	corner(db, 28, 5)
	s.play("<Drag 33,5>")
	corner(db, 32, 5)
	s.play("<Drag 34,5><Drag 34,5>")
	corner(db, 36, 5)
	// Back the same way it is the same lines for the same cells, and with
	// the mouse in the column it set out from, the corner is in its own.
	s.play("<Drag 33,5>")
	corner(db, 32, 5)
	s.play("<Drag 30,5>")
	corner(db, 30, 5)
	// Several lines at once, both ways.
	s.play("<Drag 49,5>")
	corner(db, 48, 5)
	s.play("<Drag 23,5>")
	corner(db, 24, 5)
	// Down, the lines are two rows apart, and the corner is between two.
	s.play("<Drag 30,6>")
	corner(db, 30, 6)
	s.wantStatus(" RESIZE  30,6  11x6 │ ")
	s.play("<Drag 30,7>")
	corner(db, 30, 8)
	s.play("<Drag 30,4>")
	corner(db, 30, 4)
	s.play("<Drag 30,5>")
	corner(db, 30, 5)
	s.wantStatus(" RESIZE  30,5  11x5 │ ")
	s.play("<Drag 35,8><Release 35,8>")
	corner(db, 36, 8)
	s.wantMode(editor.Normal)
	s.wantCursorOn(35, 8)
	s.play("u")
	corner(db, 30, 5)

	// The corner goes all the way to a line or not at all. The line at
	// column 20 is one that the box, which stays 2 wide, cannot reach
	// with its right side, so the corner stops on the one before.
	s.play("<Press 30,5><Drag 21,5>")
	corner(db, 24, 5)
	s.wantStatus(" RESIZE", "No room: the next grid line or guide is further than this can go")
	s.play("<Drag 25,5>")
	corner(db, 24, 5)
	s.wantStatus(" RESIZE  25,5  5x5 │ Enter done")
	s.play("<Esc>")

	// The other box has its top left corner two columns from the edge of
	// the canvas, which is a line.
	s.play("<Press 2,1><Drag 1,1>")
	if api.Rect.X != 2 || api.Rect.W != 11 {
		t.Errorf("the box is %+v, want it as it was with the mouse not yet half way to the line", api.Rect)
	}
	s.play("<Drag 0,0>")
	if api.Rect != (diagram.Rect{X: 0, Y: 0, W: 13, H: 6}) {
		t.Errorf("the box is %+v, want its top left corner on the corner of the canvas", api.Rect)
	}
	s.play("<Esc>")

	// A guide is a line to land on like those of the grid.
	s.play("<Esc>").goTo(35, 9).play("#c#r").click(30, 5)
	s.play("<Press 30,5><Drag 34,8>")
	corner(db, 35, 8)
	s.play("<Drag 35,9>")
	corner(db, 35, 9)
	s.play("<Drag 36,9>")
	corner(db, 36, 9)
	s.play("<Release 36,9>")
	s.wantMode(editor.Normal)

	// Where the canvas ends between two lines, there is no line to go to
	// beyond the last one, and the status line says so.
	small := startOn(t, diagram.New(39, 12), 60, 14).play("<Right*10><Down*3>b<Right*5><Down*2><Enter><Esc>#g")
	small.play("<Press 15,5><Drag 38,5>")
	if got := small.theBox().Rect; got != (diagram.Rect{X: 10, Y: 3, W: 27, H: 3}) {
		t.Errorf("the box is %+v, want its right side on column 36, the last line of the canvas", got)
	}
	small.wantStatus(" No grid line or guide further that way")
}

// Random drags among random keys, on screens of several sizes, with
// groups, locked shapes and, in some rounds, the grid. The button goes
// down somewhere, the mouse goes to a few cells, on the screen and off
// it, and the button is let go, now and then after Esc.
//
// If the button did not go down on something that could be picked,
// nothing happens at all. Otherwise, at every report of the mouse: the
// view is where it was, the cursor is on the cell of the canvas nearest
// the mouse, the boxes and texts that are selected have all gone the same
// way, no further than the mouse and never the other way, and the others
// are where they were and as large; every line is on its boxes and the
// groups are groups; with the grid off, the same cell gives the same
// drawing every time the mouse is on it, and with the grid on, what has
// moved is on a line or back in the column or row it began in. Esc leaves
// the drawing as it was, and what the mouse does after it nothing.
//
// If the button went down on a corner of a selected box, it is that
// corner of every selected box that goes the same way instead, in RESIZE
// mode, with the opposite corners and the selected texts where they
// were. With a group selected that is so only on a corner of the area
// the selection takes up, and what changes then is the whole of it.
func TestRandomMouseDrags(t *testing.T) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<S-Left>", "<S-Right>",
		"s", "a", "a", "g", "G", "k", "K", "K", "u", "u", "U", "<Esc>", "+", "d",
		"<Resize 30x10>", "<Resize 12x5>", "<Resize 80x20>",
	}
	rng := rand.New(rand.NewSource(9))
	type spot struct{ x, y int }
	held, moved, stopped, escaped, back, steps, onGrid, several := 0, 0, 0, 0, 0, 0, 0, 0
	corners, resized, short, cornersOnGrid, scaled := 0, 0, 0, 0, 0
	allCorners := []diagram.Corner{diagram.TopLeft, diagram.TopRight, diagram.BottomRight, diagram.BottomLeft}
	cornerOf := func(r diagram.Rect, c diagram.Corner) diagram.Point { return (&diagram.Box{Rect: r}).Corner(c) }
	for round := 0; round < 36; round++ {
		s := startOn(t, diagram.New(60, 16), 30, 10).play(overlapping)
		if round%3 > 0 {
			s.click(3, 1).play("<Right*18>ag<Esc>")
		}
		if round%3 > 1 {
			s.click(5, 7).play("k")
		}
		if round%4 == 3 {
			s.play("#g")
		}
		var script strings.Builder
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("round %d: %s\nscript: %s\nscreen:\n%s", round, fmt.Sprintf(format, args...), script.String(), s.Screen())
		}
		do := func(step string) {
			t.Helper()
			script.WriteString(step)
			parsed, err := input.ParseScript(step)
			if err != nil {
				t.Fatal(err)
			}
			for _, st := range parsed {
				if err := s.Step(st); err != nil {
					t.Fatal(err)
				}
				if err := s.Check(); err != nil {
					fail("%v", err)
				}
			}
		}
		// places is where every box and text is, by ID, and how large
		// every box.
		places := func() map[diagram.ID]diagram.Rect {
			at := map[diagram.ID]diagram.Rect{}
			for _, sh := range s.Editor.Doc().Shapes() {
				switch sh := sh.(type) {
				case *diagram.Box:
					at[sh.ID()] = sh.Rect
				case *diagram.Text:
					at[sh.ID()] = diagram.Rect{X: sh.At.X, Y: sh.At.Y}
				}
			}
			return at
		}
		for i := 0; i < 60; i++ {
			if rng.Intn(4) == 0 {
				do(keys[rng.Intn(len(keys))])
				continue
			}
			if s.Editor.Mode() != editor.Normal {
				fail("in mode %v between two drags", s.Editor.Mode())
			}

			// The button goes down, where the shapes are more often than not.
			w, h := s.Editor.Size()
			view := s.Editor.View()
			x, y := rng.Intn(w+2), rng.Intn(h+2)
			if on := (spot{2 + rng.Intn(29) - view.X, rng.Intn(9) - view.Y}); rng.Intn(4) > 0 && on.x >= 0 && on.y >= 0 {
				x, y = on.x, on.y
			}
			// And now and then on the corner of a box.
			if boxes := s.Editor.Doc().Boxes(); rng.Intn(5) == 0 && len(boxes) > 0 {
				at := boxes[rng.Intn(len(boxes))].Corner(allCorners[rng.Intn(4)])
				if on := (spot{at.X - view.X, at.Y - view.Y}); on.x >= 0 && on.y >= 0 {
					x, y = on.x, on.y
				}
			}
			rows := h
			if h >= 2 {
				rows = h - 1 // the last row is the status line
			}
			// near is the cell of the canvas nearest a cell of the screen.
			bounds := s.Editor.Doc().Bounds()
			near := func(x, y int) diagram.Point {
				return diagram.Point{
					X: min(view.X+max(min(x, w-1), 0), bounds.W-1),
					Y: min(view.Y+max(min(y, rows-1), 0), bounds.H-1),
				}
			}
			onCanvas := x < w && y < rows && s.Term.Screen().At(x, y).Ch != '░'
			do(fmt.Sprintf("<Press %d,%d>", x, y))
			if got := s.Editor.View(); got != view {
				fail("the button going down moved the view to %v, from %v", got, view)
			}
			doc := s.Editor.Doc()
			grid := doc.Grid().On // unless a key has undone it
			press := near(x, y)
			selected := map[diagram.ID]bool{}
			for _, sh := range s.Editor.Selected() {
				selected[sh.ID()] = true
			}
			can := false
			if onCanvas {
				for _, sh := range doc.Pick(press) {
					can = can || selected[sh.ID()]
				}
			}
			was, began, history := s.drawing(), places(), func() int { u, _ := s.Editor.History(); return u }()
			sel := ids(s.Editor.Selected())
			screen := s.Screen()
			body := doc.Body(s.Editor.Selected())
			rigid := 0
			for id := range began {
				if selected[id] {
					rigid++
				}
			}
			if can {
				held++
				if len(selected) > 1 {
					several++
				}
			}
			// byCorner is whether the button is down on a corner that
			// the mouse takes hold of, and asOne whether that is a
			// corner of everything that is selected.
			byCorner, asOne := false, false
			for _, sh := range s.Editor.Selected() {
				asOne = asOne || (sh.Group() != 0 && len(selected) > 1)
			}
			for _, sh := range s.Editor.Selected() {
				b, ok := sh.(*diagram.Box)
				for _, c := range allCorners {
					if ok && can && b.Corner(c) == press && (!asOne || cornerOf(diagram.Extent(s.Editor.Selected()), c) == press) {
						byCorner = true
					}
				}
			}
			if byCorner {
				corners++
			}

			seen := map[diagram.Point]string{}
			moving, gone := false, false
			n := 1 + rng.Intn(6)
			var last spot
			for j := 0; j <= n; j++ {
				// Somewhere on the screen or just off it, the same cell
				// again, or back where the button went down.
				to := spot{rng.Intn(w + 3), rng.Intn(h + 3)}
				switch r := rng.Intn(10); {
				case r < 2 && j > 0:
					to = last
				case r < 4:
					to = spot{x, y}
				case r < 7:
					to = spot{x + rng.Intn(9) - 4, y + rng.Intn(5) - 2}
					to.x, to.y = max(to.x, 0), max(to.y, 0)
				}
				last = to
				what := "Drag"
				if j == n {
					what = "Release"
				}
				if j > 0 && j < n && !gone && rng.Intn(12) == 0 {
					do("<Esc>")
					gone = true
					if moving {
						escaped++
						if got := s.drawing(); got != was {
							fail("after Esc the drawing is:\n%s\nwant:\n%s", got, was)
						}
						if got := s.Editor.Cursor(); got != press {
							fail("after Esc the cursor is on %v, want %v, where the button went down", got, press)
						}
						if got := ids(s.Editor.Selected()); got != sel {
							fail("after Esc %s is selected, want %s", got, sel)
						}
					}
					screen = s.Screen()
				}
				do(fmt.Sprintf("<%s %d,%d>", what, to.x, to.y))
				steps++
				if got := s.Editor.View(); got != view {
					fail("the view moved to %v, from %v", got, view)
				}
				if !can || gone {
					if got := s.Screen(); got != screen && (can || what != "Release") {
						fail("the mouse moved with nothing held and the screen changed from:\n%s", screen)
					}
					if got := s.drawing(); got != was {
						fail("the mouse moved with nothing held and the drawing is:\n%s\nwant:\n%s", got, was)
					}
					continue
				}
				q := near(to.x, to.y)
				if !moving && q == press {
					// Not a drag yet, and if the button is let go, a click.
					if got := s.drawing(); got != was {
						fail("the mouse has not left its cell and the drawing is:\n%s\nwant:\n%s", got, was)
					}
					continue
				}
				moving = true
				if got := s.Editor.Cursor(); got != q {
					fail("the cursor is on %v, want %v, under the mouse", got, q)
				}
				during := editor.Move
				if byCorner {
					during = editor.Resize
				}
				if mode := s.Editor.Mode(); (mode == during) != (what == "Drag") || (what != "Drag" && mode != editor.Normal) {
					fail("in mode %v after <%s>, want %v while the button is down", mode, what, during)
				}
				if got := ids(s.Editor.Selected()); got != sel {
					fail("%s is selected, want %s", got, sel)
				}
				if why := misgrouped(doc); why != "" {
					fail("%s", why)
				}
				for _, sh := range doc.Shapes() {
					if l, ok := sh.(*diagram.Line); ok {
						if why := misattached(doc, l); why != "" {
							fail("line %d %v %s", l.ID(), l.Points, why)
						}
					}
				}
				want := diagram.Point{X: q.X - press.X, Y: q.Y - press.Y}
				within := func(d, want, slack int) bool {
					return d == 0 || (d > 0) == (want > 0) && max(d, -d) <= max(want, -want)+slack
				}
				var by *diagram.Point
				for id, now := range places() {
					d := diagram.Point{X: now.X - began[id].X, Y: now.Y - began[id].Y}
					switch {
					case !selected[id]:
						if now != began[id] {
							fail("shape %d, which is not selected, was at %+v and is at %+v", id, began[id], now)
						}
					case byCorner:
					case now.W != began[id].W || now.H != began[id].H:
						fail("shape %d was %+v and is %+v, and the button did not go down on a corner", id, began[id], now)
					case by == nil:
						by = &d
					case d != *by:
						fail("shape %d has moved by %v and another by %v", id, d, *by)
					}
				}
				if byCorner && asOne {
					// The box whose corner is under the mouse has that
					// corner where the corner of them all is, which goes
					// the way the mouse has gone or not at all.
					for id, now := range places() {
						for _, c := range allCorners {
							a, b := cornerOf(began[id], c), cornerOf(now, c)
							if !selected[id] || now.W == 0 || a != press {
								continue
							}
							for _, way := range [2][2]int{{b.X - a.X, want.X}, {b.Y - a.Y, want.Y}} {
								if way[0] != 0 && (way[1] == 0 || (way[0] > 0) != (way[1] > 0)) {
									fail("the corner of box %d under the mouse has gone from %v to %v with the mouse %v from where it began", id, a, b, want)
								}
							}
						}
					}
					if s.drawing() != was {
						scaled++
					}
				} else if byCorner {
					// One of the corners that are under the mouse has
					// gone the same way on every box, and no other has.
					var went *diagram.Point
					for _, c := range allCorners {
						under, same := false, true
						var d *diagram.Point
						for id, now := range places() {
							if !selected[id] {
								continue
							}
							if now.W == 0 {
								same = same && now == began[id] // a text
								continue
							}
							a, b := cornerOf(began[id], c), cornerOf(now, c)
							under = under || a == press
							same = same && cornerOf(began[id], c.Next().Next()) == cornerOf(now, c.Next().Next())
							if d == nil {
								d = &diagram.Point{X: b.X - a.X, Y: b.Y - a.Y}
							}
							same = same && *d == diagram.Point{X: b.X - a.X, Y: b.Y - a.Y}
						}
						if under && same {
							went = d
						}
					}
					if went == nil {
						fail("the boxes have not all changed by the corner under the mouse and by as much: they were %+v and are %+v", began, places())
					}
					g := doc.Grid()
					switch {
					case !grid:
						if !within(went.X, want.X, 0) || !within(went.Y, want.Y, 0) {
							fail("the corner has gone %v with the mouse %v from where it began", *went, want)
						}
						if *went != want {
							short++
							if !strings.Contains(s.Screen(), "No room") && what == "Drag" && w >= 30 {
								fail("the corner has gone %v, not %v as the mouse has, and the status line does not say why", *went, want)
							}
						}
					default:
						if !within(went.X, want.X, g.X/2) || !within(went.Y, want.Y, g.Y/2) {
							fail("the corner has gone %v with the mouse %v from where it began", *went, want)
						}
						if (went.X != 0 && (press.X+went.X)%g.X != 0) || (went.Y != 0 && (press.Y+went.Y)%g.Y != 0) {
							fail("the corner has gone %v from %v, which is on no grid line", *went, press)
						}
						if *went != (diagram.Point{}) {
							cornersOnGrid++
						}
					}
					if *went != (diagram.Point{}) {
						resized++
					}
				}
				if by == nil && !byCorner {
					continue // only lines are selected
				}
				switch {
				case byCorner:
				case !grid:
					if !within(by.X, want.X, 0) || !within(by.Y, want.Y, 0) {
						fail("the selection has moved by %v with the mouse %v from where it began", *by, want)
					}
					if *by != want {
						stopped++
						if !strings.Contains(s.Screen(), "No room") && what == "Drag" && w >= 30 {
							fail("the selection has moved by %v, not by %v as the mouse has, and the status line does not say why", *by, want)
						}
					}
				case rigid > 0:
					g := doc.Grid()
					if !within(by.X, want.X, g.X/2) || !within(by.Y, want.Y, g.Y/2) {
						fail("the selection has moved by %v with the mouse %v from where it began", *by, want)
					}
					if (by.X != 0 && (body.X+by.X)%g.X != 0) || (by.Y != 0 && (body.Y+by.Y)%g.Y != 0) {
						fail("the selection has moved by %v from %d,%d, which is on no grid line", *by, body.X, body.Y)
					}
					if *by != (diagram.Point{}) {
						onGrid++
					}
				}
				if !byCorner && *by != (diagram.Point{}) {
					moved++
				}
				if what == "Drag" {
					if before, ok := seen[q]; ok && before != s.drawing() {
						fail("with the mouse on %v again the drawing is:\n%s\nand it was:\n%s", q, s.drawing(), before)
					}
					seen[q] = s.drawing()
				}
				if what == "Release" {
					u, _ := s.Editor.History()
					if q == press && (u != history || s.drawing() != was) {
						fail("a drag there and back is %d steps for undo, and the drawing is:\n%s\nwant:\n%s", u-history, s.drawing(), was)
					}
					if u != history && u != history+1 {
						fail("a drag is %d steps for undo", u-history)
					}
					if q == press {
						back++
					}
				}
			}
			if mode := s.Editor.Mode(); mode != editor.Normal {
				// The button was let go where no drag was on: Esc had
				// ended it. Nothing else leaves a mode on.
				fail("in mode %v after the button was let go", mode)
			}
		}
	}
	if held < 300 || moved < 600 || stopped < 100 || several < 100 {
		t.Errorf("the button went down on a shape %d times, %d of them with several selected, a report of the mouse moved it %d times and found it stopped short %d times, so those were hardly tried", held, several, moved, stopped)
	}
	if escaped < 20 || back < 20 || onGrid < 100 || steps < 5000 {
		t.Errorf("of %d reports of the mouse, %d came after Esc in a drag, %d let the button go where it went down after a drag, and %d moved a shape on the grid, so those were hardly tried", steps, escaped, back, onGrid)
	}
	if corners < 100 || resized < 150 || short < 30 || cornersOnGrid < 30 || scaled < 20 {
		t.Errorf("the button went down on a corner %d times, a report of the mouse took the corner somewhere %d times, %d of them on the grid, found it stopped short %d times and changed a group %d times, so those were hardly tried", corners, resized, cornersOnGrid, short, scaled)
	}
}
