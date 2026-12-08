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
