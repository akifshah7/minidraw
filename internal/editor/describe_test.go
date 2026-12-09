package editor_test

import (
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// shopText is a diagram written in the text language: three boxes.
const shopText = `# the shop
box web "Web shop"
box api "API\nserver"
box db
`

const shopPicture = `

  ┌──────────┐    ┌────────┐    ┌────┐
  │ Web shop │    │  API   │    │ db │
  └──────────┘    │ server │    └────┘
                  └────────┘`

// A file that holds a description opens as a new drawing made from it.
// The drawing is in no file, has nothing to lose until it is changed, and
// is never saved over the description without a question.
func TestOpenADescription(t *testing.T) {
	files := newShelf()
	files.files["shop.txt"] = shopText

	// As the program opens the file it is started on: before the first
	// key.
	ed := editor.New(diagram.New(400, 200), 80, 10)
	ed.SetFiles(files)
	if err := ed.Open("shop.txt"); err != nil {
		t.Fatal(err)
	}
	s := startEditor(t, ed)
	s.wantCanvas(shopPicture)
	s.wantStatusLine(" NORMAL  2,1 │ New drawing from shop.txt: 3 shapes")
	s.wantFile("", false)
	s.wantHistory(0, 0)
	s.wantShapes(3)

	// The boxes are boxes like any other.
	s.play("e!<Esc>")
	s.wantStatus(" NORMAL  2,1 │ ")
	if got := s.theBoxAt(2, 1).Label; got != "Web shop!" {
		t.Errorf("the label is %q after typing into it", got)
	}
	s.wantFile("", true)
	s.play("u").wantFile("", false)
	s.play("U").wantFile("", true)

	// A save asks for a name, and offers none: the description's own
	// would be the wrong one.
	s.play("w")
	s.wantMode(editor.SaveAs)
	s.wantStatusLine(" SAVE │ Enter save  Esc cancel │ Save as:")
	s.play("shop.txt<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.wantStatusLine(" SAVE  2,1 │ shop.txt is already there. Overwrite it?  y overwrite")
	s.play("n").wantStatusLine(" NORMAL  2,1 │ Not saved")
	s.wantFile("", true)
	if files.files["shop.txt"] != shopText || files.writes != 0 {
		t.Errorf("after %d writes shop.txt holds:\n%s", files.writes, files.files["shop.txt"])
	}

	// Under a name of its own it is a drawing in a file like any other.
	s.play("wshop.mdr<Enter>").wantStatusLine(" NORMAL  2,1  shop.mdr │ Saved shop.mdr: 3 shapes")
	s.wantFile("shop.mdr", false)
	const saved = `minidraw 1
canvas 400x200

box 1 at 2,1 size 12x3 label "Web shop!"
box 2 at 18,1 size 10x4 label "API\nserver"
box 3 at 32,1 size 6x3 label "db"
end
`
	if got := files.files["shop.mdr"]; got != saved {
		t.Errorf("shop.mdr holds:\n%s\nwant:\n%s", got, saved)
	}
	if files.files["shop.txt"] != shopText {
		t.Errorf("shop.txt holds:\n%s", files.files["shop.txt"])
	}
	s.play("<Right>tx<Esc>w").wantStatusLine(" NORMAL  3,1  shop.mdr │ Saved shop.mdr: 4 shapes")
}

// theBoxAt returns the box with its top left corner at x,y.
func (s *session) theBoxAt(x, y int) *diagram.Box {
	s.t.Helper()
	for _, b := range s.Editor.Doc().Boxes() {
		if b.Rect.X == x && b.Rect.Y == y {
			return b
		}
	}
	s.t.Fatalf("no box at %d,%d", x, y)
	return nil
}

// A drawing made from a description has nothing in it that the
// description does not have, so quitting it, or opening another drawing,
// asks nothing until it has been changed.
func TestADescriptionHasNothingToLose(t *testing.T) {
	files := newShelf()
	files.files["shop.txt"] = shopText
	files.files["flow.mdr"] = flowFile

	s := startOnShelf(t, files, 80, 10).play("oshop.txt<Enter>")
	s.wantStatusLine(" NORMAL  2,1 │ New drawing from shop.txt: 3 shapes")
	s.play("q")
	if !s.Done() {
		t.Errorf("q did not quit a drawing just made from a description: mode %v", s.Editor.Mode())
	}

	s = startOnShelf(t, files, 80, 10).play("oshop.txt<Enter>o")
	s.wantMode(editor.OpenFile)
	s.play("<Esc>sd").wantShapes(2)
	s.play("q").wantMode(editor.ConfirmQuit)
	s.play("n")
	s.play("o").wantMode(editor.ConfirmOpen)
	s.play("n")
	// Back as it was made, there is nothing to ask about again.
	s.play("uo").wantMode(editor.OpenFile)
	s.play("flow.mdr<Enter>").wantFile("flow.mdr", false)
}

// Opening a description from inside the editor is a step like the opening
// of a drawing: undo goes back to the drawing that was open, in its file,
// and redo to the one made from the description, which is in none.
func TestUndoOpeningADescription(t *testing.T) {
	files := newShelf()
	files.files["shop.txt"] = shopText
	s := startOnShelf(t, files, 80, 10).play("<Right*3><Down>tfirst<Esc>wfirst.mdr<Enter><Down>tnot saved<Esc>")
	first := s.shot()

	s.play("oyshop.txt<Enter>")
	s.wantCanvas(shopPicture)
	s.wantFile("", false)
	s.wantHistory(3, 0)
	shop := s.shot()

	s.play("u").wantStatusLine(" NORMAL  3,2  first.mdr* │ Undid opening shop.txt: U redoes it")
	s.wantFile("first.mdr", true)
	if got := s.shot(); got != first {
		t.Errorf("after undoing the open the screen is:\n%v\nwant:\n%v", got, first)
	}
	// w saves to the file of the drawing that is back, with no question.
	s.play("w").wantStatusLine(" NORMAL  3,2  first.mdr │ Saved first.mdr: 2 shapes")

	s.play("U").wantStatusLine(" NORMAL  2,1 │ Redid opening shop.txt: u undoes it")
	s.wantFile("", false)
	if got := s.shot(); got != shop {
		t.Errorf("after redoing the open the screen is:\n%v\nwant:\n%v", got, shop)
	}
	// It still has no file: w asks for a name, and the description is
	// not written over without a question.
	s.play("w").wantMode(editor.SaveAs)
	s.play("shop.txt<Enter>").wantMode(editor.ConfirmOverwrite)
	s.play("<Esc>")
	if files.files["shop.txt"] != shopText {
		t.Errorf("shop.txt holds:\n%s", files.files["shop.txt"])
	}
}

// A description with a mistake in it is not opened: the status line has
// the line and what was expected there, and the drawing on screen stays.
func TestOpeningABrokenDescriptionKeepsTheDrawing(t *testing.T) {
	files := newShelf()
	files.files["twice.txt"] = shopText + "box web \"again\"\n"
	files.files["label.txt"] = strings.Replace(shopText, `"Web shop"`, "Web shop", 1)
	files.files["arrow.txt"] = shopText + "web -> api\ndb -> cache\n"
	files.files["joined.txt"] = shopText + "web->api\n"
	files.files["notes.txt"] = "shopping: eggs, flour\n"
	files.files["comments.txt"] = "# nothing yet\n"

	s := startOnShelf(t, files, 180, 18).play(flow + "wflow.mdr<Enter><Right>")
	drawn := s.canvas()
	for name, want := range map[string]string{
		"twice.txt":    `Cannot open twice.txt: line 5: there is a box "web" on line 2 already`,
		"label.txt":    `Cannot open label.txt: line 2: expected the label of box "web" between " and ", found "Web"`,
		"arrow.txt":    `Cannot open arrow.txt: line 6: there is no box "cache": a box that an arrow names has a line of its own, box cache`,
		"joined.txt":   `Cannot open joined.txt: line 5: "web->api" is one word: an arrow has a space on either side of it, as in  web -> api`,
		"notes.txt":    `Cannot open notes.txt: line 1: not a minidraw drawing or a description of one: it begins with neither "minidraw 1" nor "box" nor an arrow`,
		"comments.txt": `Cannot open comments.txt: a description with no box in it: there is nothing but comments`,
	} {
		s.play("o" + name + "<Enter>")
		s.wantMode(editor.Normal)
		s.wantStatus(" NORMAL  3,12  flow.mdr │ "+want, want)
		s.wantFile("flow.mdr", false)
		if got := s.canvas(); got != drawn {
			t.Errorf("after trying to open %s the screen shows:\n%s\nwant the drawing as it was:\n%s", name, got, drawn)
		}
	}
	if files.refused != 6 {
		t.Errorf("%d files were refused, want 6", files.refused)
	}
}

// The arrows of a description are connectors like the ones drawn in the
// editor: they are attached to their boxes, follow them when they are
// moved, and are saved with the drawing.
func TestOpenADescriptionWithArrows(t *testing.T) {
	files := newShelf()
	files.files["shop.txt"] = shopText + "\nweb -> api\napi -> db\ndb -> web\n"
	s := startOnShelf(t, files, 80, 22).play("oshop.txt<Enter>")
	s.wantStatusLine(" NORMAL  2,1 │ New drawing from shop.txt: 6 shapes")
	s.wantFile("", false)
	s.wantCanvas(`

  ┌──────────┐
  │ Web shop │◄┐
  └────┬─────┘ │
       │       │
       │       │
       │       │
       ▼       │
   ┌────────┐  │
   │  API   │  │
   │ server │  │
   └───┬────┘  │
       │       │
       │       │
       │       │
       ▼       │
     ┌────┐    │
     │ db ├────┘
     └────┘`)

	// The box in the middle is taken eight columns to the right, onto
	// the line that goes back up: its two lines go with it, and the third
	// makes way.
	s.goTo(5, 9).play("sm<Right*8><Enter><Esc>")
	s.wantCanvas(`

  ┌──────────┐
  │ Web shop │◄───────┐
  └────┬─────┘        │
       │              │
       │              │
       └───────┐      │
               ▼      │
           ┌────────┐ │
           │  API   │ │
           │ server │ │
           └───┬────┘ │
       ┌───────┘      │
       │              │
       │              │
       ▼              │
     ┌────┐           │
     │ db ├───────────┘
     └────┘`)
	s.play("u").wantStatus(" NORMAL  5,9  1 selected │ Undid move: U redoes it")
	s.play("<Esc>wshop.mdr<Enter>").wantFile("shop.mdr", false)
	const saved = `minidraw 1
canvas 400x200

box 1 at 2,1 size 12x3 label "Web shop"
box 2 at 3,8 size 10x4 label "API\nserver"
box 3 at 5,16 size 6x3 label "db"
line 4 from 7,3 on box 1 to 7,8 on box 2 arrow
line 5 from 7,11 on box 2 to 7,16 on box 3 arrow
line 6 from 10,17 on box 3 via 15,17 15,2 to 13,2 on box 1 arrow
end
`
	if got := files.files["shop.mdr"]; got != saved {
		t.Errorf("shop.mdr holds:\n%s\nwant:\n%s", got, saved)
	}
}
