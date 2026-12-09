package term

import (
	"bytes"
	"fmt"
	"io"

	"minidraw/internal/cells"
)

// Escape codes written when the editor takes over the terminal and when it
// gives it back. Enter switches to the alternate screen, so the shell's
// contents come back untouched on Leave, and asks for pasted text to be
// marked so it is not mistaken for typed commands. It also stops the
// terminal going on to the next row at the end of one: every row is
// written to where it belongs, and a character that the terminal takes for
// wider than the editor does (see Paint) must not spill into the row below.
//
// Enter asks for the mouse to be reported as well: a button going down or
// being let go (1000), the mouse moving to another cell while a button is
// held (1002), and all of it with the cell written out in digits (1006),
// which has no limit on the column as the older form has. A terminal that
// knows 1002 reports buttons for it alone; 1000 is for one that does not,
// where a click still works. Leave takes them all back, or the shell would
// be sent a report at every click.
const (
	Enter = "\x1b[?1049h\x1b[?2004h\x1b[?7l\x1b[?1000h\x1b[?1002h\x1b[?1006h\x1b[2J\x1b[H"
	Leave = "\x1b[0m\x1b[?1006l\x1b[?1002l\x1b[?1000l\x1b[?7h\x1b[?2004l\x1b[?25h\x1b[?1049l"
)

// Painter brings a terminal in line with a Screen, writing only the parts
// that changed since the last one it painted.
type Painter struct {
	out  io.Writer
	prev *Screen
	buf  bytes.Buffer
}

// NewPainter returns a painter writing to out, which it takes to be blank.
func NewPainter(out io.Writer) *Painter { return &Painter{out: out} }

// Forget says the terminal may no longer show what was painted last, so
// the next Paint clears it and writes everything. A terminal that has
// changed size has cut off, moved or brought back part of what it showed,
// and that is so even when it is back at the size it had: the size alone
// does not tell.
func (p *Painter) Forget() { p.prev = nil }

// Paint makes the terminal show s. Each call is a single write, so the
// terminal never shows a half-drawn frame.
//
// Terminals do not agree on how many cells an emoji takes (cells.Certain).
// So that one which measures differently gets no more than that character
// wrong, such a character is written on its own: its cells are blanked
// first, the cursor is put where the next character belongs instead of
// being left where the terminal moved it, and the rest of the row is
// written again in case the character ran over it.
func (p *Painter) Paint(s *Screen) error {
	b := &p.buf
	b.Reset()
	b.WriteString("\x1b[?25l")

	prev := p.prev
	if prev == nil || prev.W != s.W || prev.H != s.H {
		// First frame, a new size or after Forget: what the terminal
		// holds is unknown.
		b.WriteString("\x1b[0m\x1b[2J")
		prev = NewScreen(s.W, s.H)
	}

	for y := 0; y < s.H; y++ {
		row, old := s.Cells[y*s.W:(y+1)*s.W], prev.Cells[y*s.W:(y+1)*s.W]
		first, last := -1, -1
		for x := range row {
			if row[x] != old[x] {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first < 0 {
			continue
		}
		for _, c := range row[first : last+1] {
			if !certain(c) {
				last = len(row) - 1
				break
			}
		}
		moveTo := func(x int) { fmt.Fprintf(b, "\x1b[%d;%dH", y+1, x+1) }
		moveTo(first)
		style := Style(0)
		for x := first; x <= last; x++ {
			c := row[x]
			if c.Ch == 0 {
				continue // shown by the cell before
			}
			if c.Style != style {
				style = c.Style
				writeStyle(b, style)
			}
			if certain(c) {
				b.WriteRune(c.Ch)
				b.WriteString(c.Rest)
				continue
			}
			next := x + 1
			if next < len(row) && row[next].Ch == 0 {
				next++
				b.WriteString("  ")
				moveTo(x)
			}
			b.WriteRune(c.Ch)
			b.WriteString(c.Rest)
			if next <= last {
				moveTo(next)
			}
		}
		if style != 0 {
			writeStyle(b, 0)
		}
	}

	if s.CursorShown {
		fmt.Fprintf(b, "\x1b[%d;%dH\x1b[?25h", s.CursorY+1, s.CursorX+1)
	}
	p.prev = s
	_, err := p.out.Write(b.Bytes())
	return err
}

// certain reports whether every terminal takes the character in c to be
// as wide as the screen has it.
func certain(c Cell) bool {
	if c.Rest == "" && c.Ch < 0x2000 {
		return true
	}
	return cells.Certain([]rune(c.Text()))
}

func writeStyle(b *bytes.Buffer, s Style) {
	b.WriteString("\x1b[0")
	if s&Bold != 0 {
		b.WriteString(";1")
	}
	if s&Dim != 0 {
		b.WriteString(";2")
	}
	if s&Reverse != 0 {
		b.WriteString(";7")
	}
	if s&Accent != 0 {
		b.WriteString(";36")
	}
	b.WriteByte('m')
}
