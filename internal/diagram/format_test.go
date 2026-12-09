package diagram

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// sample is a drawing with one of everything a file has to keep: boxes of
// several styles, labels with line breaks and with characters that need a
// backslash, a container, connectors attached from outside and from inside,
// arrow heads at either end, a line with free ends, text of several lines,
// and a gap in the IDs where a shape was deleted.
func sample(t *testing.T) *Document {
	t.Helper()
	d := New(60, 20)
	api := mustBox(t, d, 2, 1, 14, 5, "api\nserver")
	api.Style = Double
	db := mustBox(t, d, 30, 2, 12, 5, `the "db" \ store`)
	db.Style = Rounded
	gone := mustBox(t, d, 50, 10, 4, 3, "")
	conn := mustLine(t, d, Point{15, 3}, Point{22, 3}, Point{22, 4}, Point{30, 4})
	conn.Ends[1].Arrow = true
	mustLine(t, d, Point{30, 5}, Point{41, 5}) // a divider
	free := mustLine(t, d, Point{4, 12}, Point{4, 15}, Point{20, 15})
	free.Ends[0].Arrow, free.Ends[1].Arrow = true, true
	mustText(t, d, 24, 12, "notes:\n  é ► done")
	mustBox(t, d, 1, 0, 45, 9, "vpc").Style = Dashed
	d.Remove(gone.ID())
	back := mustLine(t, d, Point{36, 6}, Point{36, 10}, Point{9, 10}, Point{9, 5})
	back.Ends[0].Arrow = true
	mustBox(t, d, 50, 1, 6, 3, "").Style = Heavy
	if n := d.AttachLines(); n != 6 {
		t.Fatalf("AttachLines attached %d ends, want 6:\n%s", n, draw(d))
	}
	return d
}

const sampleFile = `minidraw 1
canvas 60x20

box 1 at 2,1 size 14x5 style double label "api\nserver"
box 2 at 30,2 size 12x5 style rounded label "the \"db\" \\ store"
line 4 from 15,3 on box 1 via 22,3 22,4 to 30,4 on box 2 arrow
line 5 from 30,5 on box 2 to 41,5 on box 2
line 6 from 4,12 arrow via 4,15 to 20,15 arrow
text 7 at 24,12 "notes:\n  é ► done"
box 8 at 1,0 size 45x9 style dashed label "vpc"
line 9 from 36,6 on box 2 arrow via 36,10 9,10 to 9,5 on box 1
box 10 at 50,1 size 6x3 style heavy
end
`

func TestEncode(t *testing.T) {
	if got := string(sample(t).Encode()); got != sampleFile {
		t.Errorf("Encode:\n%s\nwant:\n%s", got, sampleFile)
	}
	if got, want := string(New(400, 200).Encode()), "minidraw 1\ncanvas 400x200\n\nend\n"; got != want {
		t.Errorf("an empty drawing is %q, want %q", got, want)
	}
}

// same reports how two drawings differ, or nil if they are the same in
// everything a file keeps: the canvas, the shapes with their IDs and their
// order, and what the line ends are attached to.
func same(got, want *Document) error {
	if got.Bounds() != want.Bounds() {
		return fmt.Errorf("canvas %+v, want %+v", got.Bounds(), want.Bounds())
	}
	if got.grid != want.grid {
		return fmt.Errorf("grid %+v, want %+v", got.grid, want.grid)
	}
	for _, a := range []Axis{Across, Down} {
		if !slices.Equal(got.guides[a], want.guides[a]) {
			return fmt.Errorf("guides %v, want %v", got.guides, want.guides)
		}
	}
	if len(got.shapes) != len(want.shapes) {
		return fmt.Errorf("%d shapes, want %d", len(got.shapes), len(want.shapes))
	}
	for i := range want.shapes {
		if !reflect.DeepEqual(got.shapes[i], want.shapes[i]) {
			return fmt.Errorf("shape %d is %+v, want %+v", i, got.shapes[i], want.shapes[i])
		}
	}
	return nil
}

// checkSaved reports what is wrong with d as a file: it must read back as
// the same drawing, and as the same text when that is saved again.
func checkSaved(d *Document) error {
	file := d.Encode()
	back, err := Decode(file)
	if err != nil {
		return fmt.Errorf("the file does not read back: %v\n%s", err, file)
	}
	if err := same(back, d); err != nil {
		return fmt.Errorf("read back: %v\n%s", err, file)
	}
	if again := back.Encode(); !bytes.Equal(again, file) {
		return fmt.Errorf("saved again:\n%s\nwas:\n%s", again, file)
	}
	return nil
}

func TestDecodeGivesTheDrawingBack(t *testing.T) {
	d := sample(t)
	back, err := Decode([]byte(sampleFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := same(back, d); err != nil {
		t.Error(err)
	}
	if got, want := draw(back), draw(d); got != want {
		t.Errorf("read back it is drawn:\n%s\nwant:\n%s", got, want)
	}
	if err := checkSaved(d); err != nil {
		t.Error(err)
	}
	if err := checkSaved(New(1, 1)); err != nil {
		t.Errorf("an empty drawing: %v", err)
	}

	// The attachments are real: a box moved after reading takes its lines
	// along exactly as it does in the drawing that was saved.
	for _, doc := range []*Document{d, back} {
		g := doc.Drag([]Shape{doc.Box(2)})
		if dx, dy := g.Move(6, 7); dx != 6 || dy != 7 {
			t.Fatalf("moved %d,%d, want 6,7", dx, dy)
		}
		if err := checkAttached(doc); err != nil {
			t.Fatal(err)
		}
	}
	if err := same(back, d); err != nil {
		t.Errorf("after moving the db box in both: %v", err)
	}
	if api, db := back.Box(1), back.Box(2); db.Rect.Y != 9 || back.shapes[2].(*Line).Ends[0].Attach.Cell(api) != (Point{15, 3}) {
		t.Errorf("the connector did not follow its box:\n%s", draw(back))
	}

	// A new shape gets a number no shape of the file has.
	b, err := back.AddBox(Rect{50, 12, 4, 3})
	if err != nil || b.ID() != 11 {
		t.Errorf("the next shape is %v, %v; want ID 11", b, err)
	}
}

// What a person may do to a file in an editor without changing what it
// says is read all the same.
func TestDecodeAllowsForEditors(t *testing.T) {
	want := sample(t)
	for name, file := range map[string]string{
		"Windows line ends":       strings.ReplaceAll(sampleFile, "\n", "\r\n"),
		"a byte order mark":       "\ufeff" + sampleFile,
		"no new line at the end":  strings.TrimSuffix(sampleFile, "\n"),
		"blank lines":             "\n" + strings.ReplaceAll(sampleFile, "\n", "\n\n") + "\n\n",
		"spaces at the line ends": strings.ReplaceAll(sampleFile, "\n", "  \t\n"),
		"more than one space":     strings.ReplaceAll(sampleFile, " at ", "   at\t"),
	} {
		got, err := Decode([]byte(file))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if err := same(got, want); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	// A line may come before the box it is on, since the order of the
	// lines is the order the shapes are drawn in.
	file := "minidraw 1\ncanvas 30x10\nline 7 from 9,2 on box 3 to 14,2 arrow\nbox 3 at 2,1 size 8x3\nend\n"
	d, err := Decode([]byte(file))
	if err != nil {
		t.Fatal(err)
	}
	if a := d.shapes[0].(*Line).Ends[0].Attach; a != (Attach{Box: 3, Side: East, Offset: 1}) {
		t.Errorf("the line is attached as %+v, want the east side of box 3, one cell down", a)
	}
	if got := string(d.Encode()); got != strings.Replace(file, "\nline", "\n\nline", 1) {
		t.Errorf("saved again:\n%s", got)
	}
}

// Where an end is attached follows from where it is: on which side, and
// whether it comes at the side from outside the box or from inside.
func TestDecodeWorksOutTheSide(t *testing.T) {
	for _, tt := range []struct {
		line string
		want Attach
	}{
		{"from 10,6 on box 1 to 10,9", Attach{Box: 1, Side: South, Offset: 6}},
		{"from 10,2 on box 1 to 10,0", Attach{Box: 1, Side: North, Offset: 6}},
		{"from 4,4 on box 1 to 0,4", Attach{Box: 1, Side: West, Offset: 2}},
		{"from 13,4 on box 1 to 20,4", Attach{Box: 1, Side: East, Offset: 2}},
		{"from 13,2 on box 1 to 20,2", Attach{Box: 1, Side: East, Offset: 0}}, // a corner
		{"from 4,6 on box 1 to 4,9", Attach{Box: 1, Side: South, Offset: 0}},
		// From inside: a divider, and a line down from the top edge.
		{"from 4,4 on box 1 to 13,4 on box 1", Attach{Box: 1, Side: West, Inside: true, Offset: 2}},
		{"from 8,2 on box 1 to 8,4", Attach{Box: 1, Side: North, Inside: true, Offset: 4}},
	} {
		file := "minidraw 1\ncanvas 30x10\nbox 1 at 4,2 size 10x5\nline 2 " + tt.line + "\nend\n"
		d, err := Decode([]byte(file))
		if err != nil {
			t.Errorf("%s: %v", tt.line, err)
			continue
		}
		if got := d.shapes[1].(*Line).Ends[0].Attach; got != tt.want {
			t.Errorf("%s: attached as %+v, want %+v", tt.line, got, tt.want)
		}
		if err := checkAttached(d); err != nil {
			t.Errorf("%s: %v", tt.line, err)
		}
	}
}

func TestDecodeSaysWhatIsWrong(t *testing.T) {
	const head = "minidraw 1\ncanvas 30x10\n"
	box := head + "box 1 at 4,2 size 10x5\n"
	tests := []struct {
		name, file string
		line       int
		mention    string
	}{
		{"nothing", "", 0, "the file is empty"},
		{"blank lines only", "\n  \n\n", 0, "the file is empty"},
		{"some other text", "# Notes\n\nbox 1\nend\n", 1, "not a minidraw drawing"},
		{"a binary file", "\x7fELF\x02\x01\x01\x00\n\xff\xfe\n", 1, "not a minidraw drawing"},
		{"no format number", "minidraw one\ncanvas 30x10\nend\n", 1, `"one" is not a format number`},
		{"a newer format", "minidraw 4\ncanvas 30x10\nshiny new thing\nend\n", 1, "format 4, written by a newer minidraw; this one reads up to format 3"},

		{"only the first line", "minidraw 1\n", 1, "not written out in full"},
		{"cut after the canvas", head, 2, "not written out in full"},
		{"cut between shapes", box, 3, "not written out in full"},
		{"cut inside a shape", box + "box 2 at 4,", 4, "not written out in full"},
		{"cut inside a label", box + `box 2 at 14,2 size 10x5 label "or`, 4, "not written out in full"},
		{"cut inside the last line", box + "en", 4, "not written out in full"},
		{"more after the end", box + "end\nbox 2 at 14,2 size 10x5\nend\n", 4, `"end" is not the last line: there is more on line 5`},

		{"no canvas", "minidraw 1\nend\n", 2, "expected the canvas size"},
		{"a shape before the canvas", "minidraw 1\nbox 1 at 4,2 size 10x5\nend\n", 2, `expected "canvas", found "box"`},
		{"a canvas with no size", "minidraw 1\ncanvas\nend\n", 2, "expected the canvas size as WIDTHxHEIGHT, found the end of the line"},
		{"a canvas of no width", "minidraw 1\ncanvas 0x10\nend\n", 2, `found "0x10"`},
		{"a huge canvas", "minidraw 1\ncanvas 10001x10\nend\n", 2, "larger than 10000x10000"},
		{"an absurd number", "minidraw 1\ncanvas 99999999999999999999x10\nend\n", 2, "expected the canvas size"},
		{"more on the canvas line", "minidraw 1\ncanvas 30x10 big\nend\n", 2, `expected the end of the line, found "big"`},

		{"an unknown kind", head + "circle 1 at 4,2\nend\n", 3, `expected "box", "line", "text", "group", "grid", "ruler" or "guide", found "circle"`},
		{"a comment", head + "# my drawing\nend\n", 3, `found "#"`},
		{"no number", head + "box at 4,2 size 10x5\nend\n", 3, `expected the number of the box, found "at"`},
		{"the number 0", head + "box 0 at 4,2 size 10x5\nend\n", 3, "cannot have the number 0"},
		{"a negative number", head + "box -1 at 4,2 size 10x5\nend\n", 3, `found "-1"`},
		{"a number used twice", box + "text 1 at 2,8 \"hi\"\nend\n", 4, "the number 1 is already used on line 3"},

		{"a box with no position", head + "box 1 size 10x5\nend\n", 3, `expected "at", found "size"`},
		{"a position with one number", head + "box 1 at 4 size 10x5\nend\n", 3, `expected the position of the box as COLUMN,ROW, found "4"`},
		{"a negative position", head + "box 1 at -4,2 size 10x5\nend\n", 3, `found "-4,2"`},
		{"a box with no size", head + "box 1 at 4,2\nend\n", 3, `expected "size", found the end of the line`},
		{"a box one cell wide", head + "box 1 at 4,2 size 1x5\nend\n", 3, "box 1 is 1x5: a box is at least 2x2"},
		{"a box off the canvas", head + "box 1 at 24,2 size 10x5\nend\n", 3, "box 1 reaches 33,6, which is off the canvas of 30x10"},
		{"an unknown style", head + "box 1 at 4,2 size 10x5 style wavy\nend\n", 3, `"wavy" is not a style (they are single, double, rounded, heavy, dashed)`},
		{"a label without quotes", head + "box 1 at 4,2 size 10x5 label api\nend\n", 3, `expected the label between " and ", found "api"`},
		{"a label that is not closed", head + "box 1 at 4,2 size 10x5 label \"api\nend\n", 3, `the text that starts with "api has no closing "`},
		{"a label ending in a backslash", head + "box 1 at 4,2 size 10x5 label \"api\\\nend\n", 3, `has no closing "`},
		{"an unknown backslash", head + "box 1 at 4,2 size 10x5 label \"a\\tb\"\nend\n", 3, `\t means nothing here`},
		{"a tab in a label", head + "box 1 at 4,2 size 10x5 label \"a\tb\"\nend\n", 3, `box 1: in its label, character '\t' cannot be shown`},
		{"an accent with no letter", head + "box 1 at 4,2 size 10x5 label \"\u0301a\"\nend\n", 3, "box 1: in its label, character U+0301 has nothing before it to go on"},
		{"an accent after a line break", head + "text 1 at 4,2 \"a\\n\u0301\"\nend\n", 3, "has nothing before it to go on"},
		{"an invisible character", head + "text 1 at 4,2 \"a\u200bb\"\nend\n", 3, `character '\u200b' cannot be shown`},
		{"a wide text that leaves the canvas", "minidraw 1\ncanvas 10x5\ntext 1 at 6,2 \"漢字漢\"\nend\n", 3, "off the canvas"},
		{"text after a label", head + "box 1 at 4,2 size 10x5 label \"a\"\"b\"\nend\n", 3, `expected a space after the closing "`},
		{"the parts out of order", head + "box 1 at 4,2 size 10x5 label \"a\" style double\nend\n", 3, `expected the end of the line, found "style"`},
		{"bytes that are not text", head + "box 1 at 4,2 size 10x5 label \"a\xffb\"\nend\n", 3, "not valid UTF-8"},

		{"a line with one point", head + "line 1 from 4,2\nend\n", 3, `expected "to", found the end of the line`},
		{"a line with no start", head + "line 1 to 4,2\nend\n", 3, `expected "from", found "to"`},
		{"a slanted line", head + "line 1 from 4,2 to 8,5\nend\n", 3, "line 1 goes from 4,2 to 8,5, which is neither straight across nor straight down"},
		{"a slanted part", head + "line 1 from 4,2 via 8,2 9,5 to 9,7\nend\n", 3, "from 8,2 to 9,5"},
		{"a line of no length", head + "line 1 from 4,2 to 4,2\nend\n", 3, "line 1 has 4,2 twice in a row"},
		{"a line off the canvas", head + "line 1 from 4,2 to 30,2\nend\n", 3, "line 1 is at 30,2, which is off the canvas of 30x10"},
		{"via with no corner", head + "line 1 from 4,2 via to 8,2\nend\n", 3, `expected a corner of the line as COLUMN,ROW, found "to"`},
		{"an unknown word on a line", head + "line 1 from 4,2 to 8,2 dotted\nend\n", 3, `expected the end of the line, found "dotted"`},

		{"on a box that is not there", head + "line 1 from 4,2 on box 9 to 8,2\nend\n", 3, "the start of line 1 is on box 9, and the file has no shape with that number"},
		{"on a text", head + "text 9 at 0,2 \"note\"\nline 1 from 4,2 to 8,2 on box 9\nend\n", 4, "the end of line 1 is on box 9, but 9 is a text (line 3)"},
		{"on itself", head + "line 1 from 4,2 on box 1 to 8,2\nend\n", 3, "but 1 is a line"},
		{"on nothing", head + "line 1 from 4,2 on to 8,2\nend\n", 3, `expected "box", found "to"`},
		{"short of its box", box + "line 2 from 15,4 on box 1 to 20,4\nend\n", 4, "the start of line 2 is at 15,4, which is not on the border of box 1 (at 4,2, size 10x5)"},
		{"inside its box", box + "line 2 from 20,4 to 8,4 on box 1\nend\n", 4, "the end of line 2 is at 8,4, which is not on the border of box 1"},
		{"along the border", box + "line 2 from 13,4 on box 1 to 13,9\nend\n", 4, "the start of line 2 runs along the border of box 1 at 13,4 and does not meet it"},

		{"a text with no words", head + "text 1 at 4,2\nend\n", 3, `expected what the text says between " and ", found the end of the line`},
		{"an empty text", head + "text 1 at 4,2 \" \\n \"\nend\n", 3, "text 1 says nothing"},
		{"a text off the canvas", head + "text 1 at 27,2 \"note\"\nend\n", 3, "text 1 reaches 30,2, which is off the canvas of 30x10"},
		{"a text off the bottom", head + "text 1 at 2,9 \"a\\nb\"\nend\n", 3, "text 1 reaches 2,10, which is off the canvas"},
	}
	for _, tt := range tests {
		d, err := Decode([]byte(tt.file))
		var fe *FormatError
		switch {
		case err == nil:
			t.Errorf("%s: read as a drawing with %d shapes, want an error", tt.name, len(d.shapes))
		case d != nil:
			t.Errorf("%s: a drawing came with the error %v", tt.name, err)
		case !errors.As(err, &fe):
			t.Errorf("%s: %v is not a FormatError", tt.name, err)
		case fe.Line != tt.line || !strings.Contains(fe.Msg, tt.mention):
			t.Errorf("%s: %q on line %d; want line %d and a mention of %q", tt.name, fe.Msg, fe.Line, tt.line, tt.mention)
		case tt.line > 0 && !strings.HasPrefix(err.Error(), fmt.Sprintf("line %d: ", tt.line)):
			t.Errorf("%s: the error reads %q, want it to start with its line", tt.name, err)
		}
	}
}

// A file that stops anywhere short of its end, as one does that was being
// written when the machine went down, is never opened as a smaller drawing.
func TestDecodeRefusesEveryCutFile(t *testing.T) {
	for _, file := range []string{sampleFile, groupedFile} {
		whole := []byte(file)
		for n := 0; n < len(whole)-1; n++ {
			d, err := Decode(whole[:n])
			if err == nil {
				t.Fatalf("the first %d bytes were read as a drawing with %d shapes:\n%s", n, len(d.shapes), whole[:n])
			}
			if n >= len("minidraw 1") && !strings.Contains(err.Error(), "not written out in full") {
				t.Errorf("the first %d bytes: %v; want it to say that the file is not whole", n, err)
			}
		}
	}
}

// Damage of other kinds is refused or read as some valid drawing, and never
// crashes: bytes changed, dropped, doubled, and lines dropped or swapped.
// Half the files have characters of several bytes in their labels, which
// the damage cuts in two, takes the first code point from, or puts a mark
// in front of.
func TestDecodeSurvivesDamage(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	junk := []byte("\x00\xff\"\\\n ,x0123456789-abox line text end on via to arrow group of locked grid ruler guide column row off\t\r\xcc\x81\xe2\x80\x8d")
	read := 0
	for round := 0; round < 30000; round++ {
		file := []byte([]string{sampleFile, nastyFile, groupedFile, gridFile}[round%4])
		for n := 1 + rng.Intn(3); n > 0; n-- {
			i := rng.Intn(len(file))
			switch rng.Intn(5) {
			case 0:
				file[i] = junk[rng.Intn(len(junk))]
			case 1:
				file = append(file[:i:i], file[i+1:]...)
			case 2:
				file = append(file[:i:i], append([]byte{junk[rng.Intn(len(junk))]}, file[i:]...)...)
			case 3:
				lines := bytes.Split(file, []byte("\n"))
				j := rng.Intn(len(lines))
				file = bytes.Join(append(lines[:j:j], lines[j+1:]...), []byte("\n"))
			case 4:
				lines := bytes.Split(file, []byte("\n"))
				j, k := rng.Intn(len(lines)), rng.Intn(len(lines))
				lines[j], lines[k] = lines[k], lines[j]
				file = bytes.Join(lines, []byte("\n"))
			}
		}
		d, err := Decode(file)
		if err != nil {
			var fe *FormatError
			if !errors.As(err, &fe) || fe.Msg == "" {
				t.Fatalf("round %d: error %v (%T) for\n%s", round, err, err, file)
			}
			continue
		}
		read++
		for _, s := range d.shapes {
			if err := d.check(s); err != nil || s.ID() < 1 || s.ID() > d.lastID {
				t.Fatalf("round %d: shape %+v of a file that was read: %v\n%s", round, s, err, file)
			}
		}
		if err := checkAttached(d); err != nil {
			t.Fatalf("round %d: %v\n%s", round, err, file)
		}
		if err := checkGroups(d); err != nil {
			t.Fatalf("round %d: %v\n%s", round, err, file)
		}
		if g := d.Grid(); g.X < 1 || g.X > MaxSpacing || g.Y < 1 || g.Y > MaxSpacing {
			t.Fatalf("round %d: a grid of %+v was read\n%s", round, g, file)
		}
		for _, a := range []Axis{Across, Down} {
			at := d.Guides(a)
			if !slices.IsSorted(at) || len(slices.Compact(slices.Clone(at))) != len(at) || (len(at) > 0 && (at[0] < 0 || at[len(at)-1] >= d.size(a))) {
				t.Fatalf("round %d: guides %v were read, which are not in order, each once and on the canvas\n%s", round, at, file)
			}
		}
		if err := checkSaved(d); err != nil {
			t.Fatalf("round %d: %v\nfrom:\n%s", round, err, file)
		}
		NewRaster(d.Bounds()).DrawAll(d)
		layOut(d)
	}
	if read < 150 || read > 28500 {
		t.Errorf("%d of 30000 damaged files were read, so one of the two outcomes was hardly tried", read)
	}
}

// layOut does what an editor does with a drawing it has read: draws the
// part of it a screen shows, and lays out every label as it is while it is
// typed into, from each of its rows. It is for what would crash.
func layOut(d *Document) {
	b := d.Bounds()
	NewRaster(Rect{X: 1, Y: 0, W: min(b.W, 120), H: min(b.H, 40)}).DrawAll(d)
	for _, box := range d.Boxes() {
		for top := 0; top < 4; top++ {
			l := box.LabelLayout(top%2, top)
			l.Placed()
			l.Cut()
			for pos := 0; pos <= len([]rune(box.Label)) && pos < 200; pos++ {
				l.Cell(pos)
			}
		}
	}
}

// FuzzDecode looks for a file that crashes Decode, or that it reads as a
// drawing which is not valid, does not save and read back the same, or
// cannot be drawn.
func FuzzDecode(f *testing.F) {
	f.Add([]byte(sampleFile))
	f.Add([]byte(nastyFile))
	f.Add([]byte(groupedFile))
	f.Add([]byte("minidraw 1\ncanvas 30x10\nbox 1 at 4,2 size 10x5\nline 2 from 4,4 on box 1 to 13,4 on box 1\nend\n"))
	f.Add([]byte("minidraw 1\ncanvas 1x1\nend"))
	f.Fuzz(func(t *testing.T, file []byte) {
		d, err := Decode(file)
		if err != nil {
			var fe *FormatError
			if d != nil || !errors.As(err, &fe) {
				t.Fatalf("%v (%T) with drawing %v", err, err, d)
			}
			return
		}
		for _, s := range d.shapes {
			if err := d.check(s); err != nil {
				t.Fatalf("shape %+v: %v", s, err)
			}
		}
		if err := checkAttached(d); err != nil {
			t.Fatal(err)
		}
		if err := checkGroups(d); err != nil {
			t.Fatal(err)
		}
		if err := checkSaved(d); err != nil {
			t.Fatal(err)
		}
		layOut(d)
	})
}
