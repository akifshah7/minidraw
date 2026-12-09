package editor_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"minidraw/internal/app"
	"minidraw/internal/cells"
	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// session is an editor on an emulated terminal. Every key goes in as the
// bytes a terminal would send, and after every key the emulated screen is
// compared with what the editor meant to draw.
type session struct {
	t *testing.T
	*app.Headless
}

func start(t *testing.T, w, h int) *session {
	t.Helper()
	return startOn(t, diagram.New(400, 200), w, h)
}

func startOn(t *testing.T, doc *diagram.Document, w, h int) *session {
	t.Helper()
	return startEditor(t, editor.New(doc, w, h))
}

// startEditor puts an editor on an emulated terminal.
func startEditor(t *testing.T, ed *editor.Editor) *session {
	t.Helper()
	hl, err := app.NewHeadless(ed)
	if err != nil {
		t.Fatal(err)
	}
	s := &session{t, hl}
	s.check("at the start")
	return s
}

func (s *session) check(when string) {
	s.t.Helper()
	if err := s.Check(); err != nil {
		s.t.Fatalf("%s: %v\nscreen:\n%s", when, err, s.Screen())
	}
}

// play carries out a script, checking the screen after each step.
func (s *session) play(script string) *session {
	s.t.Helper()
	steps, err := input.ParseScript(script)
	if err != nil {
		s.t.Fatal(err)
	}
	for i, st := range steps {
		if err := s.Step(st); err != nil {
			s.t.Fatal(err)
		}
		s.check(fmt.Sprintf("after step %d of %q", i+1, script))
	}
	return s
}

// press sends one key that the script notation has no way to write.
func (s *session) press(k input.Key) *session {
	s.t.Helper()
	if err := s.Step(input.Step{Key: k}); err != nil {
		s.t.Fatal(err)
	}
	s.check("after a key")
	return s
}

// wantCanvas compares the canvas part of the screen, everything above the
// status line, with a picture. Rows below the picture must be blank.
func (s *session) wantCanvas(picture string) {
	s.t.Helper()
	scr := s.Term.Screen()
	var got []string
	for y := 0; y < scr.H-1; y++ {
		got = append(got, scr.Row(y))
	}
	for len(got) > 0 && got[len(got)-1] == "" {
		got = got[:len(got)-1]
	}
	want := strings.TrimSuffix(strings.TrimPrefix(picture, "\n"), "\n")
	if g := strings.Join(got, "\n"); g != want {
		s.t.Errorf("canvas:\n%s\nwant:\n%s", g, want)
	}
}

// wantStatus checks that the status line starts with prefix and mentions
// each of the other strings.
func (s *session) wantStatus(prefix string, mentions ...string) {
	s.t.Helper()
	scr := s.Term.Screen()
	got := scr.Row(scr.H - 1)
	if !strings.HasPrefix(got, prefix) {
		s.t.Errorf("status line %q, want it to start with %q", got, prefix)
	}
	for _, m := range mentions {
		if !strings.Contains(got, m) {
			s.t.Errorf("status line %q, want it to mention %q", got, m)
		}
	}
}

// wantCursor checks where on the screen the terminal cursor is shown.
func (s *session) wantCursor(x, y int) {
	s.t.Helper()
	scr := s.Term.Screen()
	if !scr.CursorShown || scr.CursorX != x || scr.CursorY != y {
		s.t.Errorf("cursor at %d,%d (shown %v), want %d,%d", scr.CursorX, scr.CursorY, scr.CursorShown, x, y)
	}
}

func (s *session) wantMode(m editor.Mode) {
	s.t.Helper()
	if got := s.Editor.Mode(); got != m {
		s.t.Errorf("mode %v, want %v", got, m)
	}
}

func (s *session) wantShapes(n int) {
	s.t.Helper()
	if got := len(s.Editor.Doc().Shapes()); got != n {
		s.t.Errorf("document has %d shapes, want %d", got, n)
	}
}

func TestEmptyScreen(t *testing.T) {
	s := start(t, 80, 24)
	s.wantCanvas("")
	s.wantStatus(" NORMAL  0,0 │ ", "b box", "l line", "t text", "q quit")
	s.wantCursor(0, 0)
	scr := s.Term.Screen()
	for x := 0; x < scr.W; x++ {
		if st := scr.At(x, 23).Style; st != term.Reverse {
			t.Fatalf("status line cell %d has style %d, want reverse video across the whole row", x, st)
		}
	}
	if !s.Term.AltScreen() || !s.Term.BracketedPaste {
		t.Errorf("alt screen %v, bracketed paste %v; want both on while the editor runs", s.Term.AltScreen(), s.Term.BracketedPaste)
	}
	if !s.Term.Mouse || !s.Term.MouseDrag || !s.Term.MouseSGR {
		t.Errorf("mouse reports of buttons %v and of dragging %v, with the cell in digits %v; want all on while the editor runs", s.Term.Mouse, s.Term.MouseDrag, s.Term.MouseSGR)
	}
}

func TestBoxWithLabel(t *testing.T) {
	s := start(t, 80, 8)

	s.play("b")
	s.wantMode(editor.PlaceBox)
	s.wantCanvas("+")
	s.wantStatus(" BOX  0,0  1x1 │ ")

	s.play("<Right*11>")
	s.wantCanvas("────────────")

	s.play("<Down*4>")
	s.wantCanvas(`
┌──────────┐
│          │
│          │
│          │
└──────────┘
`)
	s.wantStatus(" BOX  11,4  12x5 │ ", "Enter place", "Esc cancel")
	s.wantCursor(11, 4)
	s.wantShapes(0)
	if st := s.Term.Screen().At(0, 0).Style; st != term.Accent|term.Bold {
		t.Errorf("box being placed has style %d, want it highlighted", st)
	}

	s.play("<Enter>")
	s.wantMode(editor.TypeLabel)
	s.wantShapes(1)
	s.wantCursor(6, 2)
	s.wantStatus(" LABEL  6,2 │ ", "Esc done", "Enter new line", "Ctrl+C cancel")

	s.play("API")
	s.wantCanvas(`
┌──────────┐
│          │
│   API    │
│          │
└──────────┘
`)
	s.wantCursor(7, 2)

	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantCursor(11, 4)
	s.wantStatus(" NORMAL  11,4 │ ")
	if st := s.Term.Screen().At(0, 0).Style; st != 0 {
		t.Errorf("finished box has style %d, want plain", st)
	}

	box, ok := s.Editor.Doc().Shapes()[0].(*diagram.Box)
	if !ok || box.Rect != (diagram.Rect{X: 0, Y: 0, W: 12, H: 5}) || box.Label != "API" {
		t.Errorf("document holds %#v, want a 12x5 box at 0,0 labelled API", s.Editor.Doc().Shapes()[0])
	}
}

func TestBoxCornersInAnyOrder(t *testing.T) {
	s := start(t, 40, 8)
	// Start at the bottom right, finish at the top left, and mark the second
	// corner with b instead of Enter.
	s.play("<Right*9><Down*3>b<Left*6><Up*2>b<Esc>")
	s.wantCanvas(`

   ┌─────┐
   │     │
   └─────┘
`)
	box := s.Editor.Doc().Shapes()[0].(*diagram.Box)
	if box.Rect != (diagram.Rect{X: 3, Y: 1, W: 7, H: 3}) || box.Label != "" {
		t.Errorf("box = %+v, want 7x3 at 3,1 without a label", box)
	}
}

func TestBoxNeedsTwoRowsAndColumns(t *testing.T) {
	for _, script := range []string{"b<Enter>", "b<Right*5><Enter>", "b<Down*3>b"} {
		s := start(t, 80, 8).play(script)
		s.wantMode(editor.PlaceBox)
		s.wantShapes(0)
		s.wantStatus(" BOX ", "Move first")

		// The message goes away with the next key, and Esc backs out.
		s.play("<Right>")
		s.wantStatus(" BOX ", "Esc cancel")
		s.play("<Esc>")
		s.wantMode(editor.Normal)
		s.wantCanvas("")
		s.wantShapes(0)
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		name, script, want string
		points             []diagram.Point
	}{
		{"across", "l<Right*6><Enter>", "───────", []diagram.Point{{X: 0, Y: 0}, {X: 6, Y: 0}}},
		{"down, ended with l", "l<Down*2>l", "│\n│\n│", []diagram.Point{{X: 0, Y: 0}, {X: 0, Y: 2}}},
		{"leftwards", "<Right*4>l<Left*4><Enter>", "─────", []diagram.Point{{X: 4, Y: 0}, {X: 0, Y: 0}}},
		{"bent, across first", "l<Right*4><Down*2><Enter>", `
────┐
    │
    │
`, []diagram.Point{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 2}}},
		{"bent, down first after Tab", "l<Right*4><Down*2><Tab><Enter>", `
│
│
└────
`, []diagram.Point{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: 4, Y: 2}}},
		{"Tab twice is across first again", "l<Tab><Right*4><Tab><Down*2><Enter>", `
────┐
    │
    │
`, []diagram.Point{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := start(t, 40, 8).play(tt.script)
			s.wantMode(editor.Normal)
			s.wantCanvas(tt.want)
			s.wantShapes(1)
			line, ok := s.Editor.Doc().Shapes()[0].(*diagram.Line)
			if !ok || len(line.Points) != len(tt.points) {
				t.Fatalf("document holds %#v, want a line through %v", s.Editor.Doc().Shapes()[0], tt.points)
			}
			for i, p := range tt.points {
				if line.Points[i] != p {
					t.Errorf("line points %v, want %v", line.Points, tt.points)
					break
				}
			}
		})
	}
}

func TestLineNeedsAnEnd(t *testing.T) {
	s := start(t, 60, 8).play("<Right*3>l")
	s.wantCanvas("   +")
	s.wantStatus(" LINE  3,0 │ ", "Tab other bend")
	s.play("<Enter>")
	s.wantMode(editor.PlaceLine)
	s.wantStatus(" LINE ", "Move first")
	s.play("<C-c>")
	s.wantMode(editor.Normal)
	s.wantShapes(0)
	s.wantCanvas("")
}

// The preview while placing already shows the joins the line will make.
func TestLinesJoinWhatTheyMeet(t *testing.T) {
	s := start(t, 40, 14)
	s.play("b<Right*4><Down*2><Enter>a<Esc>") // box a at 0,0
	s.play("<Up>l<Right*7>")                  // line from its right edge, not placed yet
	s.wantCanvas(`
┌───┐
│ a ├───────
└───┘
`)
	s.play("<Enter><Up>b<Right*4><Down*2><Enter>b<Esc>") // box b at 11,0, over the line's end
	s.play("<Left*8><Up*2>l<Down*6><Enter>")             // down across the first line
	s.play("<Left*5><Up>l<Right*10><Up*3><Enter>")       // across it too, then up into b's bottom edge
	s.play("<Left*10><Down*5>l<Right*10><Up*2>")         // up into that line's bend, not placed yet
	s.wantCanvas(`
┌───┐  │   ┌───┐
│ a ├──│───┤ b │
└───┘  │   └┬──┘
       │    │
       │    │
  ─────│────┤
       │    │
  ──────────┘
`)
	s.wantShapes(5)
	s.play("<Esc>")
	s.wantCanvas(`
┌───┐  │   ┌───┐
│ a ├──│───┤ b │
└───┘  │   └┬──┘
       │    │
       │    │
  ─────│────┘
       │
`)
}

func TestFreeText(t *testing.T) {
	s := start(t, 80, 8).play("<Right*2><Down>t")
	s.wantMode(editor.TypeText)
	s.wantStatus(" TEXT  2,1 │ ", "Esc done", "Enter new line", "Ctrl+C cancel")

	// Letters that are commands elsewhere are just letters here.
	s.play("quit blt")
	s.wantCanvas(`

  quit blt
`)
	s.wantCursor(10, 1)
	s.wantStatus(" TEXT  10,1 │ ")
	s.wantShapes(0)

	// Enter starts a new line, and so do Alt+Enter and Ctrl+J.
	s.play("<BS*3>e<Enter>two<C-j><lt>3<gt><A-Enter>4")
	s.wantCanvas(`

  quit e
  two
  <3>
  4
`)
	s.wantCursor(3, 4)
	s.wantMode(editor.TypeText)
	s.wantShapes(0)

	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantCursor(2, 1)
	s.wantShapes(1)
	text := s.Editor.Doc().Shapes()[0].(*diagram.Text)
	if text.At != (diagram.Point{X: 2, Y: 1}) || text.Content != "quit e\ntwo\n<3>\n4" {
		t.Errorf("text = %+v", text)
	}
}

func TestTextThatEndsEmptyIsNotKept(t *testing.T) {
	for _, script := range []string{"t<Esc>", "tabc<C-c>", "t  <Enter> <A-Enter><C-j><Esc>", "tab<BS*5><Esc>"} {
		s := start(t, 40, 8).play(script)
		s.wantMode(editor.Normal)
		s.wantShapes(0)
		s.wantCanvas("")
	}
}

func TestEditExistingLabelAndText(t *testing.T) {
	s := start(t, 80, 8)
	s.play("b<Right*9><Down*2><Enter>web<Esc>") // box 0,0 10x3 labelled web
	s.play("<Right*3><Up>tnote<Esc>")           // text at 12,1

	// e anywhere on the box edits its label; Ctrl+C puts the old one back.
	s.play("<Left*12>e")
	s.wantMode(editor.TypeLabel)
	s.play("<BS*3>database")
	s.wantCanvas(`
┌────────┐
│database│  note
└────────┘
`)
	s.play("<C-c>")
	s.wantMode(editor.Normal)
	s.wantCanvas(`
┌────────┐
│  web   │  note
└────────┘
`)

	// Enter is the same as e, and Esc keeps the change.
	s.play("<Enter> 2<Esc>")
	s.wantCanvas(`
┌────────┐
│ web 2  │  note
└────────┘
`)

	// On the text, e continues it.
	s.play("<Right*14>e")
	s.wantMode(editor.TypeText)
	s.wantCursor(16, 1)
	s.play("s<Esc>")
	s.wantCanvas(`
┌────────┐
│ web 2  │  notes
└────────┘
`)
	s.wantShapes(2)

	// Emptying a text removes it, and says so.
	s.play("e<BS*5><Esc>")
	s.wantShapes(1)
	s.wantStatus(" NORMAL  14,1 │ ", "Text removed")

	// Away from any box or text there is nothing to edit.
	s.play("e")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  14,1 │ ", "Nothing to edit here")

	// A line is not something to edit either.
	s.play("l<Right*5><Enter>e")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL ", "Nothing to edit here")
}

func TestTextInsideBoxIsEditedBeforeTheBox(t *testing.T) {
	s := start(t, 40, 8)
	s.play("b<Right*9><Down*4><Enter><Esc>") // unlabelled box
	s.play("<Left*7><Up*3>thi<Esc>")         // text at 2,1 inside it
	s.play("e")
	s.wantMode(editor.TypeText)
	s.play("<C-c><Down>e")
	s.wantMode(editor.TypeLabel)
}

func TestMovingAndScrolling(t *testing.T) {
	s := start(t, 20, 6) // 20 columns by 5 rows of canvas
	s.play("thome<Esc>")

	s.play("<Right*15>")
	s.wantCursor(15, 0)
	s.wantCanvas("home")

	// Four columns are kept in view ahead of the cursor, so the next step
	// scrolls the canvas instead of moving the cursor on screen.
	s.play("<Right>")
	s.wantCursor(15, 0)
	s.wantStatus(" NORMAL  16,0")
	s.wantCanvas("ome")

	// Typing scrolls along with the text, and the view stays where that
	// left it.
	s.play("<Right*14>tfar<Esc>")
	s.wantStatus(" NORMAL  30,0")
	s.wantCursor(12, 0)
	s.wantCanvas("            far")

	s.play("<Down*10>")
	s.wantStatus(" NORMAL  30,10")
	s.wantCursor(12, 2)
	s.wantCanvas("")

	// Scrolling back the other way brings the first text back.
	s.play("<Up*10><Left*30>")
	s.wantStatus(" NORMAL  0,0")
	s.wantCursor(0, 0)
	s.wantCanvas("home")

	// A text partly past the right edge of the screen is cut off there.
	s.play("<Right*27>")
	s.wantCursor(15, 0)
	s.wantCanvas("                  fa")
}

func TestJumpsWithModifiers(t *testing.T) {
	s := start(t, 80, 24)
	steps := []struct {
		key  string
		x, y int
	}{
		{"<S-Right>", 8, 0},
		{"<C-Right>", 16, 0},
		{"<A-Right>", 24, 0},
		{"<S-Down>", 24, 4},
		{"<C-Down>", 24, 8},
		{"<Right>", 25, 8},
		{"<S-Left>", 17, 8},
		{"<A-Up>", 17, 4},
		{"<C-S-Up>", 17, 0},
		{"<S-Up>", 17, 0},    // already at the top
		{"<S-Left*3>", 0, 0}, // stops at the left edge
		{"<Left><Up>", 0, 0}, // and stays there
	}
	for _, st := range steps {
		s.play(st.key)
		if got := s.Editor.Cursor(); got != (diagram.Point{X: st.x, Y: st.y}) {
			t.Fatalf("after %s the cursor is at %v, want %d,%d", st.key, got, st.x, st.y)
		}
	}

	// Jumps work while placing a shape too.
	s.play("b<S-Right><S-Down><Enter><Esc>")
	box := s.Editor.Doc().Shapes()[0].(*diagram.Box)
	if box.Rect != (diagram.Rect{X: 0, Y: 0, W: 9, H: 5}) {
		t.Errorf("box placed with jumps = %+v, want 9x5 at 0,0", box.Rect)
	}
}

func TestCursorStopsAtCanvasEdges(t *testing.T) {
	s := startOn(t, diagram.New(30, 10), 20, 6)
	s.play("<S-Right*10><S-Down*10>")
	if got := s.Editor.Cursor(); got != (diagram.Point{X: 29, Y: 9}) {
		t.Fatalf("cursor at %v, want the last cell 29,9", got)
	}
	// The view stops scrolling at the edge, so the cursor reaches the corner
	// of the screen.
	s.wantCursor(19, 4)
}

func TestTextStopsAtCanvasEdges(t *testing.T) {
	s := startOn(t, diagram.New(30, 10), 80, 14)
	s.play("<S-Right*10><S-Down*10><Left>tend")
	s.wantStatus(" TEXT  29,9 │ ", "No room")
	s.play("<A-Enter>")
	s.wantStatus(" TEXT  29,9 │ ", "No room")
	s.play("<Esc>")
	s.wantShapes(1)
	if text := s.Editor.Doc().Shapes()[0].(*diagram.Text); text.Content != "en" {
		t.Errorf("text = %q, want only the part that fits, \"en\"", text.Content)
	}
	if got := s.Term.Screen().Row(9); got != "                            en"+strings.Repeat("░", 50) {
		t.Errorf("last canvas row = %q", got)
	}
}

func TestCanvasSmallerThanScreen(t *testing.T) {
	s := startOn(t, diagram.New(10, 3), 14, 6)
	s.play("b<Right*20><Down*20><Enter>ok<Esc>")
	s.wantCanvas(`
┌────────┐░░░░
│   ok   │░░░░
└────────┘░░░░
░░░░░░░░░░░░░░
░░░░░░░░░░░░░░
`)
	s.wantCursor(9, 2)
	if st := s.Term.Screen().At(12, 0).Style; st != term.Dim {
		t.Errorf("area outside the canvas has style %d, want dim", st)
	}
}

func TestResize(t *testing.T) {
	s := start(t, 30, 8)
	s.play("b<Right*7><Down*2><Enter>one<Esc>")
	s.play("<Right*17><Down>tx<Esc>") // text at 24,3; the cursor stays on it
	picture := `
┌──────┐
│ one  │
└──────┘
                        x
`
	s.wantCanvas(picture)

	s.play("<Resize 50x12>")
	scr := s.Term.Screen()
	if scr.W != 50 || scr.H != 12 {
		t.Fatalf("screen is %dx%d after resize", scr.W, scr.H)
	}
	s.wantCanvas(picture)
	s.wantStatus(" NORMAL  24,3 │ ")
	s.wantCursor(24, 3)
	if got := scr.Row(7); got != "" {
		t.Errorf("row 7, where the status line used to be, still shows %q", got)
	}

	// Shrinking to where the cursor no longer fits scrolls to keep it in
	// view.
	s.play("<Resize 12x4>")
	s.wantStatus("NORMAL 24,3")
	s.wantCursor(7, 1)
	s.wantCanvas(`

       x
`)

	// Growing again goes back to the view from before.
	s.play("<Resize 50x12>")
	s.wantCursor(24, 3)
	s.wantCanvas(picture)
}

// At sizes too small to be useful the editor still must not crash or draw
// outside the screen, in any mode.
func TestTinyScreens(t *testing.T) {
	for w := 1; w <= 6; w++ {
		for h := 1; h <= 4; h++ {
			s := start(t, w, h)
			s.play("b<Right*3><Down*2><Enter>ab<Esc>l<Right*9><Down*9><Enter>thello<A-Enter>x<Esc>q")
			s.wantMode(editor.ConfirmQuit)
			s.wantShapes(3)
			s.play("<Resize 30x10>n")
			s.wantMode(editor.Normal)
		}
	}
}

func TestQuit(t *testing.T) {
	s := start(t, 60, 8).play("q")
	if !s.Done() {
		t.Error("q on an empty drawing did not quit")
	}

	for _, key := range []string{"<C-c>", "<C-q>"} {
		if s := start(t, 60, 8).play(key); !s.Done() {
			t.Errorf("%s on an empty drawing did not quit", key)
		}
	}

	// With something drawn and not saved, quitting asks first.
	s = start(t, 60, 8).play("l<Right*3><Enter>q")
	s.wantMode(editor.ConfirmQuit)
	s.wantStatus(" QUIT ", "Quit anyway?", "y quit")
	if s.Done() {
		t.Fatal("q quit without asking although there is a drawing to lose")
	}
	s.play("n")
	s.wantMode(editor.Normal)
	s.wantShapes(1)
	s.play("q<Esc>")
	s.wantMode(editor.Normal)
	if s.Done() {
		t.Fatal("Esc at the question quit")
	}
	s.play("qy")
	if !s.Done() {
		t.Error("q then y did not quit")
	}

	// Ctrl-C twice gets out without having to read the question.
	s = start(t, 60, 8).play("l<Right*3><Enter><C-c>")
	s.wantMode(editor.ConfirmQuit)
	s.play("<C-c>")
	if !s.Done() {
		t.Error("Ctrl-C twice did not quit")
	}

	// While placing or typing, Ctrl-C only backs out of that.
	s = start(t, 60, 8).play("b<Right*3><Down*3><C-c>")
	s.wantMode(editor.Normal)
	if s.Done() {
		t.Error("Ctrl-C while placing a box quit")
	}
}

func TestPaste(t *testing.T) {
	paste := input.Key{Code: input.Paste, Text: "line one\r\nq\ttwo\n"}

	// Pasted text is never run as commands: this one holds a q.
	s := start(t, 60, 8).play("l<Right*3><Enter><Down>").press(paste)
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL ", "Press t")
	s.wantShapes(1)

	s.play("t").press(paste)
	s.wantCanvas(`
────
   line one
   q    two
`)
	s.wantCursor(11, 2)
	s.play("<Esc>")
	s.wantShapes(2)

	// Into a label as well.
	s.play("<Down*3>b<Right*12><Down*3><Enter>").press(input.Key{Code: input.Paste, Text: "a\nb"}).play("<Esc>")
	box := s.Editor.Doc().Shapes()[2].(*diagram.Box)
	if box.Label != "a\nb" {
		t.Errorf("label after paste = %q", box.Label)
	}
}

func TestCharactersThatCannotBeShownAreLeftOut(t *testing.T) {
	// An accent with no letter to go on, then a letter.
	s := start(t, 70, 8).play("t\u0301")
	s.wantStatus(" TEXT  0,0 │ ", "Left out 1 character(s) that cannot be shown")
	s.play("ab")
	s.wantStatus(" TEXT  2,0 │ ")
	s.wantCanvas("ab")
	// A bell, a zero width space and a mark that turns text round.
	s.play("<BS>").press(input.Key{Code: input.Paste, Text: "x\x07y\u200bé\u202e"})
	s.wantStatus(" TEXT  4,0 │ ", "Left out 3 character(s)")
	s.wantCanvas("axyé")
	s.play("<Esc>")
	if got := s.Editor.Doc().Shapes()[0].(*diagram.Text).Content; got != "axyé" {
		t.Errorf("the text is %q, want %q", got, "axyé")
	}
}

func TestKeysWithoutMeaningChangeNothing(t *testing.T) {
	s := start(t, 80, 8).play("b<Enter>") // leaves a message up
	s.wantStatus(" BOX ", "Move first")
	before := s.Screen()
	// Page Up, F1 and a mouse-wheel style sequence are decoded and ignored.
	for _, seq := range []string{"\x1b[5~", "\x1bOP", "\x1b[<64;1;1M"} {
		s.Input([]byte(seq))
		if err := s.Paint(); err != nil {
			t.Fatal(err)
		}
		s.check("after " + seq)
	}
	if after := s.Screen(); after != before {
		t.Errorf("screen changed:\n%s\nwas:\n%s", after, before)
	}

	s.play("<Esc>xyz<Tab><BS><A-x>")
	s.wantMode(editor.Normal)
	s.wantShapes(0)
	s.wantCanvas("")
}

// Random keys for a long time, at changing screen sizes: nothing crashes,
// the terminal always shows what the editor drew, and the document stays
// valid. Drawings are saved under whatever names the keys spell and opened
// again, some of them from files that are broken.
func TestRandomKeys(t *testing.T) {
	keys := []string{
		"<Up>", "<Down>", "<Left>", "<Right>", "<Up>", "<Down>", "<Left>", "<Right>",
		"<S-Up>", "<S-Down>", "<S-Left>", "<S-Right>", "<C-Right>", "<A-Down>",
		"b", "b", "l", "l", "t", "t", "e", "q", "y", "n", "a", "z", "<Space>", "é", "漢",
		// What makes characters of two cells or of several code points: an
		// accent, emoji, a skin tone, a joiner, the halves of a flag.
		"漢", "\u0301", "\u0301", "🚀", "❤", "\ufe0f", "👩", "\U0001F3FD", "\u200d", "\u200d", "🇯", "🇵",
		"s", "s", "a", "v", "v", "m", "m", "r", "r", "d", "<Del>", "c", "x", "p", "p", "+",
		"1", "2", "3", "4", "5", "<lt>", "<gt>", "<gt>",
		"w", "w", "W", "o", "o", "o", "<C-s>", "<C-o>", "<C-u>", "E", "E", "E",
		"u", "u", "u", "U", "U", "<C-z>", "<C-y>", "<C-r>",
		"g", "g", "g", "G", "G", "k", "K", "K", "K",
		"<Enter>", "<Enter>", "<Enter>", "<Esc>", "<Esc>", "<Esc>", "<BS>", "<Tab>", "<A-Enter>", "<C-j>", "<C-c>",
		"<Home>", "<End>", "<C-a>", "<C-e>",
		"<Resize 1x1>", "<Resize 3x2>", "<Resize 7x4>", "<Resize 20x8>", "<Resize 20x8>", "<Resize 33x13>",
	}
	rng := rand.New(rand.NewSource(11))
	picked, attached, heads, opened, steps, wide, joined := 0, 0, 0, 0, 0, 0, 0
	undone, redone, reopened := 0, 0, 0
	locked, described := 0, 0
	// One shelf for all the rounds, so that a round can open what an
	// earlier one saved. A few files are there from the start, under names
	// of one key each: drawings, and files that must not be opened.
	files := newShelf()
	files.files["b"] = flowFile
	files.files["s"] = strings.Replace(flowFile, "canvas 400x200", "canvas 40x14", 1)
	files.files["l"] = flowFile[:len(flowFile)/2]
	files.files["m"] = strings.Replace(flowFile, "on box 2", "on box 6", 1)
	files.files["t"] = strings.Replace(flowFile, "size 12x5", "size 12x500", 1)
	files.files["v"] = strings.Replace(flowFile, "24,9", "24,10", 1)
	files.files["r"] = "\x00\x01\x02"
	files.files["p"] = ""
	// And a description, which opens as a drawing that is in no file.
	files.files["a"] = "box one\nbox two \"the\\nsecond\"\none -> two\n"
	defer func() {
		if picked == 0 {
			t.Error("nothing was ever selected, so selecting was not tried")
		}
		if attached < 100 || heads < 100 {
			t.Errorf("lines were seen attached %d times and with arrow heads %d times, so those were hardly tried", attached, heads)
		}
		if wide < 1000 || joined < 1000 {
			t.Errorf("characters two cells wide were seen %d times and ones of several code points %d times, so those were hardly tried", wide, joined)
		}
		if files.writes < 20 || opened < 20 || files.refused < 10 || files.exports < 20 {
			t.Errorf("%d drawings were saved, %d opened, %d broken files refused and %d pictures exported, so those were hardly tried",
				files.writes, opened, files.refused, files.exports)
		}
		if undone < 150 || redone < 40 || reopened < 10 {
			t.Errorf("%d changes were undone and %d redone, %d of them the opening of a drawing, so those were hardly tried", undone, redone, reopened)
		}
		if locked < 1000 {
			t.Errorf("shapes were seen locked %d times, so that was hardly tried", locked)
		}
		if described < 3 {
			t.Errorf("a drawing was made from the description %d times, so that was hardly tried", described)
		}
	}()
	// A round ends when the keys quit, which they soon do once a drawing
	// is saved, so the rounds go on until enough keys have been pressed.
	for round := 0; steps < 40000; round++ {
		ed := editor.New(diagram.New(8+rng.Intn(40), 4+rng.Intn(16)), 20, 8)
		ed.SetFiles(files)
		s := startEditor(t, ed)
		var script strings.Builder
		// history is the drawing as it was after each change that undo
		// counts, the first being the drawing at the start: what the
		// editor has to go back and forth through.
		history := []string{s.drawing()}
		for i := 0; i < 400 && !s.Done(); i++ {
			k := keys[rng.Intn(len(keys))]
			was, asked := s.Editor.Doc(), asking(s.Editor.Mode())
			wasNormal := s.Editor.Mode() == editor.Normal
			undo, redo := s.Editor.History()
			canvas := was.Bounds()
			// What is locked, and is not a line, which follows its boxes.
			kept := map[diagram.ID]string{}
			for _, sh := range was.Shapes() {
				if _, isLine := sh.(*diagram.Line); !isLine && was.Locked(sh) {
					kept[sh.ID()] = fmt.Sprintf("%+v", sh)
				}
			}
			if asked && rng.Intn(3) == 0 {
				k = "<Enter>" // or hardly a name would ever be finished
			}
			if s.Editor.Mode() == editor.ExportAs && rng.Intn(2) == 0 {
				k = []string{"t", "a"}[rng.Intn(2)] // or hardly an export would get that far
			}
			script.WriteString(k)
			steps++
			parsed, err := input.ParseScript(k)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Step(parsed[0]); err != nil {
				t.Fatal(err)
			}
			if err := s.Check(); err != nil {
				t.Fatalf("round %d: %v\nscript: %s", round, err, script.String())
			}
			// The cursor shows on the canvas, or in the status line while
			// a file name is typed there.
			mode := s.Editor.Mode()
			if scr := s.Term.Screen(); !scr.CursorShown || (scr.H > 1 && (scr.CursorY == scr.H-1) != asking(mode)) {
				t.Fatalf("round %d: cursor not visible where it belongs in mode %v (shown %v, at %d,%d of %dx%d)\nscript: %s",
					round, mode, scr.CursorShown, scr.CursorX, scr.CursorY, scr.W, scr.H, script.String())
			}
			doc := s.Editor.Doc()
			if doc != was {
				opened++
				if s.Editor.File() == "" {
					described++ // made from the description
				}
				if s.Editor.Modified() || mode != editor.Normal || len(s.Editor.Selected()) > 0 {
					t.Fatalf("round %d: just opened, the drawing is modified (%v), in mode %v, with %d shapes selected\nscript: %s",
						round, s.Editor.Modified(), mode, len(s.Editor.Selected()), script.String())
				}
			}
			if c := s.Editor.Cursor(); !doc.Bounds().Contains(c) {
				t.Fatalf("round %d: cursor %v left the canvas\nscript: %s", round, c, script.String())
			}
			// Undo and redo go one step along the history, to the drawing
			// exactly as it was then, and every other key leaves the
			// history alone or adds one step to it at the place where the
			// drawing is, which is the end of it from then on.
			nowUndo, nowRedo := s.Editor.History()
			switch {
			case wasNormal && (k == "u" || k == "<C-z>"):
				if nowUndo != max(undo-1, 0) || nowUndo+nowRedo != undo+redo {
					t.Fatalf("round %d: undo left %d changes to undo and %d to redo, of %d and %d\nscript: %s", round, nowUndo, nowRedo, undo, redo, script.String())
				}
				undone += undo - nowUndo
			case wasNormal && (k == "U" || k == "<C-y>" || k == "<C-r>"):
				if nowRedo != max(redo-1, 0) || nowUndo+nowRedo != undo+redo {
					t.Fatalf("round %d: redo left %d changes to undo and %d to redo, of %d and %d\nscript: %s", round, nowUndo, nowRedo, undo, redo, script.String())
				}
				redone += redo - nowRedo
			case nowUndo == undo+1 && nowRedo == 0:
				history = append(history[:nowUndo], s.drawing())
			case nowUndo != undo || nowRedo != redo:
				t.Fatalf("round %d: %s left %d changes to undo and %d to redo, of %d and %d\nscript: %s", round, k, nowUndo, nowRedo, undo, redo, script.String())
			}
			if mode == editor.Normal {
				if got := s.drawing(); got != history[nowUndo] {
					t.Fatalf("round %d: with %d changes to undo and %d to redo the drawing is\n%s\nand was, at that point\n%s\nscript: %s", round, nowUndo, nowRedo, got, history[nowUndo], script.String())
				}
				if doc == was && doc.Bounds() != canvas {
					reopened++ // undo or redo of the opening of a drawing
				}
			}
			// The groups are groups at every step: each in one group at
			// the most, and of two members or more. The selection is whole
			// groups, and nothing in it is locked. What is locked is as it
			// was, unless the key took a change back or made it again.
			if why := misgrouped(doc); why != "" {
				t.Fatalf("round %d: %s\n%s\nscript: %s", round, why, doc.Encode(), script.String())
			}
			selected := map[diagram.ID]bool{}
			for _, sh := range s.Editor.Selected() {
				selected[sh.ID()] = true
			}
			for _, sh := range doc.Shapes() {
				if doc.Locked(sh) {
					locked++
				}
				if selected[sh.ID()] && doc.Locked(sh) {
					t.Fatalf("round %d: shape %d is locked and selected\nscript: %s", round, sh.ID(), script.String())
				}
				for _, o := range doc.Together(sh) {
					if selected[sh.ID()] != selected[o.ID()] {
						t.Fatalf("round %d: of shapes %d and %d, which are in one group, one is selected\nscript: %s", round, sh.ID(), o.ID(), script.String())
					}
				}
				undoing := wasNormal && strings.Contains("u U <C-z> <C-y> <C-r>", k)
				if before, ok := kept[sh.ID()]; ok && doc == was && !undoing && doc.Locked(sh) && fmt.Sprintf("%+v", sh) != before {
					t.Fatalf("round %d: %s changed a locked shape from %s to %+v\nscript: %s", round, k, before, sh, script.String())
				}
			}
			// Attached lines are on their boxes at every step, also half
			// way through a move or a resize.
			for _, sh := range doc.Shapes() {
				if l, ok := sh.(*diagram.Line); ok {
					if why := misattached(doc, l); why != "" {
						t.Fatalf("round %d: line %v %s\nscript: %s", round, l.Points, why, script.String())
					}
				}
			}
			// Labels and texts are whole characters at every step, also
			// half way through typing one, and the screen never has half
			// of a character two cells wide.
			for _, sh := range doc.Shapes() {
				content := ""
				switch sh := sh.(type) {
				case *diagram.Box:
					content = sh.Label
				case *diagram.Text:
					content = sh.Content
				}
				if err := diagram.CheckContent(content); err != nil {
					t.Fatalf("round %d: %q is in the drawing: %v\nscript: %s", round, content, err, script.String())
				}
				if cells.StringWidth(content) > len([]rune(content)) {
					wide++
				}
				if strings.ContainsAny(content, "\u0301\u200d\ufe0f") {
					joined++
				}
			}
			for frame, i := s.Editor.Frame(), 0; i < len(frame.Cells); i++ {
				if frame.Cells[i].Ch == 0 && (i%frame.W == 0 || frame.Cells[i-1].Ch == 0) {
					t.Fatalf("round %d: the screen has half a character at %d,%d\nscript: %s", round, i%frame.W, i/frame.W, script.String())
				}
			}
			if s.Editor.Mode() != editor.Normal {
				continue // a text being retyped may be empty for the moment
			}
			// What is on screen can be saved and comes back the same.
			file := doc.Encode()
			if back, err := diagram.Decode(file); err != nil {
				t.Fatalf("round %d: the drawing would not open again: %v\n%s\nscript: %s", round, err, file, script.String())
			} else if !sameShapes(back.Shapes(), doc.Shapes()) || back.Bounds() != doc.Bounds() {
				t.Fatalf("round %d: the drawing would open again as\n%s\nfrom\n%s\nscript: %s", round, back.Encode(), file, script.String())
			}
			// What is on screen can be exported, and the two pictures of
			// it have the same rows, each as wide in one as in the other.
			screen, ascii := strings.Split(diagram.PlainText(doc.Shapes(), false), "\n"), strings.Split(diagram.PlainText(doc.Shapes(), true), "\n")
			if len(screen) != len(ascii) || (len(doc.Shapes()) > 0) != (len(screen) > 1) {
				t.Fatalf("round %d: %d shapes are %d rows as on screen and %d in ASCII\nscript: %s", round, len(doc.Shapes()), len(screen), len(ascii), script.String())
			}
			// A row is measured as it is drawn, cell by cell. Written out
			// as one string, a border or an arrow head would be taken to
			// be one character with a skin tone typed right after it, so
			// for the measuring they are other characters of one cell.
			drawn := func(row string) string {
				return strings.Map(func(r rune) rune {
					if r >= 0x2500 && r <= 0x25FF && cells.Narrow(r) {
						return '-'
					}
					return r
				}, row)
			}
			for y := range screen {
				if a, b := cells.StringWidth(drawn(screen[y])), cells.StringWidth(ascii[y]); a != b || a > doc.Bounds().W {
					t.Fatalf("round %d: row %d is %q, %d cells, and in ASCII %q, %d cells\nscript: %s", round, y, screen[y], a, ascii[y], b, script.String())
				}
			}
			for _, sh := range doc.Shapes() {
				if !doc.Bounds().ContainsRect(sh.Bounds()) {
					t.Fatalf("round %d: shape %#v is not inside the canvas\nscript: %s", round, sh, script.String())
				}
				if why := malformed(sh); why != "" {
					t.Fatalf("round %d: shape %#v %s\nscript: %s", round, sh, why, script.String())
				}
				if l, ok := sh.(*diagram.Line); ok {
					for _, end := range l.Ends {
						if end.Attach.Box != 0 {
							attached++
						}
						if end.Arrow {
							heads++
						}
					}
				}
			}
			for _, sh := range s.Editor.Selected() {
				picked++
				if sh.ID() == 0 {
					t.Fatalf("round %d: a shape that is not in the document is selected\nscript: %s", round, script.String())
				}
			}
		}
	}
}

// misgrouped says what is wrong with the groups of a drawing, if anything:
// a group that is in two groups, or one with fewer than two members.
func misgrouped(doc *diagram.Document) string {
	outer := map[diagram.ID]diagram.ID{}
	in := map[diagram.ID]map[diagram.ID]bool{}
	for _, sh := range doc.Shapes() {
		inner := sh.ID()
		groups := diagram.GroupsOf(sh)
		for i, g := range groups {
			up := diagram.ID(0)
			if i+1 < len(groups) {
				up = groups[i+1]
			}
			if was, seen := outer[g]; seen && was != up {
				return fmt.Sprintf("group %d is in group %d and in group %d", g, was, up)
			}
			outer[g] = up
			if in[g] == nil {
				in[g] = map[diagram.ID]bool{}
			}
			in[g][inner] = true
			inner = g
		}
		if (len(groups) == 0) != (sh.Group() == 0) || (len(groups) > 0 && sh.Group() != groups[len(groups)-1]) {
			return fmt.Sprintf("shape %d is in the groups %v and says its outermost group is %d", sh.ID(), groups, sh.Group())
		}
	}
	for g, members := range in {
		if len(members) < 2 {
			return fmt.Sprintf("group %d has %d member", g, len(members))
		}
	}
	return ""
}

// asking reports whether something is typed in the status line in this
// mode: a file name, or the spacing of the grid.
func asking(mode editor.Mode) bool {
	return mode == editor.SaveAs || mode == editor.OpenFile || mode == editor.ExportTo || mode == editor.Spacing
}

// sameShapes reports whether two lists hold shapes that are the same in
// everything, IDs and attachments included, in the same order.
func sameShapes(a, b []diagram.Shape) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

// malformed says what is wrong with a shape that moving or resizing must
// never leave behind, or "" if it is fine.
func malformed(sh diagram.Shape) string {
	switch sh := sh.(type) {
	case *diagram.Box:
		if sh.Rect.W < 2 || sh.Rect.H < 2 {
			return "is smaller than 2 by 2"
		}
	case *diagram.Line:
		if len(sh.Points) < 2 {
			return "has fewer than two points"
		}
		for i := 1; i < len(sh.Points); i++ {
			a, b := sh.Points[i-1], sh.Points[i]
			if a == b || (a.X != b.X && a.Y != b.Y) {
				return "has a part that is not straight or has no length"
			}
		}
	}
	return ""
}

// misattached says what is wrong with the attachments of a line, or "" if
// they are fine: an attached end is on the border of its box, in the place
// the attachment gives, and the line leaves the border straight.
func misattached(doc *diagram.Document, l *diagram.Line) string {
	n := len(l.Points)
	for e, end := range l.Ends {
		if end.Attach.Box == 0 {
			continue
		}
		at, next := l.Points[0], l.Points[1]
		if e == 1 {
			at, next = l.Points[n-1], l.Points[n-2]
		}
		b := doc.Box(end.Attach.Box)
		if b == nil {
			return fmt.Sprintf("is attached to box %d, which is not in the drawing", end.Attach.Box)
		}
		if !b.OnEdge(at) || end.Attach.Cell(b) != at {
			return fmt.Sprintf("is attached to box %+v at %v but ends on %v", b.Rect, end.Attach.Cell(b), at)
		}
		var leaves diagram.Dir
		switch {
		case next.X > at.X:
			leaves = diagram.East
		case next.X < at.X:
			leaves = diagram.West
		case next.Y > at.Y:
			leaves = diagram.South
		default:
			leaves = diagram.North
		}
		if leaves != end.Attach.Out() {
			return fmt.Sprintf("leaves box %+v the wrong way at %v", b.Rect, at)
		}
	}
	return ""
}

// Boxes are opaque: a line drawn across one is hidden inside it, already in
// the preview, and the label is left alone.
func TestLineAcrossABoxStopsAtItsEdges(t *testing.T) {
	s := start(t, 60, 10)
	s.play("<Right*6><Down>b<Right*10><Down*2><Enter>api<Esc>") // box 6,1 to 16,3
	s.play("<Left*16><Up>l<Right*22>")                          // from 0,2 to 22,2, not placed yet
	want := `

      ┌─────────┐
──────┤   api   ├──────
      └─────────┘
`
	s.wantCanvas(want)
	s.play("<Enter>")
	s.wantCanvas(want)
	line := s.Editor.Doc().Shapes()[1].(*diagram.Line)
	if line.Points[0] != (diagram.Point{X: 0, Y: 2}) || line.Points[1] != (diagram.Point{X: 22, Y: 2}) {
		t.Errorf("line = %v; hiding its middle must not change the line itself", line.Points)
	}

	// The other order: a box placed over a line. The preview hides the line
	// inside it too.
	s = start(t, 60, 10)
	s.play("<Down*2>l<Right*22><Enter>")
	s.play("<Left*16><Up>b<Right*10><Down*2>")
	s.wantCanvas(`

      ┌─────────┐
──────┤         ├──────
      └─────────┘
`)
	s.play("<Enter>api<Esc>")
	s.wantCanvas(want)
}

// A line that stops in the cell next to a box edge is pulled onto the edge.
func TestLineEndingNextToABoxSnapsOntoIt(t *testing.T) {
	tests := []struct {
		name, script, want string
		end                diagram.Point
	}{
		{"from the left", "<Down*2>l<Right*5>", `

      ┌───┐
──────┤ x │
      └───┘
`, diagram.Point{X: 6, Y: 2}},
		{"from the right", "<Right*16><Down*2>l<Left*5>", `

      ┌───┐
      │ x ├──────
      └───┘
`, diagram.Point{X: 10, Y: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := start(t, 60, 12)
			s.play("<Right*6><Down>b<Right*4><Down*2><Enter>x<Esc><Left*10><Up*3>") // box 6,1 to 10,3; back to 0,0
			s.play(tt.script)
			s.wantCanvas(tt.want) // the preview already shows the join
			s.play("<Enter>")
			s.wantCanvas(tt.want)
			line := s.Editor.Doc().Shapes()[1].(*diagram.Line)
			if got := line.Points[len(line.Points)-1]; got != tt.end {
				t.Errorf("line ends at %v, want it moved onto the edge at %v", got, tt.end)
			}
		})
	}

	// From above and below, and starting next to the box instead of ending
	// there.
	s := start(t, 60, 12)
	s.play("<Right*6><Down*3>b<Right*4><Down*2><Enter>x<Esc>") // box 6,3 to 10,5
	s.play("<Left*2><Up*5>l<Down*2><Enter>")                   // 8,0 down to 8,2
	s.play("<Down*4>l<Down*2><Enter>")                         // from 8,6, just under the box, down to 8,8
	s.wantCanvas(`
        │
        │
        │
      ┌─┴─┐
      │ x │
      └─┬─┘
        │
        │
        │
`)
	down := s.Editor.Doc().Shapes()[2].(*diagram.Line)
	if down.Points[0] != (diagram.Point{X: 8, Y: 5}) {
		t.Errorf("line starts at %v, want its start moved onto the bottom edge at 8,5", down.Points[0])
	}

	// Two cells short is a gap the user asked for.
	s.play("<Left*8><Up*4>l<Right*4><Enter>") // 0,4 to 4,4
	s.wantCanvas(`
        │
        │
        │
      ┌─┴─┐
───── │ x │
      └─┬─┘
        │
        │
        │
`)
}

// Placing a box next to the end of a line that is already there pulls the
// line onto the new box, and the preview says so beforehand.
func TestBoxPlacedNextToALineEndPullsItIn(t *testing.T) {
	s := start(t, 60, 10)
	s.play("<Down*2>l<Right*5><Enter>")     // 0,2 to 5,2
	s.play("<Right><Up>b<Right*4><Down*2>") // box 6,1 to 10,3, not placed yet
	want := `

      ┌───┐
──────┤   │
      └───┘
`
	s.wantCanvas(want)
	line := s.Editor.Doc().Shapes()[0].(*diagram.Line)
	if line.Points[1] != (diagram.Point{X: 5, Y: 2}) {
		t.Fatalf("line ends at %v while the box is only a preview; want it untouched at 5,2", line.Points[1])
	}

	// Backing out leaves the line as it was.
	s.play("<Esc>")
	s.wantCanvas(`


──────
`)
	if line.Points[1] != (diagram.Point{X: 5, Y: 2}) {
		t.Errorf("line ends at %v after cancelling the box, want 5,2", line.Points[1])
	}

	s.play("<Left*4><Up*2>b<Right*4><Down*2><Enter><Esc>")
	s.wantCanvas(want)
	if line.Points[1] != (diagram.Point{X: 6, Y: 2}) {
		t.Errorf("line ends at %v after placing the box, want it on the edge at 6,2", line.Points[1])
	}
}

// e on a box inside a container edits the inner box, whichever was drawn
// first, since that is the one showing there.
func TestEditPicksTheBoxShowingUnderTheCursor(t *testing.T) {
	s := start(t, 60, 12)
	s.play("<Right*2><Down*2>b<Right*6><Down*2><Enter>in<Esc>") // box 2,2 to 8,4
	s.play("<Left*8><Up*4>b<Right*14><Down*6><Enter><Esc>")     // container 0,0 to 14,6 around it
	s.play("<Left*9><Up*3>e!<Esc>")                             // cursor 5,3, on the inner box
	s.play("<Right*6>eout<Esc>")                                // cursor 11,3, on the container only
	s.wantCanvas(`
┌─────────────┐
│ out         │
│ ┌─────┐     │
│ │ in! │     │
│ └─────┘     │
│             │
└─────────────┘
`)
}

// A box with boxes inside shows its label as a title in its top left
// corner. Here the boxes come first and the container is drawn around them.
func TestContainerDrawnAroundBoxes(t *testing.T) {
	s := start(t, 60, 14)
	s.play("<Right*3><Down*2>b<Right*8><Down*2><Enter>web<Esc>") // 3,2 to 11,4
	s.play("<Right*4><Up*2>b<Right*8><Down*2><Enter>api<Esc>")   // 15,2 to 23,4
	s.play("<Left*8><Down*2>b<Right*8><Down*2><Enter>db<Esc>")   // 15,6 to 23,8
	s.play("<Left*22><Up*8>b<Right*24><Down*9><Enter>")          // the container, 1,0 to 25,9

	// Typing its label starts in the title position, not the centre.
	s.wantMode(editor.TypeLabel)
	s.wantCursor(3, 1)
	s.play("vp")
	s.wantCursor(5, 1)
	s.play("c<Esc>")
	s.wantCanvas(vpcPicture)
	wantVPC(t, s)
}

// The other order: a labelled box first, then boxes put inside it. Its
// label starts out centred and moves up when the first box goes in.
func TestBoxesPutInsideALabelledBox(t *testing.T) {
	s := start(t, 60, 14)
	s.play("<Right>b<Right*24><Down*9><Enter>vpc<Esc>") // 1,0 to 25,9
	s.wantCanvas(`
 ┌───────────────────────┐
 │                       │
 │                       │
 │                       │
 │          vpc          │
 │                       │
 │                       │
 │                       │
 │                       │
 └───────────────────────┘
`)

	// Already while the first box inside is only a preview.
	s.play("<Left*22><Up*7>b<Right*8><Down*2>")
	s.wantCanvas(`
 ┌───────────────────────┐
 │ vpc                   │
 │ ┌───────┐             │
 │ │       │             │
 │ └───────┘             │
 │                       │
 │                       │
 │                       │
 │                       │
 └───────────────────────┘
`)
	// Backing out puts it back in the centre.
	s.play("<Esc>")
	if got := s.Term.Screen().Row(4); got != " │          vpc          │" {
		t.Errorf("row 4 after cancelling the box inside = %q, want the label centred again", got)
	}

	s.play("<Left*8><Up*2>b<Right*8><Down*2><Enter>web<Esc>")  // 3,2 to 11,4
	s.play("<Right*4><Up*2>b<Right*8><Down*2><Enter>api<Esc>") // 15,2 to 23,4
	s.play("<Left*8><Down*2>b<Right*8><Down*2><Enter>db<Esc>") // 15,6 to 23,8
	s.wantCanvas(vpcPicture)
	wantVPC(t, s)
}

const vpcPicture = `
 ┌───────────────────────┐
 │ vpc                   │
 │ ┌───────┐   ┌───────┐ │
 │ │  web  │   │  api  │ │
 │ └───────┘   └───────┘ │
 │                       │
 │             ┌───────┐ │
 │             │  db   │ │
 │             └───────┘ │
 └───────────────────────┘
`

// wantVPC checks what both orders must end with: four boxes and nothing
// else, the title being the container's own label, which e edits.
func wantVPC(t *testing.T, s *session) {
	t.Helper()
	s.wantShapes(4)
	labels := map[string]diagram.Rect{}
	for _, sh := range s.Editor.Doc().Shapes() {
		box, ok := sh.(*diagram.Box)
		if !ok {
			t.Fatalf("document holds %#v; the title must not be a separate shape", sh)
		}
		labels[box.Label] = box.Rect
	}
	if got, want := labels["vpc"], (diagram.Rect{X: 1, Y: 0, W: 25, H: 10}); got != want {
		t.Fatalf("the box labelled vpc is %+v, want the container %+v (labels: %v)", got, want, labels)
	}

	// From an empty spot inside the container, e continues its title.
	c := s.Editor.Cursor()
	s.play(fmt.Sprintf("<Left*%d><Up*%d><Right*13><Down*5>e", c.X, c.Y)) // to 13,5
	s.wantMode(editor.TypeLabel)
	s.wantCursor(6, 1)
	s.play(" prod")
	s.wantCursor(11, 1)
	if got := s.Term.Screen().Row(1); got != " │ vpc prod              │" {
		t.Errorf("title row while typing = %q", got)
	}
	// Ctrl+C puts the old title back; Esc keeps the new one.
	s.play("<C-c>")
	s.wantCanvas(vpcPicture)
	s.play("e-1<Esc>")
	if got := s.Term.Screen().Row(1); got != " │ vpc-1                 │" {
		t.Errorf("title row after editing = %q", got)
	}
	for _, sh := range s.Editor.Doc().Shapes() {
		if box := sh.(*diagram.Box); box.Rect.W == 25 && box.Label != "vpc-1" {
			t.Errorf("container label = %q, want vpc-1", box.Label)
		}
	}
}

// pipeline draws four boxes in a row that run well past the right edge of
// a 40-column screen, and two more below the third that run past the
// bottom of a 12-row one, then puts the cursor back at 0,0:
//
//	ingest at 2,1   queue at 20,1   worker at 38,1   store at 56,1
//	                                audit at 38,8
//	                                archive at 38,15
const pipeline = "<Right*2><Down>b<Right*11><Down*2><Enter>ingest<Esc>" +
	"<Up>l<Right*6><Enter><Right><Up>b<Right*11><Down*2><Enter>queue<Esc>" +
	"<Up>l<Right*6><Enter><Right><Up>b<Right*11><Down*2><Enter>worker<Esc>" +
	"<Up>l<Right*6><Enter><Right><Up>b<Right*11><Down*2><Enter>store<Esc>" +
	"<Left*24>l<Down*4><Enter><Left*5><Down>b<Right*11><Down*2><Enter>audit<Esc>" +
	"<Left*6>l<Down*4><Enter><Left*5><Down>b<Right*11><Down*2><Enter>archive<Esc>" +
	"<Left*49><Up*17>"

func (s *session) wantView(x, y int) {
	s.t.Helper()
	if got := s.Editor.View(); got != (diagram.Point{X: x, Y: y}) {
		s.t.Errorf("view starts at %v, want %d,%d", got, x, y)
	}
}

// The cursor walks off the right and the bottom of the window and the view
// goes with it, a column or a row at a time, keeping four columns and two
// rows in sight ahead of the cursor.
func TestViewFollowsTheCursorPastTheEdges(t *testing.T) {
	s := start(t, 40, 12).play(pipeline) // 40 columns by 11 rows of canvas
	s.wantView(0, 0)
	atStart := `

  ┌──────────┐      ┌──────────┐      ┌─
  │  ingest  ├──────┤  queue   ├──────┤
  └──────────┘      └──────────┘      └─




                                      ┌─
                                      │
                                      └─
`
	s.wantCanvas(atStart)

	// Up to four columns from the right edge nothing scrolls.
	s.play("<Down*2><Right*35>")
	s.wantView(0, 0)
	s.wantCursor(35, 2)
	s.wantCanvas(atStart)

	// The next step moves the canvas, not the cursor on screen.
	s.play("<Right>")
	s.wantView(1, 0)
	s.wantCursor(35, 2)
	s.wantStatus(" NORMAL  36,2 │ ")
	s.wantCanvas(`

 ┌──────────┐      ┌──────────┐      ┌──
 │  ingest  ├──────┤  queue   ├──────┤
 └──────────┘      └──────────┘      └──




                                     ┌──
                                     │
                                     └──
`)

	s.play("<Right*24>")
	s.wantView(25, 0)
	s.wantCursor(35, 2)
	s.wantStatus(" NORMAL  60,2 │ ")
	s.wantCanvas(`

──────┐      ┌──────────┐      ┌────────
eue   ├──────┤  worker  ├──────┤  store
──────┘      └────┬─────┘      └────────
                  │
                  │
                  │
                  │
             ┌────┴─────┐
             │  audit   │
             └────┬─────┘
`)

	// Downwards: two rows are kept in sight below the cursor.
	s.play("<Down*6>")
	s.wantView(25, 0)
	s.wantCursor(35, 8)
	s.play("<Down>")
	s.wantView(25, 1)
	s.wantCursor(35, 8)
	s.play("<Down*7>")
	s.wantView(25, 8)
	s.wantCursor(35, 8)
	s.wantStatus(" NORMAL  60,16 │ ")
	s.wantCanvas(`
             ┌────┴─────┐
             │  audit   │
             └────┬─────┘
                  │
                  │
                  │
                  │
             ┌────┴─────┐
             │ archive  │
             └──────────┘
`)

	// And back: the same margins apply on the left and at the top.
	s.play("<Left*31>")
	s.wantView(25, 8)
	s.wantCursor(4, 8)
	s.play("<Left>")
	s.wantView(24, 8)
	s.wantCursor(4, 8)
	s.play("<Up*6>")
	s.wantView(24, 8)
	s.wantCursor(4, 2)
	s.play("<Up>")
	s.wantView(24, 7)
	s.wantCursor(4, 2)

	// A jump takes the view as far as the cursor went and no further.
	s.play("<S-Right*4>")
	s.wantView(25, 7)
	s.wantCursor(35, 2)
	s.play("<S-Left*10><S-Up*10>")
	s.wantView(0, 0)
	s.wantCursor(0, 0)
	s.wantCanvas(atStart)
}

// A box can be larger than the screen: its first corner scrolls out of
// sight while the cursor goes to the second.
func TestBoxWithCornersAScreenApart(t *testing.T) {
	s := start(t, 40, 12)
	s.play("<Right*3><Down>b<Right*60><Down*20>")
	s.wantStatus(" BOX  63,21  61x21 │ Enter  Esc")
	s.wantView(28, 13)
	s.wantCursor(35, 8)
	wall := strings.Repeat(" ", 35) + "│\n"
	farCorner := "\n" + strings.Repeat(wall, 8) + strings.Repeat("─", 35) + "┘\n"
	s.wantCanvas(farCorner)

	// Placing it starts the label, which is in the middle of the box, so
	// the view goes there, just far enough.
	s.play("<Enter>")
	s.wantMode(editor.TypeLabel)
	s.wantView(28, 9)
	s.wantCursor(5, 2)
	s.play("platform")
	s.wantStatus(" LABEL  37,11 │ ")
	s.wantCursor(9, 2)
	if got := s.Term.Screen().Row(2); got != " platform                          │" {
		t.Errorf("label row while typing = %q", got)
	}

	// With the label done the view is back with the cursor.
	s.play("<Esc>")
	s.wantView(28, 13)
	s.wantCursor(35, 8)
	s.wantCanvas(farCorner)
	box := s.Editor.Doc().Shapes()[0].(*diagram.Box)
	if box.Rect != (diagram.Rect{X: 3, Y: 1, W: 61, H: 21}) || box.Label != "platform" {
		t.Errorf("box = %+v %q, want 61x21 at 3,1 labelled platform", box.Rect, box.Label)
	}

	// The first corner is where it was marked.
	s.play("<S-Left*8><S-Up*5>")
	s.wantView(0, 0)
	s.wantCursor(0, 1)
	s.wantCanvas("\n\n   ┌" + strings.Repeat("─", 36) + "\n" + strings.Repeat("   │\n", 9))

	// Marking the corners the other way round, from bottom right to top
	// left, gives the same box.
	s = start(t, 40, 12)
	s.play("<Right*63><Down*21>b<Left*60><Up*20><Enter><Esc>")
	if got := s.Editor.Doc().Shapes()[0].(*diagram.Box).Rect; got != box.Rect {
		t.Errorf("box marked from the far corner = %+v, want %+v", got, box.Rect)
	}
}

// Shrinking the terminal to almost nothing keeps the cursor on screen at
// every size, and growing it again brings back exactly what was there.
func TestShrinkToTinyAndBack(t *testing.T) {
	s := start(t, 40, 12).play("<Right*3><Down>b<Right*20><Down*6><Enter>svc<Esc>") // cursor 23,7
	before := s.Screen()

	sizes := []struct {
		size   string
		canvas string
		status string // "" when there is no room for a status line
		cx, cy int
	}{
		{"24x6", "                   │\n                   │\n───────────────────┘", " NORMAL  23,7 │ q quit", 19, 2},
		{"12x4", "       │\n───────┘", "NORMAL 23,7", 7, 1},
		{"5x2", "──┘", "NORMA", 2, 0},
		{"3x1", "─┘", "", 1, 0},
		{"1x1", "┘", "", 0, 0},
		{"2x2", "─┘", "NO", 1, 0},
	}
	for _, sz := range sizes {
		s.play("<Resize " + sz.size + ">")
		scr := s.Term.Screen()
		rows := strings.Split(strings.TrimRight(s.Screen(), "\n"), "\n")
		canvas := rows
		if sz.status != "" {
			canvas = rows[:len(rows)-1]
			if got := scr.Row(scr.H - 1); got != sz.status {
				t.Errorf("at %s the status line is %q, want %q", sz.size, got, sz.status)
			}
		}
		if got := strings.TrimRight(strings.Join(canvas, "\n"), "\n"); got != sz.canvas {
			t.Errorf("at %s the canvas shows:\n%s\nwant:\n%s", sz.size, got, sz.canvas)
		}
		if !scr.CursorShown || scr.CursorX != sz.cx || scr.CursorY != sz.cy {
			t.Errorf("at %s the cursor is at %d,%d (shown %v), want %d,%d", sz.size, scr.CursorX, scr.CursorY, scr.CursorShown, sz.cx, sz.cy)
		}
	}

	s.play("<Resize 40x12>")
	if got := s.Screen(); got != before {
		t.Errorf("after shrinking and growing back the screen is:\n%s\nwant it as before:\n%s", got, before)
	}

	// The same in the middle of placing a box and of typing a text.
	for _, script := range []string{"<Right*30><Down*12>b<Right*9><Down*4>", "<Right*40><Down*15>thello<A-Enter>wor"} {
		s := start(t, 40, 12).play(pipeline + script)
		before := s.Screen()
		for _, size := range []string{"9x3", "2x2", "1x1", "4x1", "17x5"} {
			s.play("<Resize " + size + ">")
			scr := s.Term.Screen()
			if !scr.CursorShown || (scr.H > 1 && scr.CursorY == scr.H-1) {
				t.Errorf("%s at %s: cursor at %d,%d (shown %v), want it visible on the canvas", script, size, scr.CursorX, scr.CursorY, scr.CursorShown)
			}
		}
		s.play("<Resize 40x12>")
		if got := s.Screen(); got != before {
			t.Errorf("%s: after shrinking and growing back the screen is:\n%s\nwant it as before:\n%s", script, got, before)
		}
	}

	// Keys that do not scroll the small window do not lose the place
	// either: a step that stays in view, a key that does nothing.
	s = start(t, 40, 12).play("<Right*3><Down>b<Right*20><Down*6><Enter>svc<Esc>")
	s.play("<Resize 12x4><Left><Esc>x")
	s.wantView(16, 6)
	s.play("<Resize 40x12>")
	s.wantView(0, 0)
	s.wantCursor(22, 7)

	// Scrolling while the window is small is a decision to be somewhere
	// else, and growing the window respects it.
	s.play("<Resize 12x4><Left*10>")
	s.wantView(8, 6)
	s.play("<Resize 40x12>")
	s.wantView(8, 5)
	s.wantCursor(4, 2)
}

// The status line gives up what matters least first as the screen narrows:
// the longer reminders, then all but the way out, then the position, and
// the mode last.
func TestStatusLineCutsDownSensibly(t *testing.T) {
	box := "<Right*3><Down>b<Right*20><Down*6><Enter>svc<Esc>" // leaves the cursor at 23,7
	tests := []struct {
		name, script string
		widths       []int
		want         []string
	}{
		{"normal", box, []int{160, 159, 158, 151, 150, 141, 140, 125, 124, 97, 96, 87, 86, 79, 78, 71, 70, 61, 60, 53, 52, 39, 38, 31, 30, 22, 21, 13, 12, 11, 10, 7, 6, 3, 1}, []string{
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  # grid  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  # grid  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  K unlock  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  u undo  U redo  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  p paste  w save  o open  E export  q quit  Shift+arrows jump",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  o open  E export  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  o open  E export  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  o open  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  o open  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  v area  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  s select  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  e edit  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  w save  q quit",
			" NORMAL  23,7 │ b box  l line  t text  w save  q quit",
			" NORMAL  23,7 │ b l t e s v w o  q quit",
			" NORMAL  23,7 │ b l t e s v w o  q quit",
			" NORMAL  23,7 │ b l t e  q quit",
			" NORMAL  23,7 │ b l t e  q quit",
			" NORMAL  23,7 │ q quit",
			" NORMAL  23,7 │ q quit",
			" NORMAL  23,7",
			" NORMAL  23,7",
			"NORMAL 23,7",
			"NORMAL 23,7",
			" NORMAL",
			" NORMAL",
			"NORMAL",
			"NOR",
			"N",
		}},
		{"placing a box", box + "b<Right*3><Down*2>", []int{80, 71, 70, 41, 40, 28, 27, 15, 14, 12, 11, 4}, []string{
			" BOX  26,9  4x3 │ Enter place  Esc cancel  arrows move the other corner",
			" BOX  26,9  4x3 │ Enter place  Esc cancel  arrows move the other corner",
			" BOX  26,9  4x3 │ Enter place  Esc cancel",
			" BOX  26,9  4x3 │ Enter place  Esc cancel",
			" BOX  26,9  4x3 │ Enter  Esc",
			" BOX  26,9  4x3 │ Enter  Esc",
			" BOX  26,9  4x3",
			" BOX  26,9  4x3",
			"BOX 26,9 4x3",
			"BOX 26,9 4x3",
			" BOX",
			" BOX",
		}},
		{"placing a line", box + "l<Right*3>", []int{91, 90, 70, 54, 38, 25, 12, 5}, []string{
			" LINE  26,7 │ Enter place  Esc cancel  Tab other bend  > < arrow heads  arrows move the end",
			" LINE  26,7 │ Enter place  Esc cancel  Tab other bend  > < arrow heads",
			" LINE  26,7 │ Enter place  Esc cancel  Tab other bend  > < arrow heads",
			" LINE  26,7 │ Enter place  Esc cancel  Tab other bend",
			" LINE  26,7 │ Enter place  Esc cancel",
			" LINE  26,7 │ Enter  Esc",
			" LINE  26,7",
			" LINE",
		}},
		{"typing", box + "<Down*3>tab", []int{80, 79, 78, 54, 53, 39, 38, 23, 22, 12}, []string{
			" TEXT  25,10 │ Esc done  Enter new line  Ctrl+C cancel  arrows move in the text",
			" TEXT  25,10 │ Esc done  Enter new line  Ctrl+C cancel  arrows move in the text",
			" TEXT  25,10 │ Esc done  Enter new line  Ctrl+C cancel",
			" TEXT  25,10 │ Esc done  Enter new line  Ctrl+C cancel",
			" TEXT  25,10 │ Esc done  Enter new line",
			" TEXT  25,10 │ Esc done  Enter new line",
			" TEXT  25,10 │ Esc done",
			" TEXT  25,10 │ Esc done",
			" TEXT  25,10",
			" TEXT  25,10",
		}},
		{"the quit question", box + "q", []int{90, 82, 81, 65, 64, 59, 58, 52, 51, 46, 45, 39, 38, 15, 14, 8, 7, 4}, []string{
			" QUIT  23,7 │ Unsaved changes. Quit anyway?  y quit  w save first  other keys stay",
			" QUIT  23,7 │ Unsaved changes. Quit anyway?  y quit  w save first  other keys stay",
			" QUIT  23,7 │ Unsaved changes. Quit anyway?  y quit  w save first",
			" QUIT  23,7 │ Unsaved changes. Quit anyway?  y quit  w save first",
			" QUIT │ Unsaved changes. Quit anyway?  y quit  w save first",
			" QUIT │ Unsaved changes. Quit anyway?  y quit  w save first",
			" Unsaved changes. Quit anyway?  y quit  w save first",
			" Unsaved changes. Quit anyway?  y quit  w save first",
			" QUIT │ Not saved. Quit?  y quit  w save first",
			" QUIT │ Not saved. Quit?  y quit  w save first",
			" Not saved. Quit?  y quit  w save first",
			" Not saved. Quit?  y quit  w save first",
			" QUIT │ Quit? y",
			" QUIT │ Quit? y",
			" Quit? y",
			" Quit? y",
			" Quit?",
			" Qui",
		}},
		{"a message", box + "b<Enter>", []int{80, 73, 72, 62, 61, 56, 55, 30, 2}, []string{
			" BOX  23,7  1x1 │ Move first: the corners need different rows and columns",
			" BOX  23,7  1x1 │ Move first: the corners need different rows and columns",
			" BOX │ Move first: the corners need different rows and columns",
			" BOX │ Move first: the corners need different rows and columns",
			" Move first: the corners need different rows and columns",
			" Move first: the corners need different rows and columns",
			" Move first: the corners need different rows and colum…",
			" Move first: the corners need…",
			" …",
		}},
	}
	for _, tt := range tests {
		s := start(t, 80, 4).play(tt.script)
		for i, w := range tt.widths {
			s.play(fmt.Sprintf("<Resize %dx4>", w))
			scr := s.Term.Screen()
			if got := scr.Row(3); got != tt.want[i] {
				t.Errorf("%s at width %d: status line is %q, want %q", tt.name, w, got, tt.want[i])
			}
			// Whatever it says, it is a full row of reverse video.
			for x := 0; x < w; x++ {
				if scr.At(x, 3).Style != term.Reverse {
					t.Errorf("%s at width %d: cell %d of the status line is not reverse video", tt.name, w, x)
					break
				}
			}
		}
	}
}

// With two rows there is one of canvas and the status line; with one row
// the canvas gets it, so the cursor can still be seen.
func TestStatusLineGivesWayToTheCanvas(t *testing.T) {
	s := start(t, 30, 2).play("thi<Esc><Right>")
	if got, want := s.Screen(), "hi\n NORMAL  1,0 │ b l t e  q quit\n"; got != want {
		t.Errorf("at 30x2 the screen is %q, want %q", got, want)
	}
	s.wantCursor(1, 0)

	s.play("<Resize 30x1>")
	if got, want := s.Screen(), "hi\n"; got != want {
		t.Errorf("at 30x1 the screen is %q, want only the canvas row %q", got, want)
	}
	s.wantCursor(1, 0)
	if st := s.Term.Screen().At(5, 0).Style; st != 0 {
		t.Errorf("the single row has style %d, want it plain like the canvas", st)
	}
}
