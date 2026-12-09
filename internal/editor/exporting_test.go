package editor_test

import (
	"strings"
	"testing"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
)

// nastyText is the drawing of nastyKeys exported as it looks on screen:
// the canvas without the blank row above it and the blank columns before
// it. nastyASCII is the same in ASCII.
var nastyText = strings.ReplaceAll(strings.TrimPrefix(nastyPicture, "\n\n"), "\n  ", "\n")[2:]

const nastyASCII = `+--------------+          +------------+
|   say "hi"   |          |cafe` + acute + ` 日本語 |
| C:\temp\new  +--------->|   🚀 ` + coder + `    |
|              |          |            |
+------+-------+          +------------+
       |
       |
       |
       |                  +------------+
       +----------------->| 한글 ` + heart + ` 🇯🇵 |
                          |            |
                          +------------+

"quoted" \ back\slash e` + acute + ` 日本 🚀
`

func TestExportTheDrawing(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 18).play(nastyKeys)

	// E asks which kind of text, then for a name.
	s.play("E")
	s.wantMode(editor.ExportAs)
	s.wantStatusLine(" EXPORT  2,14 │ Export the drawing as text:  t as on screen  a in ASCII (+ - |)  other keys cancel")
	s.play("t")
	s.wantMode(editor.ExportTo)
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to:")
	s.wantCursor(48, 17)
	s.play("out.txt<Enter>")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  2,14 │ Exported to out.txt: 6 shapes")
	if got := files.files["out.txt"]; got != nastyText {
		t.Errorf("exported as on screen:\n%s\nwant:\n%s", got, nastyText)
	}
	// It is the canvas as it shows, which starts a row down and two
	// columns in.
	rows := strings.Split(s.canvas(), "\n")
	for i, line := range strings.Split(strings.TrimSuffix(nastyText, "\n"), "\n") {
		if line != "" {
			line = "  " + line
		}
		if rows[i+1] != line {
			t.Errorf("row %d of the export is %q, and the screen shows %q", i, line, rows[i+1])
		}
	}
	// An export is not a save: the drawing still has no file, and its
	// changes are still to be saved.
	s.wantFile("", true)

	// In ASCII. The name starts as the one used last.
	s.play("Ea")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: out.txt")
	s.play("<C-u>ascii.txt<Enter>")
	s.wantStatus(" NORMAL  2,14 │ Exported to ascii.txt: 6 shapes, in ASCII")
	if got := files.files["ascii.txt"]; got != nastyASCII {
		t.Errorf("exported in ASCII:\n%s\nwant:\n%s", got, nastyASCII)
	}
	if got := files.files["out.txt"]; got != nastyText {
		t.Errorf("the first export changed:\n%s", got)
	}

	// Exported again after a change, to the same file: no question.
	s.play("<Up*12><Right>e<BS*3>old<Esc>Ea<Enter>")
	s.wantStatus(" NORMAL ", "Exported to ascii.txt: 6 shapes, in ASCII")
	if got, want := files.files["ascii.txt"], strings.Replace(nastyASCII, `C:\temp\new`, `C:\temp\old`, 1); got != want {
		t.Errorf("exported again:\n%s\nwant:\n%s", got, want)
	}
	if files.exports != 3 || files.writes != 0 {
		t.Errorf("%d exports and %d saves, want 3 and 0", files.exports, files.writes)
	}
}

func TestExportTheSelection(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 18).play(nastyKeys)
	// The first box, the second and the line between them.
	s.play("<Up*13>s<Right*30>a<Left*10><Down*2>a")
	if n := len(s.Editor.Selected()); n != 3 {
		t.Fatalf("%d shapes selected, want 3", n)
	}
	s.play("E")
	s.wantStatus(" EXPORT  22,3 │ Export the selection as text:  t as on screen  a in ASCII")
	s.play("a")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export selection to:")
	s.play("two.txt<Enter>")
	s.wantStatus(" NORMAL  22,3  3 selected │ Exported to two.txt: the selection, 3 of 6 shapes, in ASCII")
	// Only they are in it: the line down from the first box is not, so
	// its border has no join there.
	want := `+--------------+          +------------+
|   say "hi"   |          |cafe` + acute + ` 日本語 |
| C:\temp\new  +--------->|   🚀 ` + coder + `    |
|              |          |            |
+--------------+          +------------+
`
	if got := files.files["two.txt"]; got != want {
		t.Errorf("the selection exported:\n%s\nwant:\n%s", got, want)
	}
	if n := len(s.Editor.Selected()); n != 3 || s.Editor.Mode() != editor.Normal {
		t.Errorf("after the export %d shapes are selected in mode %v", n, s.Editor.Mode())
	}

	// One shape, as on screen.
	s.play("<Esc><Right*10>sEt<C-u>one.txt<Enter>")
	s.wantStatus(" NORMAL ", "Exported to one.txt: the selection, 1 of 6 shapes")
	want = `╭────────────╮
│cafe` + acute + ` 日本語 │
│   🚀 ` + coder + `    │
│            │
╰────────────╯
`
	if got := files.files["one.txt"]; got != want {
		t.Errorf("one box exported:\n%s\nwant:\n%s", got, want)
	}
}

// An export never replaces a file without asking, unless it is a file
// this drawing was exported to before, and never the drawing's own file.
func TestExportAsksBeforeReplacing(t *testing.T) {
	files := newShelf()
	files.files["notes.txt"] = "my notes\n"
	s := startOnShelf(t, files, 100, 18).play(flow + "wflow.mdr<Enter>")
	s.wantFile("flow.mdr", false)

	// The name offered is the drawing's, as a text file.
	s.play("Et")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: flow.txt")
	s.play("<C-u>notes.txt<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.wantStatus(" EXPORT  2,12  flow.mdr │ notes.txt is already there. Overwrite it?  y overwrite  other keys stay")
	s.play("n")
	s.wantStatus(" NORMAL  2,12  flow.mdr │ Not exported")
	if got := files.files["notes.txt"]; got != "my notes\n" {
		t.Errorf("the file that was not to be replaced holds %q", got)
	}
	s.play("Et<C-u>notes.txt<Enter>y")
	s.wantStatus(" NORMAL  2,12  flow.mdr │ Exported to notes.txt: 6 shapes")
	if got := files.files["notes.txt"]; !strings.HasPrefix(got, "╔══════════╗") {
		t.Errorf("after y the file holds:\n%s", got)
	}
	// From now on it is this drawing's export.
	s.play("Ea<Enter>")
	s.wantStatus(" NORMAL  2,12  flow.mdr │ Exported to notes.txt: 6 shapes, in ASCII")

	// Not over the drawing itself.
	s.play("Et<C-u>flow.mdr<Enter>")
	s.wantStatus(" NORMAL  2,12  flow.mdr │ Not exported: flow.mdr is the file of the drawing itself")
	if got := files.files["flow.mdr"]; got != flowFile {
		t.Errorf("the drawing's file holds:\n%s", got)
	}
	s.wantFile("flow.mdr", false)

	// A save after an export still asks about other files as before, and
	// a no there is about the save.
	s.play("W<C-u>notes.txt<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.wantStatus(" SAVE  2,12  flow.mdr │ notes.txt is already there. Overwrite it?")
	s.play("n")
	s.wantStatus(" NORMAL  2,12  flow.mdr │ Not saved")

	// A drawing kept in a file that ends in .txt is not offered its own
	// name to export to.
	s.play("W<C-u>plan.txt<Enter>Et")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: notes.txt")
	s.play("<Esc>")
	files.files["sketch.txt"] = flowFile
	s.play("osketch.txt<Enter>Et")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to:")
	s.play("<Esc>")

	// Another drawing opened: what the last one was exported to is not
	// this one's to replace.
	files.files["other.mdr"] = flowFile
	s.play("oother.mdr<Enter>Et")
	s.wantStatusLine(" EXPORT │ Enter export  Esc cancel │ Export to: other.txt")
	s.play("<C-u>notes.txt<Enter>")
	s.wantMode(editor.ConfirmOverwrite)
	s.play("<Esc>")
	s.wantMode(editor.Normal)
}

func TestExportThatDoesNotHappen(t *testing.T) {
	files := newShelf()
	s := startOnShelf(t, files, 100, 10)
	s.play("E")
	s.wantMode(editor.Normal)
	s.wantStatus(" NORMAL  0,0 │ Nothing to export: the drawing is empty")

	s.play("b<Right*5><Down*2><Enter>hi<Esc><Esc>")
	// Any key that is not a kind of text is a no, and so is Esc at the name.
	for _, keys := range []string{"E<Esc>", "Ex", "E<Enter>", "Et<Esc>", "Eaout.txt<C-c>", "Et<Enter><Esc>"} {
		s.play(keys)
		s.wantMode(editor.Normal)
		if len(files.files) != 0 {
			t.Fatalf("after %s there are files: %v", keys, files.files)
		}
	}
	if s.Done() {
		t.Fatal("the editor quit")
	}

	// The disk is full.
	files.full = true
	s.play("Etout.txt<Enter>")
	s.wantStatus(" NORMAL  5,2 │ Not exported: out.txt: no space left on device")
	if len(files.files) != 0 {
		t.Errorf("there are files: %v", files.files)
	}
	files.full = false
	s.play("Et<Enter>")
	s.wantMode(editor.ExportTo) // no name was kept from the export that failed
	s.play("out.txt<Enter>")
	if got, want := files.files["out.txt"], "┌────┐\n│ hi │\n└────┘\n"; got != want {
		t.Errorf("exported: %q, want %q", got, want)
	}
}

// The question and the name fit narrow screens the way the others do.
func TestExportOnANarrowScreen(t *testing.T) {
	s := startOn(t, diagram.New(40, 10), 80, 6).play("b<Right*5><Down*2><Enter>hi<Esc><Esc>E")
	for _, tt := range []struct {
		w    int
		want string
	}{
		{80, " EXPORT  5,2 │ Export the drawing as text:  t as on screen  a in ASCII"},
		{65, " EXPORT │ Export the drawing as text:  t as on screen  a in ASCII"},
		{60, " Export the drawing as text:  t as on screen  a in ASCII"},
		{54, " EXPORT │ Export the drawing:  t as on screen  a ASCII"},
		{45, " Export the drawing:  t as on screen  a ASCII"},
		{36, " EXPORT │ Export:  t text  a ASCII"},
		{26, " Export:  t text  a ASCII"},
		{21, " EXPORT │ Export? t a"},
		{12, " Export? t a"},
		{8, " Export?"},
	} {
		s.play("<Resize " + itoa(tt.w) + "x6>")
		s.wantStatusLine(tt.want)
	}
	s.play("<Resize 30x6>a")
	s.wantStatusLine(" EXPORT │ Export to:")
	s.play("a/long/name/for/a/file.txt")
	s.wantStatusLine(" a/long/name/for/a/file.txt")
	s.wantCursor(27, 5)
}
