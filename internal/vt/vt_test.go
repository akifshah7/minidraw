package vt

import (
	"math/rand"
	"strings"
	"testing"

	"minidraw/internal/term"
)

func text(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

func TestPrintingAndCursor(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		want   string
		cx, cy int
	}{
		{"plain text", "hi", text("hi", "", ""), 2, 0},
		{"carriage return and line feed", "ab\r\ncd", text("ab", "cd", ""), 2, 1},
		{"line feed keeps the column", "ab\ncd", text("ab", "  cd", ""), 4, 1},
		{"cursor position", "\x1b[2;3Hx\x1b[Hy", text("y", "  x", ""), 1, 0},
		{"cursor position is clamped", "\x1b[99;99Hx", text("", "", "    x"), 4, 2},
		{"relative moves", "\x1b[2;2H\x1b[A\x1b[2Cx\x1b[B\x1b[3Dy", text("   x", " y", ""), 2, 1},
		{"filling a row does not wrap yet", "abcde", text("abcde", "", ""), 4, 0},
		{"the next character wraps", "abcdef", text("abcde", "f", ""), 1, 1},
		{"moving cancels the wrap", "abcde\x1b[1;1HX", text("Xbcde", "", ""), 1, 0},
		{"wrapping on the last row scrolls", "\x1b[3;1Habcdefg", text("", "abcde", "fg"), 2, 2},
		{"line feed on the last row scrolls", "1\r\n2\r\n3\r\n4", text("2", "3", "4"), 1, 2},
		{"erase to end of line", "abcde\x1b[1;3H\x1b[K", text("ab", "", ""), 2, 0},
		{"erase whole line", "abcde\x1b[1;3H\x1b[2K", text("", "", ""), 2, 0},
		{"erase display", "abcde\r\nfgh\x1b[2J", text("", "", ""), 3, 1},
		{"erase below", "abcde\r\nfgh\x1b[1;2H\x1b[J", text("a", "", ""), 1, 0},
		{"multi-byte characters take one cell each", "─│é", text("─│é", "", ""), 3, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := func(vt *Terminal, how string) {
				t.Helper()
				if got := vt.Text(); got != tt.want {
					t.Errorf("%s: screen\n%q\nwant\n%q", how, got, tt.want)
				}
				if s := vt.Screen(); s.CursorX != tt.cx || s.CursorY != tt.cy {
					t.Errorf("%s: cursor at %d,%d, want %d,%d", how, s.CursorX, s.CursorY, tt.cx, tt.cy)
				}
				if len(vt.Unhandled) > 0 {
					t.Errorf("%s: unhandled %q", how, vt.Unhandled)
				}
			}
			vt := New(5, 3)
			vt.Write([]byte(tt.in))
			check(vt, "one write")

			// Output split anywhere, even inside a character or an escape
			// sequence, gives the same screen.
			vt = New(5, 3)
			for i := 0; i < len(tt.in); i++ {
				vt.Write([]byte{tt.in[i]})
			}
			check(vt, "byte by byte")
		})
	}
}

func TestStylesAndModes(t *testing.T) {
	vt := New(6, 2)
	vt.Write([]byte("a\x1b[0;1;7mb\x1b[0;2mc\x1b[0;36md\x1b[0me"))
	want := []term.Style{0, term.Bold | term.Reverse, term.Dim, term.Accent, 0}
	for x, st := range want {
		if got := vt.Screen().At(x, 0).Style; got != st {
			t.Errorf("style of cell %d = %d, want %d", x, got, st)
		}
	}

	if s := vt.Screen(); !s.CursorShown || vt.AltScreen() || vt.BracketedPaste {
		t.Fatalf("fresh terminal: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	vt.Write([]byte("\x1b[?25l\x1b[?1049h\x1b[?2004h"))
	if s := vt.Screen(); s.CursorShown || !vt.AltScreen() || !vt.BracketedPaste {
		t.Errorf("after setting modes: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	if got := vt.Text(); got != text("", "") {
		t.Errorf("alternate screen starts as %q, want blank", got)
	}
	vt.Write([]byte("\x1b[Hzzz\x1b[?1049l\x1b[?25h\x1b[?2004l"))
	if got := vt.Text(); got != text("abcde", "") {
		t.Errorf("main screen after leaving the alternate one = %q, want it untouched", got)
	}
	if s := vt.Screen(); !s.CursorShown || vt.AltScreen() || vt.BracketedPaste {
		t.Errorf("after resetting modes: cursor shown %v, alt screen %v, bracketed paste %v", s.CursorShown, vt.AltScreen(), vt.BracketedPaste)
	}
	if len(vt.Unhandled) > 0 {
		t.Errorf("unhandled %q", vt.Unhandled)
	}
}

func TestUnknownSequencesAreReported(t *testing.T) {
	vt := New(10, 2)
	vt.Write([]byte("a\x1b[5n\x1b[?1000h\x1b7\x1b[38;5;1mb"))
	if got := vt.Text(); got != text("ab", "") {
		t.Errorf("screen = %q, want the text around the unknown sequences", got)
	}
	if len(vt.Unhandled) != 5 {
		t.Errorf("Unhandled = %q, want 5 entries (5n, ?1000h, ESC 7, and SGR 38, 5)", vt.Unhandled)
	}
}

func TestResizeKeepsTopLeft(t *testing.T) {
	vt := New(5, 3)
	vt.Write([]byte("abcde\r\nfghij\r\nklmno"))
	vt.Resize(3, 2)
	if got := vt.Text(); got != text("abc", "fgh") {
		t.Errorf("after shrinking: %q", got)
	}
	if s := vt.Screen(); s.CursorX != 2 || s.CursorY != 1 {
		t.Errorf("cursor after shrinking at %d,%d, want it pulled inside to 2,1", s.CursorX, s.CursorY)
	}
	vt.Resize(6, 4)
	if got := vt.Text(); got != text("abc", "fgh", "", "") {
		t.Errorf("after growing: %q", got)
	}
}

// The painter and the emulator check each other: whatever sequence of
// screens is painted, at whatever sizes, the emulator ends up showing each
// one exactly.
func TestPainterKeepsTerminalInStep(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	runes := []rune(" ab─│┼é░")
	styles := []term.Style{0, 0, 0, term.Bold, term.Dim, term.Reverse, term.Accent | term.Bold}

	for round := 0; round < 100; round++ {
		w, h := 1+rng.Intn(12), 1+rng.Intn(6)
		vt := New(w, h)
		p := term.NewPainter(vt)
		screen := term.NewScreen(w, h)
		for frame := 0; frame < 30; frame++ {
			next := term.NewScreen(w, h)
			copy(next.Cells, screen.Cells)
			if rng.Intn(10) == 0 {
				w, h = 1+rng.Intn(12), 1+rng.Intn(6)
				vt.Resize(w, h)
				next = term.NewScreen(w, h)
			}
			// Mostly small changes, as an editor makes, sometimes none.
			for i := rng.Intn(4) * rng.Intn(4); i > 0; i-- {
				next.Set(rng.Intn(w), rng.Intn(h), runes[rng.Intn(len(runes))], styles[rng.Intn(len(styles))])
			}
			next.CursorShown = rng.Intn(5) > 0
			next.CursorX, next.CursorY = rng.Intn(w), rng.Intn(h)
			screen = next

			if err := p.Paint(screen); err != nil {
				t.Fatal(err)
			}
			got := vt.Screen()
			for i := range screen.Cells {
				if got.Cells[i] != screen.Cells[i] {
					t.Fatalf("round %d frame %d: cell %d,%d shows %+v, painted %+v", round, frame, i%w, i/w, got.Cells[i], screen.Cells[i])
				}
			}
			if got.CursorShown != screen.CursorShown {
				t.Fatalf("round %d frame %d: cursor shown %v, painted %v", round, frame, got.CursorShown, screen.CursorShown)
			}
			if screen.CursorShown && (got.CursorX != screen.CursorX || got.CursorY != screen.CursorY) {
				t.Fatalf("round %d frame %d: cursor at %d,%d, painted %d,%d", round, frame, got.CursorX, got.CursorY, screen.CursorX, screen.CursorY)
			}
			if len(vt.Unhandled) > 0 {
				t.Fatalf("round %d frame %d: painter wrote %q, which the emulator does not know", round, frame, vt.Unhandled)
			}
		}
	}
}
