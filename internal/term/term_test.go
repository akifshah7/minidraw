package term

import (
	"bytes"
	"strings"
	"testing"
)

func TestScreenText(t *testing.T) {
	s := NewScreen(4, 3)
	s.Set(0, 0, 'a', 0)
	s.Set(3, 0, 'b', Bold)
	s.Set(1, 2, '│', 0)
	s.Set(4, 0, 'x', 0) // off the screen
	s.Set(0, 3, 'x', 0)
	s.Set(-1, 0, 'x', 0)
	if got, want := s.Text(), "a  b\n\n │\n"; got != want {
		t.Errorf("Text() = %q, want %q", got, want)
	}
	if got := s.At(3, 0); got != (Cell{Ch: 'b', Style: Bold}) {
		t.Errorf("At(3,0) = %+v", got)
	}
	if got := s.At(9, 9); got != (Cell{Ch: ' '}) {
		t.Errorf("At off the screen = %+v, want a blank", got)
	}
	if got := NewScreen(-1, 5); got.W != 0 || len(got.Cells) != 0 {
		t.Errorf("NewScreen(-1, 5) = %dx%d with %d cells", got.W, got.H, len(got.Cells))
	}
}

// The painter's bookkeeping against the terminal emulator is tested in
// package vt; these check what it chooses to write.
func TestPaintWritesOnlyWhatChanged(t *testing.T) {
	var out bytes.Buffer
	p := NewPainter(&out)

	s := NewScreen(10, 3)
	for x, r := range "hello" {
		s.Set(x, 0, r, 0)
	}
	if err := p.Paint(s); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "\x1b[2J") || !strings.Contains(got, "hello") {
		t.Errorf("first paint = %q, want a clear and the text", got)
	}

	out.Reset()
	next := NewScreen(10, 3)
	copy(next.Cells, s.Cells)
	next.Set(7, 1, 'x', Reverse)
	next.CursorX, next.CursorY, next.CursorShown = 2, 1, true
	if err := p.Paint(next); err != nil {
		t.Fatal(err)
	}
	want := "\x1b[?25l" + "\x1b[2;8H" + "\x1b[0;7m" + "x" + "\x1b[0m" + "\x1b[2;3H" + "\x1b[?25h"
	if got := out.String(); got != want {
		t.Errorf("second paint = %q, want only the changed cell: %q", got, want)
	}

	out.Reset()
	resized := NewScreen(8, 2)
	if err := p.Paint(resized); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "\x1b[2J") {
		t.Errorf("paint at a new size = %q, want the screen cleared first", got)
	}
}

// What the terminal shows after it changed size is not known, whatever size
// it has now: the same screen is then written in full again.
func TestPaintWritesEverythingAfterForget(t *testing.T) {
	var out bytes.Buffer
	p := NewPainter(&out)
	s := NewScreen(10, 3)
	for x, r := range "hello" {
		s.Set(x, 0, r, 0)
	}
	if err := p.Paint(s); err != nil {
		t.Fatal(err)
	}
	first := out.String()

	out.Reset()
	if err := p.Paint(s); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Contains(got, "hello") || strings.Contains(got, "\x1b[2J") {
		t.Errorf("paint of the same screen = %q, want nothing written again", got)
	}

	out.Reset()
	p.Forget()
	if err := p.Paint(s); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != first {
		t.Errorf("paint after Forget = %q, want all of it as at first: %q", got, first)
	}
}

// A character of two cells is in the left one, and the right one is empty.
// Half of one is never left behind, and none is put where it would stick
// out of the screen.
func TestScreenWideCharacters(t *testing.T) {
	const accent = "e\u0301"
	s := NewScreen(8, 2)
	if end := s.Put(1, 0, "a日"+accent+"b", Bold); end != 6 {
		t.Errorf("Put ended at column %d, want 6", end)
	}
	want := []Cell{{Ch: ' '}, {Ch: 'a', Style: Bold}, {Ch: '日', Style: Bold}, {Style: Bold},
		{Ch: 'e', Rest: "\u0301", Style: Bold}, {Ch: 'b', Style: Bold}, {Ch: ' '}, {Ch: ' '}}
	for x, w := range want {
		if got := s.At(x, 0); got != w {
			t.Errorf("cell %d = %+v, want %+v", x, got, w)
		}
	}
	if got, want := s.Row(0), " a日"+accent+"b"; got != want {
		t.Errorf("Row(0) = %q, want %q", got, want)
	}

	// Over the right half, then over the left half of another.
	s.Put(0, 1, "日本語", 0)
	s.Set(1, 1, 'x', 0)
	s.Set(4, 1, 'y', 0)
	if got, want := s.Row(1), " x本y"; got != want {
		t.Errorf("after writing over two halves: %q, want %q", got, want)
	}
	// A wide character over the halves of two others.
	s.Put(0, 1, "日本語", 0)
	s.Put(1, 1, "한", 0)
	if got, want := s.Row(1), " 한 語"; got != want {
		t.Errorf("after a wide character over two halves: %q, want %q", got, want)
	}

	// At the edges: no room for the second cell, or for the first.
	s = NewScreen(4, 1)
	if end := s.Put(1, 0, "a日本", 0); end != 6 {
		t.Errorf("Put past the edge ended at column %d, want 6", end)
	}
	if got, want := s.Row(0), " a日"; got != want {
		t.Errorf("Row(0) = %q, want %q", got, want)
	}
	s.Put(3, 0, "日", Reverse)
	if got := s.At(3, 0); got != (Cell{Ch: ' ', Style: Reverse}) {
		t.Errorf("half a character at the right edge left %+v, want a blank", got)
	}
	s.Put(-1, 0, "日", Reverse)
	if got := s.At(0, 0); got != (Cell{Ch: ' ', Style: Reverse}) {
		t.Errorf("half a character at the left edge left %+v, want a blank", got)
	}
	for x := 0; x < s.W; x++ {
		if s.At(x, 0).Ch == 0 && (x == 0 || s.At(x-1, 0).Ch == 0) {
			t.Errorf("cell %d is a right half with no left half before it", x)
		}
	}
	s.Put(0, 5, "off the screen", 0)
}

func TestPaintWideCharacters(t *testing.T) {
	var out bytes.Buffer
	p := NewPainter(&out)
	paint := func(s *Screen) string {
		t.Helper()
		out.Reset()
		if err := p.Paint(s); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	s := NewScreen(10, 1)
	s.Put(0, 0, "a日b", 0)
	if got := paint(s); !strings.HasSuffix(got, "\x1b[1;1Ha日b") {
		t.Errorf("first paint = %q, want the character written once", got)
	}

	// Another character in its place is one character written.
	next := NewScreen(10, 1)
	copy(next.Cells, s.Cells)
	next.Put(1, 0, "本", 0)
	if got, want := paint(next), "\x1b[?25l"+"\x1b[1;2H"+"本"; got != want {
		t.Errorf("a wide character replaced: %q, want %q", got, want)
	}

	// Its right half written over: the left half is blanked with it.
	s, next = next, NewScreen(10, 1)
	copy(next.Cells, s.Cells)
	next.Set(2, 0, 'x', 0)
	if got, want := paint(next), "\x1b[?25l"+"\x1b[1;2H"+" x"; got != want {
		t.Errorf("the right half written over: %q, want %q", got, want)
	}

	// The same character in another style is written once more.
	s, next = next, NewScreen(10, 1)
	copy(next.Cells, s.Cells)
	next.Put(1, 0, "日", Bold)
	if got, want := paint(next), "\x1b[?25l"+"\x1b[1;2H"+"\x1b[0;1m"+"日"+"\x1b[0m"; got != want {
		t.Errorf("a wide character in another style: %q, want %q", got, want)
	}

	// An emoji, which terminals measure differently: its cells are
	// blanked, it is written, the cursor is put after it, and the rest
	// of the row is written again.
	s, next = next, NewScreen(10, 1)
	copy(next.Cells, s.Cells)
	next.Put(4, 0, "🚀", 0)
	next.Set(8, 0, 'z', 0)
	want := "\x1b[?25l" + "\x1b[1;5H" + "  " + "\x1b[1;5H" + "🚀" + "\x1b[1;7H" + "  z "
	if got := paint(next); got != want {
		t.Errorf("an emoji: %q, want %q", got, want)
	}
	// A letter with an accent needs none of that.
	s, next = next, NewScreen(10, 1)
	copy(next.Cells, s.Cells)
	next.Put(0, 0, "e\u0301", 0)
	if got, want := paint(next), "\x1b[?25l"+"\x1b[1;1H"+"e\u0301"; got != want {
		t.Errorf("a letter with an accent: %q, want %q", got, want)
	}
}
