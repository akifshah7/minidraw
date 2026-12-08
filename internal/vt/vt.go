// Package vt is a small terminal emulator: it reads the bytes a program
// writes to a terminal and keeps track of what the screen would show. It
// stands in for a real terminal when the editor runs headless, so the screen
// can be read back as text.
//
// It understands the escape codes the editor writes and a little more.
// Anything else is recorded in Unhandled instead of being guessed at.
package vt

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"minidraw/internal/term"
)

// Terminal is the state of an emulated terminal. Write feeds it output.
type Terminal struct {
	w, h int

	main, alt *term.Screen
	cur       *term.Screen // the one being shown: main or alt

	x, y        int
	wrapPending bool // the last column was written; the next character wraps
	style       term.Style
	shown       bool

	// BracketedPaste is whether the program asked for pasted text to be
	// marked.
	BracketedPaste bool
	// Unhandled lists the escape sequences that were not understood.
	Unhandled []string

	pending []byte // an escape sequence or character split across writes
}

// New returns a blank terminal of w columns by h rows with the cursor shown
// in the top left corner.
func New(w, h int) *Terminal {
	t := &Terminal{w: max(w, 1), h: max(h, 1), shown: true}
	t.main = term.NewScreen(t.w, t.h)
	t.alt = term.NewScreen(t.w, t.h)
	t.cur = t.main
	return t
}

// Resize changes the size, keeping what fits from the top left corner, as a
// terminal window does when it is resized.
func (t *Terminal) Resize(w, h int) {
	w, h = max(w, 1), max(h, 1)
	resize := func(old *term.Screen) *term.Screen {
		s := term.NewScreen(w, h)
		for y := 0; y < min(h, old.H); y++ {
			for x := 0; x < min(w, old.W); x++ {
				c := old.At(x, y)
				s.Set(x, y, c.Ch, c.Style)
			}
		}
		return s
	}
	onAlt := t.cur == t.alt
	t.main, t.alt = resize(t.main), resize(t.alt)
	t.cur = t.main
	if onAlt {
		t.cur = t.alt
	}
	t.w, t.h = w, h
	t.x, t.y = min(t.x, w-1), min(t.y, h-1)
	t.wrapPending = false
}

// Screen returns a copy of what is shown, cursor included.
func (t *Terminal) Screen() *term.Screen {
	s := term.NewScreen(t.w, t.h)
	copy(s.Cells, t.cur.Cells)
	s.CursorX, s.CursorY, s.CursorShown = t.x, t.y, t.shown
	return s
}

// Text returns what is shown as plain text, one line per row.
func (t *Terminal) Text() string { return t.cur.Text() }

// AltScreen reports whether the alternate screen is being shown.
func (t *Terminal) AltScreen() bool { return t.cur == t.alt }

// Write feeds program output to the terminal. It never fails.
func (t *Terminal) Write(p []byte) (int, error) {
	b := p
	if len(t.pending) > 0 {
		b = append(t.pending, p...)
		t.pending = nil
	}
	for len(b) > 0 {
		n := t.step(b)
		if n == 0 {
			t.pending = append([]byte(nil), b...)
			break
		}
		b = b[n:]
	}
	return len(p), nil
}

// step handles one character or escape sequence at the front of b and
// returns its length, or zero if b ends before it is complete.
func (t *Terminal) step(b []byte) int {
	switch c := b[0]; {
	case c == 0x1b:
		return t.escape(b)
	case c == '\r':
		t.x, t.wrapPending = 0, false
		return 1
	case c == '\n':
		t.lineFeed()
		return 1
	case c == '\b':
		t.x, t.wrapPending = max(t.x-1, 0), false
		return 1
	case c < 0x20 || c == 0x7f:
		return 1
	}
	if !utf8.FullRune(b) {
		return 0
	}
	r, size := utf8.DecodeRune(b)
	t.put(r)
	return size
}

func (t *Terminal) put(r rune) {
	if t.wrapPending {
		t.x, t.wrapPending = 0, false
		t.lineFeed()
	}
	t.cur.Set(t.x, t.y, r, t.style)
	if t.x == t.w-1 {
		t.wrapPending = true
	} else {
		t.x++
	}
}

// lineFeed moves down a row, scrolling everything up when already on the
// last one.
func (t *Terminal) lineFeed() {
	if t.y < t.h-1 {
		t.y++
		return
	}
	cells := t.cur.Cells
	copy(cells, cells[t.w:])
	for i := len(cells) - t.w; i < len(cells); i++ {
		cells[i] = term.Cell{Ch: ' '}
	}
}

func (t *Terminal) escape(b []byte) int {
	if len(b) < 2 {
		return 0
	}
	if b[1] != '[' {
		t.Unhandled = append(t.Unhandled, fmt.Sprintf("ESC %q", b[1]))
		return 2
	}
	i := 2
	for i < len(b) && b[i] >= 0x20 && b[i] <= 0x3f {
		i++
	}
	if i == len(b) {
		return 0
	}
	t.control(string(b[2:i]), b[i])
	return i + 1
}

// control carries out one control sequence, given its parameter text and
// final byte.
func (t *Terminal) control(params string, final byte) {
	private := strings.HasPrefix(params, "?")
	var args []int
	for _, f := range strings.Split(strings.TrimPrefix(params, "?"), ";") {
		n, _ := strconv.Atoi(f) // a missing parameter counts as 0
		args = append(args, n)
	}
	arg := func(i, def int) int {
		if i < len(args) && args[i] > 0 {
			return args[i]
		}
		return def
	}
	unhandled := func() {
		t.Unhandled = append(t.Unhandled, fmt.Sprintf("CSI %s%c", params, final))
	}

	if private {
		if final != 'h' && final != 'l' {
			unhandled()
			return
		}
		on := final == 'h'
		for _, mode := range args {
			switch mode {
			case 25:
				t.shown = on
			case 1049:
				t.switchScreen(on)
			case 2004:
				t.BracketedPaste = on
			default:
				unhandled()
			}
		}
		return
	}

	switch final {
	case 'H', 'f':
		t.y = min(arg(0, 1), t.h) - 1
		t.x = min(arg(1, 1), t.w) - 1
	case 'A':
		t.y = max(t.y-arg(0, 1), 0)
	case 'B':
		t.y = min(t.y+arg(0, 1), t.h-1)
	case 'C':
		t.x = min(t.x+arg(0, 1), t.w-1)
	case 'D':
		t.x = max(t.x-arg(0, 1), 0)
	case 'J':
		at := t.y*t.w + t.x
		switch args[0] {
		case 0:
			t.erase(at, t.w*t.h)
		case 1:
			t.erase(0, at+1)
		case 2:
			t.erase(0, t.w*t.h)
		default:
			unhandled()
		}
		return
	case 'K':
		row := t.y * t.w
		switch args[0] {
		case 0:
			t.erase(row+t.x, row+t.w)
		case 1:
			t.erase(row, row+t.x+1)
		case 2:
			t.erase(row, row+t.w)
		default:
			unhandled()
		}
		return
	case 'm':
		for _, a := range args {
			switch a {
			case 0:
				t.style = 0
			case 1:
				t.style |= term.Bold
			case 2:
				t.style |= term.Dim
			case 7:
				t.style |= term.Reverse
			case 22:
				t.style &^= term.Bold | term.Dim
			case 27:
				t.style &^= term.Reverse
			case 36:
				t.style |= term.Accent
			case 39:
				t.style &^= term.Accent
			default:
				unhandled()
			}
		}
		return
	default:
		unhandled()
		return
	}
	// Only the cursor movements reach here.
	t.wrapPending = false
}

// erase blanks the cells from index from up to, not including, index to.
func (t *Terminal) erase(from, to int) {
	for i := from; i < to; i++ {
		t.cur.Cells[i] = term.Cell{Ch: ' '}
	}
}

// switchScreen enters or leaves the alternate screen. Entering starts from a
// blank screen; leaving brings the main screen back as it was.
func (t *Terminal) switchScreen(alt bool) {
	if alt == (t.cur == t.alt) {
		return
	}
	if alt {
		t.alt = term.NewScreen(t.w, t.h)
		t.cur = t.alt
	} else {
		t.cur = t.main
	}
	t.wrapPending = false
}
