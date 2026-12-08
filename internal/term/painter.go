package term

import (
	"bytes"
	"fmt"
	"io"
)

// Escape codes written when the editor takes over the terminal and when it
// gives it back. Enter switches to the alternate screen, so the shell's
// contents come back untouched on Leave, and asks for pasted text to be
// marked so it is not mistaken for typed commands.
const (
	Enter = "\x1b[?1049h\x1b[?2004h\x1b[2J\x1b[H"
	Leave = "\x1b[0m\x1b[?2004l\x1b[?25h\x1b[?1049l"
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

// Paint makes the terminal show s. Each call is a single write, so the
// terminal never shows a half-drawn frame.
func (p *Painter) Paint(s *Screen) error {
	b := &p.buf
	b.Reset()
	b.WriteString("\x1b[?25l")

	prev := p.prev
	if prev == nil || prev.W != s.W || prev.H != s.H {
		// First frame or a new size: what the terminal holds is unknown.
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
		fmt.Fprintf(b, "\x1b[%d;%dH", y+1, first+1)
		style := Style(0)
		for _, c := range row[first : last+1] {
			if c.Style != style {
				style = c.Style
				writeStyle(b, style)
			}
			b.WriteRune(c.Ch)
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
