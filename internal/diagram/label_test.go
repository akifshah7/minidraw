package diagram

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"minidraw/internal/cells"
)

// rowTexts returns the rows of a layout as text, joined with "|".
func rowTexts(label string, rows []LabelRow) string {
	rs := []rune(label)
	var out []string
	for _, r := range rows {
		out = append(out, string(rs[r.Start:r.End]))
	}
	return strings.Join(out, "|")
}

func TestWrap(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  string
	}{
		{"fits", "one two", 7, "one two"},
		{"nothing", "", 5, ""},
		{"breaks at the last space that fits", "one two three", 7, "one two|three"},
		{"a word that ends at the width stays", "one two three", 3, "one|two|thr|ee"},
		{"several spaces at the break all go", "one   two", 5, "one|two"},
		{"spaces inside a row stay", "a  b c", 4, "a  b|c"},
		{"word wider than the row is broken", "abcdefgh", 3, "abc|def|gh"},
		{"short word, then a long one", "a bcdefgh", 4, "a|bcde|fgh"},
		{"typed line breaks are kept", "ab\n\ncd", 5, "ab||cd"},
		{"new line at the end makes an empty row", "ab\n", 5, "ab|"},
		{"wrapped and typed breaks", "one two\nthree four five", 8, "one two|three|four|five"},
		{"spaces at the end are on no row", "ab cd   ", 5, "ab cd"},
		{"spaces past the width make no row", "abcde   ", 5, "abcde"},
		{"one column", "ab c", 1, "a|b|c"},
	}
	for _, tt := range tests {
		if got := rowTexts(tt.text, wrap([]rune(tt.text), tt.width)); got != tt.want {
			t.Errorf("%s: wrap(%q, %d) = %q, want %q", tt.name, tt.text, tt.width, got, tt.want)
		}
	}
}

// randomLabel returns a label of short words, spaces and line breaks.
func randomLabel(rng *rand.Rand) string {
	const letters = "abcdefg   \n"
	rs := make([]byte, rng.Intn(40))
	for i := range rs {
		rs[i] = letters[rng.Intn(len(letters))]
	}
	return string(rs)
}

// awkwardLabel returns a label that also has characters two cells wide and
// characters of several code points: accents typed after their letters,
// emoji joined into one, flags.
func awkwardLabel(rng *rand.Rand) string {
	parts := []string{
		"a", "b", "c", " ", " ", " ", "\n", "é", "e\u0301", "o\u0308\u0301", "日", "本", "語", "한",
		"🚀", "\u2764\ufe0f", "👩\u200d💻", "👍\U0001F3FD", "\U0001F1EF\U0001F1F5",
	}
	var sb strings.Builder
	for n := rng.Intn(24); n > 0; n-- {
		sb.WriteString(parts[rng.Intn(len(parts))])
	}
	return sb.String()
}

// someLabel is randomLabel half the time and awkwardLabel the rest.
func someLabel(rng *rand.Rand) string {
	if rng.Intn(2) == 0 {
		return randomLabel(rng)
	}
	return awkwardLabel(rng)
}

// Whatever the text and the width: no row is wider than the width, unless
// it is a single character that is, or ends in a space, no character is
// split between rows, the rows come in order, and what is on no row is
// nothing but the spaces and line breaks the text was broken at.
func TestWrapLosesNothing(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for i := 0; i < 10000; i++ {
		label, width := someLabel(rng), 1+rng.Intn(9)
		text := []rune(label)
		rows := wrap(text, width)
		if len(rows) != 0 && rows[0].Start != 0 && strings.TrimSpace(label[:rows[0].Start]) != "" {
			t.Fatalf("wrap(%q, %d): characters before the first row", label, width)
		}
		at := 0
		for n, r := range rows {
			if r.Start < at || r.End < r.Start || r.End > len(text) {
				t.Fatalf("wrap(%q, %d): row %d is [%d,%d) after %d", label, width, n, r.Start, r.End, at)
			}
			if w := cells.Width(text[r.Start:r.End]); w > width && cells.After(text, r.Start) != r.End {
				t.Fatalf("wrap(%q, %d): row %d is %d wide", label, width, n, w)
			}
			if cells.Snap(text, r.Start) != r.Start || cells.Snap(text, r.End) != r.End {
				t.Fatalf("wrap(%q, %d): row %d, [%d,%d), splits a character", label, width, n, r.Start, r.End)
			}
			if r.End > r.Start && text[r.End-1] == ' ' {
				t.Fatalf("wrap(%q, %d): row %d ends in a space", label, width, n)
			}
			if strings.ContainsRune(string(text[r.Start:r.End]), '\n') {
				t.Fatalf("wrap(%q, %d): row %d holds a line break", label, width, n)
			}
			if gap := string(text[at:r.Start]); strings.Trim(gap, " \n") != "" || strings.Count(gap, "\n") > 1 {
				t.Fatalf("wrap(%q, %d): %q is left out before row %d", label, width, gap, n)
			}
			at = r.End
		}
		if rest := string(text[at:]); strings.TrimSpace(rest) != "" {
			t.Fatalf("wrap(%q, %d): %q is left out at the end", label, width, rest)
		}
		if want := strings.Count(label, "\n") + 1; len(rows) < want {
			t.Fatalf("wrap(%q, %d): %d rows for %d typed lines", label, width, len(rows), want)
		}
	}
}

func TestLabelCut(t *testing.T) {
	tests := []struct {
		name  string
		w, h  int
		label string
		want  string // the picture
		cut   string
	}{
		{"all of it shows", 12, 4, "one two three four", `
┌──────────┐
│ one two  │
│three four│
└──────────┘
`, ""},
		{"rows that do not fit", 12, 3, "one two three four", `
┌──────────┐
│ one two… │
└──────────┘
`, "three four"},
		{"the mark takes the place of a character", 12, 3, "one two ab three four", `
┌──────────┐
│one two a…│
└──────────┘
`, "b three four"},
		{"typed lines that do not fit", 7, 4, "a\nb\nc\nd", `
┌─────┐
│  a  │
│  b… │
└─────┘
`, "c\nd"},
		{"one cell", 3, 3, "ab", `
┌─┐
│…│
└─┘
`, "ab"},
		{"no inside at all", 2, 3, "ab", `
┌┐
││
└┘
`, "ab"},
		{"no inside, no label", 2, 2, "", `
┌┐
└┘
`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var box *Box
			var cut string
			got := render(t, tt.w, tt.h, func(d *Document) {
				box = mustBox(t, d, 0, 0, tt.w, tt.h, tt.label)
				cut = d.LabelLayout(box).Cut()
			})
			if want := picture(tt.want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
			if cut != tt.cut {
				t.Errorf("Cut() = %q, want %q", cut, tt.cut)
			}
			if box.Label != tt.label {
				t.Errorf("layout changed the label to %q", box.Label)
			}
		})
	}
}

// A label with more rows than fit can be shown from any of its rows, with
// the cuts marked at both ends.
func TestLabelScrolled(t *testing.T) {
	b := &Box{Rect: Rect{0, 0, 9, 4}, Label: "one two three four five six"}
	// Rows: "one two", "three", "four", "five", "six".
	pictures := []string{
		"one two|three…",
		"…three|four…",
		"…four|five…",
		"…five|six",
		"…five|six", // past the end is the end
	}
	for top, want := range pictures {
		l := b.LabelLayout(0, top)
		var got []string
		for _, p := range l.Placed() {
			got = append(got, p.Text)
		}
		if g := strings.Join(got, "|"); g != want {
			t.Errorf("from row %d: %q, want %q", top, g, want)
		}
		if wantTop := min(top, 3); l.Top != wantTop || l.Shown != 2 || l.Height != 2 {
			t.Errorf("from row %d: Top %d, Shown %d, Height %d", top, l.Top, l.Shown, l.Height)
		}
	}

	// The mark goes beside the text and does not move it.
	l := b.LabelLayout(0, 1)
	if got, want := l.Placed()[0].At, (Point{1, 1}); got != want {
		t.Errorf("first row placed at %v, want %v", got, want)
	}
	if got, want := l.Cell(8), (Point{2, 1}); got != want { // the t of three
		t.Errorf("Cell(8) = %v, want %v", got, want)
	}
	// A row that is not showing has its characters on the nearest row that is.
	if got, want := l.Cell(0), (Point{1, 1}); got != want {
		t.Errorf("Cell(0) = %v, want %v", got, want)
	}
	if got := l.RowOf(13); got != 1 { // the space after three
		t.Errorf("RowOf(13) = %d, want 1", got)
	}
	if got := l.RowOf(14); got != 2 {
		t.Errorf("RowOf(14) = %d, want 2", got)
	}

	// A full row gives up its first cell to the mark.
	full := &Box{Rect: Rect{0, 0, 5, 3}, Label: "abc def"}
	if got := full.LabelLayout(0, 1).Placed(); len(got) != 1 || got[0] != (PlacedText{Point{1, 1}, "…ef"}) {
		t.Errorf("full row scrolled: %v", got)
	}
}

// Whatever the label, the box and the row it is shown from: nothing is drawn
// outside the inside of the box, every character has a cell in there, and
// what shows together with what Cut reports is the whole label.
func TestLabelStaysInsideItsBox(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	squeeze := func(s string) string { return strings.Join(strings.Fields(s), "") }
	for i := 0; i < 10000; i++ {
		b := &Box{Rect: Rect{X: rng.Intn(4), Y: rng.Intn(4), W: 2 + rng.Intn(9), H: 2 + rng.Intn(6)}, Label: someLabel(rng)}
		titleRows, top := max(rng.Intn(6)-2, 0), max(rng.Intn(8)-3, 0)
		in := b.Interior()
		l := b.LabelLayout(titleRows, top)
		what := func() string {
			return fmt.Sprintf("label %q inside %+v", b.Label, in)
		}

		placed := l.Placed()
		if len(placed) > max(in.H, 0) || (titleRows > 0 && len(placed) > titleRows) {
			t.Fatalf("%s, title rows %d: %d rows drawn", what(), titleRows, len(placed))
		}
		for n, p := range placed {
			w := cells.StringWidth(p.Text)
			if w > 0 && !in.ContainsRect(Rect{X: p.At.X, Y: p.At.Y, W: w, H: 1}) {
				t.Fatalf("%s, from row %d: %q drawn at %v", what(), top, p.Text, p.At)
			}
			if n > 0 && p.At.Y != placed[n-1].At.Y+1 {
				t.Fatalf("%s: rows drawn at %v and %v", what(), placed[n-1].At, p.At)
			}
		}
		if in.Empty() {
			if l.Cut() != b.Label {
				t.Fatalf("%s: Cut() = %q, want all of it", what(), l.Cut())
			}
			continue
		}
		for pos := 0; pos <= len([]rune(b.Label)); pos++ {
			if c := l.Cell(pos); !in.Contains(c) {
				t.Fatalf("%s, from row %d: Cell(%d) = %v", what(), top, pos, c)
			}
		}

		if top != 0 {
			continue
		}
		var shown strings.Builder
		for n, p := range placed {
			text := p.Text
			if marked := strings.HasSuffix(text, "…"); marked != (n == len(placed)-1 && l.Cut() != "") {
				t.Fatalf("%s: row %q, with %q cut", what(), text, l.Cut())
			}
			shown.WriteString(strings.TrimSuffix(text, "…"))
		}
		if got := squeeze(shown.String()) + squeeze(l.Cut()); got != squeeze(b.Label) {
			t.Fatalf("%s: shows %q and cuts %q", what(), shown.String(), l.Cut())
		}
	}
}

func TestTitleRows(t *testing.T) {
	d := New(40, 20)
	outer := mustBox(t, d, 0, 0, 30, 12, "")
	if got := d.LabelLayout(outer).Height; got != 10 {
		t.Errorf("box with nothing inside has %d rows for its label, want 10", got)
	}
	if got := TitleRows(outer, d.Boxes()); got != 0 {
		t.Errorf("TitleRows with nothing inside = %d, want 0", got)
	}
	low := mustBox(t, d, 2, 6, 6, 3, "")
	if got := TitleRows(outer, d.Boxes()); got != 5 {
		t.Errorf("TitleRows above a box five rows down = %d, want 5", got)
	}
	mustBox(t, d, 12, 3, 6, 3, "")
	if got := TitleRows(outer, d.Boxes()); got != 2 {
		t.Errorf("TitleRows above the higher of two boxes = %d, want 2", got)
	}
	mustBox(t, d, 20, 1, 6, 3, "")
	if got := TitleRows(outer, d.Boxes()); got != 1 {
		t.Errorf("TitleRows with a box right under the edge = %d, want 1", got)
	}
	if got := TitleRows(low, d.Boxes()); got != 0 {
		t.Errorf("TitleRows of a box inside = %d, want 0", got)
	}
	// A box that only overlaps takes no rows.
	mustBox(t, d, 25, 0, 10, 3, "")
	if got := TitleRows(outer, d.Boxes()); got != 1 {
		t.Errorf("TitleRows = %d after an overlapping box, want 1", got)
	}
}
