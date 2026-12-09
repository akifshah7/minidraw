package editor_test

import (
	"strings"
	"testing"

	"minidraw/internal/app"
	"minidraw/internal/cells"
	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
)

// Code points that cannot be told apart, or seen at all, in source.
const (
	acute = "\u0301"   // combining acute accent: "e" + acute is é
	coder = "👩\u200d💻" // two emoji joined into one by a zero width joiner
	heart = "\u2764\ufe0f"
)

// wideBox draws a box from 2,1 to 19,6, sixteen columns by four rows
// inside, and starts typing its label.
const wideBox = "<Right*2><Down>b<Right*17><Down*5><Enter>"

// The caret and the keys that delete go by what is seen as one character:
// a letter with its accent, a character two cells wide, a whole emoji.
func TestCaretMovesByCharacter(t *testing.T) {
	s := start(t, 70, 10).play(wideBox + "cafe" + acute + " 日本🚀")
	// Eleven cells, centred in sixteen: c a f é are at 5 to 8, the space
	// at 9, 日 at 10, 本 at 12, the rocket at 14.
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │  cafe` + acute + ` 日本🚀   │
  │                │
  │                │
  └────────────────┘
`)
	s.wantCursor(16, 3)
	for _, x := range []int{14, 12, 10, 9, 8, 7} {
		s.play("<Left>")
		s.wantCursor(x, 3)
	}
	for _, x := range []int{8, 9, 10, 12, 14, 16, 16} {
		s.play("<Right>")
		s.wantCursor(x, 3)
	}

	// Backspace takes the letter and its accent together.
	s.play("<Left*3><Left>")
	s.wantCursor(9, 3)
	s.play("<BS>")
	s.wantLabel("caf 日本🚀")
	s.wantCursor(9, 3) // ten cells now, from 6 on: the caret is after the f
	// Delete takes a character of two cells whole.
	s.play("<Right><Del>")
	s.wantLabel("caf 本🚀")
	s.play("<End><BS>")
	s.wantLabel("caf 本")
	s.wantCanvas(`

  ┌────────────────┐
  │                │
  │     caf 本     │
  │                │
  │                │
  └────────────────┘
`)

	// An accent typed after a letter goes on it, wherever the caret is,
	// and one typed where there is no letter is left out.
	s.play("<Home><Right*2>" + acute)
	s.wantLabel("ca" + acute + "f 本")
	s.wantCursor(10, 3)
	s.play("<Home>" + acute)
	s.wantLabel("ca" + acute + "f 本")
	s.wantStatus(" LABEL ", "Left out 1 character(s) that cannot be shown")

	// An emoji made of several code points arrives one at a time and is
	// one character once it is whole.
	s.play("<End>" + coder + heart)
	s.wantLabel("ca" + acute + "f 本" + coder + heart)
	s.wantCursor(16, 3) // ten cells, from 6 on
	s.play("<Left>")
	s.wantCursor(14, 3)
	s.play("<Left>")
	s.wantCursor(12, 3)
	s.play("<Del>")
	s.wantLabel("ca" + acute + "f 本" + heart)
	s.play("<Esc>")
	s.wantMode(editor.Normal)
	s.wantLabel("ca" + acute + "f 本" + heart)

	// A joiner typed between two emoji makes them one, and the caret is
	// after it, not inside it. So with the halves of a flag.
	s = start(t, 70, 10).play(wideBox + "👩💻<Left>\u200d")
	s.wantLabel(coder)
	s.wantCursor(12, 3)
	s.play("x<Left><BS>")
	s.wantLabel("x")
	s.play("🇯🇵")
	s.wantLabel("🇯🇵x")
	s.wantCursor(11, 3)
	s.play("<BS>")
	s.wantLabel("x")
}

// Rows are filled by cells, and Up and Down go to the character that is
// in the caret's column, not to the one with the same count.
func TestWideLabelRows(t *testing.T) {
	s := start(t, 60, 10).play("<Right*2><Down>b<Right*7><Down*4><Enter>日本語かなa")
	s.wantCanvas(`

  ┌──────┐
  │日本語│
  │かなa │
  │      │
  └──────┘
`)
	s.wantCursor(8, 3)
	s.play("<Up>")
	s.wantCursor(7, 2) // over 語, whose cells are 7 and 8
	s.play("<Down>")
	s.wantCursor(7, 3) // the a
	s.play("<Home>")
	s.wantCursor(3, 3)
	s.play("<Right><Up>")
	s.wantCursor(5, 2)
	// The end of a row that was broken where it was full is also the
	// start of the next. End stays on its row, kept inside the box, and
	// Home goes back to the start of the same row.
	s.play("<End>")
	s.wantCursor(8, 2)
	s.play("<Home>")
	s.wantCursor(3, 2)
	s.play("<End><Down>")
	s.wantCursor(8, 3)
	s.play("<Up><End><Right>")
	s.wantCursor(5, 3) // past か, the character after the break
	s.play("<Left>")
	s.wantCursor(3, 3)
	s.play("<Up><End>x")
	s.wantLabel("日本語xかなa")
	s.play("<BS><End>")
	s.wantLabel("日本語かなa")
	s.wantCursor(8, 3)

	// Up and Down to the end of a shorter row stay on that row too. The
	// rows are 日本|語か|なa in a box with five cells to a row.
	narrow := start(t, 60, 10).play("<Right*2><Down>b<Right*6><Down*5><Enter>日本語かなa")
	narrow.wantCanvas(`

  ┌─────┐
  │日本 │
  │語か │
  │ なa │
  │     │
  └─────┘
`)
	narrow.wantCursor(7, 4)
	narrow.play("<Up>")
	narrow.wantCursor(7, 3) // the end of 語か, not the start of なa
	narrow.play("<Up>")
	narrow.wantCursor(7, 2)
	narrow.play("<Down>")
	narrow.wantCursor(7, 3)
	narrow.play("x")
	narrow.wantLabel("日本語かxなa")

	// With more rows than the box has, the rows the caret is in show.
	// The mark for what is above stands in the second cell of か, so
	// that the rest of the row has not moved.
	s.play("<End>書き 東京")
	s.wantCanvas(`

  ┌──────┐
  │ …なa │
  │ 書き │
  │ 東京 │
  └──────┘
`)
	s.play("<Esc>")
	s.wantCanvas(`

  ┌──────┐
  │日本語│
  │かなa │
  │ 書き…│
  └──────┘
`)
	s.wantStatusLine(` NORMAL  9,5 │ Label does not fit the box. Cut: "東京"`)
}

func TestWideText(t *testing.T) {
	s := start(t, 40, 6).play("<Right*2><Down>t日本<Enter>cafe" + acute + "s")
	s.wantCanvas(`

  日本
  cafe` + acute + `s
`)
	s.wantCursor(7, 2)
	s.play("<Up>")
	s.wantCursor(6, 1) // the end of the shorter line above
	s.play("<Left>")
	s.wantCursor(4, 1)
	s.play("<Down>")
	s.wantCursor(4, 2)
	s.play("<Esc>")
	s.wantShapes(1)

	// Either cell of 本 is on the text: e opens it from the right half.
	s.play("<Right*3>e")
	s.wantMode(editor.TypeText)
	s.play("<Esc>s")
	if n := len(s.Editor.Selected()); n != 1 {
		t.Errorf("%d shapes selected from the right half of a character, want 1", n)
	}
	// The marks of a selected text are either side of its cells.
	s.wantCanvas(`

 ◆日本◆
 ◆cafe` + acute + `s◆
`)
}

// A text stops where the canvas ends, counted in cells.
func TestWideTextStaysOnTheCanvas(t *testing.T) {
	s := startOn(t, diagram.New(8, 3), 60, 5).play("<Right*3>tab日本")
	s.wantStatus(" TEXT ", "No room: the text would run off the canvas")
	row := func() string { return s.Term.Screen().Row(0) }
	// 日 is in columns 5 and 6 of eight: one cell is left, and 本 needs two.
	if got, want := row(), "   ab日 "+strings.Repeat("░", 52); got != want {
		t.Errorf("row 0 is %q, want %q", got, want)
	}
	s.play("c")
	if got, want := row(), "   ab日c"+strings.Repeat("░", 52); got != want {
		t.Errorf("row 0 is %q, want %q", got, want)
	}
}

// Where the screen ends in the middle of a character, a blank is shown in
// place of the half that is on it.
func TestWideAtTheEdgeOfTheScreen(t *testing.T) {
	s := start(t, 12, 3).play("t日本語日本語日本語<Esc>")
	row := func() string { return s.Term.Screen().Row(0) }
	// The view starts at the canvas's column 0, and has six characters.
	if got, want := row(), "日本語日本語"; got != want {
		t.Errorf("at the start: %q, want %q", got, want)
	}
	s.play("<Right*8>")
	// One column on: half of the first 日 is off to the left, and half of
	// the seventh character off to the right.
	if got, want := row(), " 本語日本語"; got != want {
		t.Errorf("one column on: %q, want %q", got, want)
	}
	s.play("<Right>")
	if got, want := row(), "本語日本語日"; got != want {
		t.Errorf("two columns on: %q, want %q", got, want)
	}
	// Narrower by a column, the view is one further on again.
	s.play("<Resize 11x3>")
	if got, want := row(), " 語日本語日"; got != want {
		t.Errorf("narrower: %q, want %q", got, want)
	}
	// And one more: the sixth character on the screen has one cell of the
	// two it needs, so the last column is blank.
	s.play("<Right>")
	if got, want := row(), "語日本語日"; got != want {
		t.Errorf("at the right edge: %q, want %q", got, want)
	}
	if got := s.Term.Screen().At(10, 0); got.Text() != " " {
		t.Errorf("the last column shows %q, want a blank", got.Text())
	}
}

// What the status line quotes from a label is measured in cells too, so
// the line is exactly as wide as the screen whatever it quotes.
func TestStatusLineWithWideCharacters(t *testing.T) {
	s := start(t, 70, 8).play("<Right*2><Down>b<Right*5><Down*2><Enter>日本語かな書き東京<Esc>")
	s.wantCanvas(`

  ┌────┐
  │日… │
  └────┘
`)
	s.wantStatusLine(` NORMAL  7,3 │ Label does not fit the box. Cut: "本語かな書き東京"`)
	for w := 70; w >= 1; w-- {
		s.play("<Resize " + itoa(w) + "x8>")
		scr := s.Term.Screen()
		used := 0
		for x := 0; x < scr.W; x++ {
			if c := scr.At(x, scr.H-1); c.Ch == 0 && (x == 0 || scr.At(x-1, scr.H-1).Ch == 0) {
				t.Fatalf("at %d columns the status line has half a character in column %d", w, x)
			}
			used++
		}
		line := scr.Row(scr.H - 1)
		if got := cells.StringWidth(line); got > w || used != w {
			t.Fatalf("at %d columns the status line %q is %d cells", w, line, got)
		}
		if w <= 50 && !strings.HasSuffix(line, "…") {
			t.Fatalf("at %d columns the status line %q does not say it is cut", w, line)
		}
	}
	s.play("<Resize 26x8>")
	s.wantStatusLine(` Label does not fit the b…`)
	// Half a character is not shown: a column more is a blank more, and
	// two columns more are one more character.
	s.play("<Resize 44x8>")
	s.wantStatusLine(` Label does not fit the box. Cut: "本語かな…`)
	s.play("<Resize 45x8>")
	s.wantStatusLine(` Label does not fit the box. Cut: "本語かな…`)
	s.play("<Resize 46x8>")
	s.wantStatusLine(` Label does not fit the box. Cut: "本語かな書…`)

}

// A message that names a shape by its label shows sixteen cells of it,
// and no half character.
func TestShapeNamedByAWideLabel(t *testing.T) {
	const box = "<Right*2><Down>b<Right*5><Down*2><Enter>"
	s := start(t, 70, 8).play(box + "日本語かな書き東<Esc>sd")
	s.wantStatus(" NORMAL ", `Deleted box "日本語かな書き東"`)
	// Seventeen cells: the last character would be half in, so it goes.
	s = start(t, 70, 8).play(box + "a日本語かな書き東<Esc>sd")
	s.wantStatus(" NORMAL ", `Deleted box "a日本語かな書き…"`)
}

func itoa(n int) string {
	return strings.TrimSpace(strings.Join([]string{string(rune('0' + n/10)), string(rune('0' + n%10))}, ""))
}

// nastyKeys draws two boxes joined by a connector, with labels that have
// quotes, backslashes, a line break, an accent typed after its letter,
// and characters two cells wide, and a text with more of the same.
const nastyKeys = "<Right*2><Down>b<Right*15><Down*4><Enter>say \"hi\"<Enter>C:\\temp\\new<Esc><Esc>" +
	"<Right*11><Up*4>b<Right*13><Down*4><Enter>cafe" + acute + " 日本語<Enter>🚀 " + coder + "<Esc>3<Esc>" +
	"<Left*24><Up*2>l<Right*11><gt><Enter>" +
	"<Down*6>b<Right*13><Down*3><Enter>한글 " + heart + " 🇯🇵<Esc>5<Esc>" +
	"<Left*32><Up*7>l<Down*5><Right*19><Tab><gt><Enter>" +
	"<Left*26><Down*4>t\"quoted\" \\ back\\slash e" + acute + " 日本 🚀<Esc>"

const nastyPicture = `

  ┌──────────────┐          ╭────────────╮
  │   say "hi"   │          │cafe` + acute + ` 日本語 │
  │ C:\temp\new  ├─────────►│   🚀 ` + coder + `    │
  │              │          │            │
  └──────┬───────┘          ╰────────────╯
         │
         │
         │
         │                  ┌┄┄┄┄┄┄┄┄┄┄┄┄┐
         └─────────────────►┆ 한글 ` + heart + ` 🇯🇵 ┆
                            ┆            ┆
                            └┄┄┄┄┄┄┄┄┄┄┄┄┘

  "quoted" \ back\slash e` + acute + ` 日本 🚀
`

const nastyFile = "minidraw 1\n" +
	"canvas 400x200\n" +
	"\n" +
	`box 1 at 2,1 size 16x5 label "say \"hi\"\nC:\\temp\\new"` + "\n" +
	`box 2 at 28,1 size 14x5 style rounded label "cafe` + acute + ` 日本語\n🚀 ` + coder + `"` + "\n" +
	`line 3 from 17,3 on box 1 to 28,3 on box 2 arrow` + "\n" +
	`box 4 at 28,9 size 14x4 style dashed label "한글 ` + heart + ` 🇯🇵"` + "\n" +
	`line 5 from 9,5 on box 1 via 9,10 to 28,10 on box 4 arrow` + "\n" +
	`text 6 at 2,14 "\"quoted\" \\ back\\slash e` + acute + ` 日本 🚀"` + "\n" +
	"end\n"

// A drawing with everything awkward in its labels is typed, saved, opened
// in another editor, and is there as it was: the same picture, and the
// same file, byte for byte, when it is saved again.
func TestNastyLabelsAreSavedAndOpened(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 70, 18).play(nastyKeys)
	s.wantCanvas(nastyPicture)
	s.play("wnasty.mdr<Enter>")
	s.wantStatus(" NORMAL  2,14  nasty.mdr │ Saved nasty.mdr: 6 shapes")
	if got := files.files["nasty.mdr"]; got != nastyFile {
		t.Fatalf("the file is:\n%s\nwant:\n%s", got, nastyFile)
	}
	before := s.canvas()

	again := startOnShelf(t, files, 70, 18).play("onasty.mdr<Enter>")
	again.wantFile("nasty.mdr", false)
	if got := again.canvas(); got != before {
		t.Errorf("opened, the canvas is:\n%s\nwas:\n%s", got, before)
	}
	again.play("W<C-u>copy.mdr<Enter>")
	if got := files.files["copy.mdr"]; got != nastyFile {
		t.Errorf("saved again the file is:\n%s\nwant:\n%s", got, nastyFile)
	}

	// The labels can still be edited, and the connector still follows.
	again.play("<Down><Right>e<BS*3><Esc>")
	if got := again.Editor.Doc().Box(1).Label; got != "say \"hi\"\nC:\\temp\\" {
		t.Errorf("the label after three characters are taken off: %q", got)
	}
	again.wantFile("copy.mdr", true)
}

// On a terminal that draws emoji differently from the way they are
// measured here, every cell that is not part of an emoji still shows what
// the editor drew, so borders and lines stay where they are, whatever keys
// are pressed.
func TestNastyLabelsOnATerminalThatMeasuresDifferently(t *testing.T) {
	ed := editor.New(diagram.New(400, 200), 70, 18)
	hl, err := app.NewHeadless(ed)
	if err != nil {
		t.Fatal(err)
	}
	hl.Term.PerCodePoint = true
	steps, err := input.ParseScript(nastyKeys + "<Up*12><Right*30>e<Left*3>x<BS><Esc>sm<Left*9><Down*2><Enter><Esc>")
	if err != nil {
		t.Fatal(err)
	}
	emoji := 0
	for n, st := range steps {
		if err := hl.Step(st); err != nil {
			t.Fatal(err)
		}
		want, got := hl.Editor.Frame(), hl.Term.Screen()
		for y := 0; y < want.H; y++ {
			for x := 0; x < want.W; x++ {
				w := want.At(x, y)
				of := w
				if w.Ch == 0 {
					of = want.At(x-1, y)
				}
				if !cells.Certain([]rune(of.Text())) {
					emoji++
					continue
				}
				if g := got.At(x, y); g != w {
					t.Fatalf("after step %d: cell %d,%d shows %q, the editor drew %q\nscreen:\n%s", n+1, x, y, g.Text(), w.Text(), got.Text())
				}
			}
		}
		if got.CursorX != want.CursorX || got.CursorY != want.CursorY {
			t.Fatalf("after step %d: cursor at %d,%d, the editor put it at %d,%d", n+1, got.CursorX, got.CursorY, want.CursorX, want.CursorY)
		}
	}
	if emoji == 0 {
		t.Error("no emoji was ever on the screen")
	}
	if len(hl.Term.Unhandled) > 0 {
		t.Errorf("the editor wrote %q, which the emulator does not know", hl.Term.Unhandled)
	}
}
