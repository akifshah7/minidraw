package app

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/input"
	"minidraw/internal/term"
	"minidraw/internal/vt"
)

func TestHeadlessPlay(t *testing.T) {
	hl, err := NewHeadless(editor.New(diagram.New(100, 50), 30, 6))
	if err != nil {
		t.Fatal(err)
	}
	if err := hl.Play("b<Right*5><Down*2><Enter>hi<Esc>"); err != nil {
		t.Fatal(err)
	}
	want := "┌────┐\n│ hi │\n└────┘\n\n\n NORMAL  5,2 │ b l t e  q quit\n"
	if got := hl.Screen(); got != want {
		t.Errorf("screen:\n%s\nwant:\n%s", got, want)
	}
	if err := hl.Check(); err != nil {
		t.Error(err)
	}

	if err := hl.Play("<Right><Nope>"); err == nil || !strings.Contains(err.Error(), "<Nope>") {
		t.Errorf("Play with an unknown key = %v, want an error naming it", err)
	}
	if got := hl.Editor.Cursor(); got != (diagram.Point{X: 5, Y: 2}) {
		t.Errorf("cursor at %v: a script with an error in it must not be half carried out", got)
	}

	// Keys after the one that quits are not carried out.
	if err := hl.Play("qyb<Right>"); err != nil {
		t.Fatal(err)
	}
	if !hl.Done() {
		t.Error("not done after q then y")
	}
}

// Check is what the editor tests rely on to notice a wrong screen, so it has
// to notice one.
func TestHeadlessCheckNoticesDifferences(t *testing.T) {
	for name, spoil := range map[string]string{
		"a stray character":      "\x1b[2;2Hx",
		"a wrong style":          "\x1b[1;1H\x1b[1m \x1b[0m",
		"the cursor moved":       "\x1b[3;3H",
		"the cursor hidden":      "\x1b[?25l",
		"an unknown escape code": "\x1b[5n",
	} {
		hl, err := NewHeadless(editor.New(diagram.New(100, 50), 30, 6))
		if err != nil {
			t.Fatal(err)
		}
		if err := hl.Check(); err != nil {
			t.Fatalf("fresh session: %v", err)
		}
		hl.Term.Write([]byte(spoil))
		if hl.Check() == nil {
			t.Errorf("Check did not notice %s", name)
		}
	}
}

// fakeHost is a terminal for Run made of an emulator and a pipe.
type fakeHost struct {
	t *testing.T

	mu   sync.Mutex
	term *vt.Terminal
	w, h int

	keys    *io.PipeWriter
	resized chan os.Signal
	stop    chan os.Signal
	result  chan error
}

func (f *fakeHost) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.term.Write(p)
}

func (f *fakeHost) size() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.w, f.h
}

func startRun(t *testing.T) *fakeHost {
	t.Helper()
	// The editor is made for another size than the terminal has: Run
	// asks the terminal.
	return startRunOn(t, editor.New(diagram.New(100, 50), 20, 5), 80, 8, " NORMAL  0,0")
}

// startRunOn runs the editor on a terminal of w columns by h rows and
// waits for the first screen, which has first in it.
func startRunOn(t *testing.T, ed *editor.Editor, w, h int, first string) *fakeHost {
	t.Helper()
	keysR, keysW := io.Pipe()
	f := &fakeHost{
		t: t, term: vt.New(w, h), w: w, h: h,
		keys:    keysW,
		resized: make(chan os.Signal, 1),
		stop:    make(chan os.Signal, 1),
		result:  make(chan error, 1),
	}
	go func() {
		f.result <- Run(ed, Host{In: keysR, Out: f, Size: f.size, Resized: f.resized, Stop: f.stop})
	}()
	// If the test fails before Run has ended, end it, so no goroutine is
	// left reading.
	t.Cleanup(func() { keysW.Close() })
	f.waitFor("the first screen", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), first) })
	return f
}

func (f *fakeHost) send(keys string) {
	f.t.Helper()
	if _, err := f.keys.Write([]byte(keys)); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeHost) waitFor(what string, cond func(*vt.Terminal) bool) {
	f.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		f.mu.Lock()
		ok, screen := cond(f.term), f.term.Text()
		f.mu.Unlock()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			f.t.Fatalf("timed out waiting for %s; screen:\n%s", what, screen)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// finish waits for Run to return and checks it gave the terminal back.
func (f *fakeHost) finish() error {
	f.t.Helper()
	var err error
	select {
	case err = <-f.result:
	case <-time.After(10 * time.Second):
		f.t.Fatal("Run did not return")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.term.AltScreen() || f.term.BracketedPaste || f.term.NoWrap || !f.term.Screen().CursorShown {
		f.t.Errorf("terminal not given back: alt screen %v, bracketed paste %v, rows kept apart %v, cursor shown %v",
			f.term.AltScreen(), f.term.BracketedPaste, f.term.NoWrap, f.term.Screen().CursorShown)
	}
	if f.term.Mouse || f.term.MouseDrag || f.term.MouseSGR {
		f.t.Errorf("terminal not given back: it still reports the mouse (buttons %v, dragging %v, with the cell in digits %v)", f.term.Mouse, f.term.MouseDrag, f.term.MouseSGR)
	}
	if got := f.term.Text(); strings.TrimSpace(got) != "" {
		f.t.Errorf("the editor drew on the main screen:\n%s", got)
	}
	if len(f.term.Unhandled) > 0 {
		f.t.Errorf("escape codes the emulator does not know: %q", f.term.Unhandled)
	}
	return err
}

func TestRunUntilQuit(t *testing.T) {
	f := startRun(t)
	f.send("b\x1b[C\x1b[C\x1b[C\x1b[B\x1b[B\rok\x1b")
	f.waitFor("the box", func(tm *vt.Terminal) bool {
		return strings.HasPrefix(tm.Text(), "┌──┐\n│ok│\n└──┘\n") && strings.Contains(tm.Text(), " NORMAL  3,2")
	})
	// A click on the corner of the box, arriving in two pieces.
	f.send("\x1b[<0;1;")
	f.send("1M\x1b[<0;1;1m")
	f.waitFor("the box selected", func(tm *vt.Terminal) bool {
		return strings.HasPrefix(tm.Text(), "┌◆─┐\n◆ok◆\n└◆─┘\n") && strings.Contains(tm.Text(), " NORMAL  0,0  1 selected")
	})
	f.send("q")
	f.waitFor("the question", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), "Quit anyway?") })
	f.send("y")
	if err := f.finish(); err != nil {
		t.Errorf("Run = %v, want nil after quitting", err)
	}
}

// A box with many lines on it cannot be taken a step further as fast as
// the keys of a key held down come in. Run does not wait for the steps:
// it shows the box as far as it has got, and goes on showing it further
// as the places are worked out, with no key to prompt it, until the box
// is where the keys asked for.
func TestRunCatchesUpWithAKeyHeldDown(t *testing.T) {
	hub := func() (*diagram.Document, *editor.Editor) {
		d := diagram.New(100, 36)
		bus, err := d.AddBox(diagram.Rect{X: 42, Y: 16, W: 14, H: 3})
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 12; i++ {
			b, err := d.AddBox(diagram.Rect{X: 3 + 16*(i%6), Y: 3 + 24*(i/6), W: 10, H: 3})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := d.Connect(bus, b, true); err != nil {
				t.Fatal(err)
			}
		}
		// The cursor on the box, and the box selected.
		ed := editor.New(d, 104, 38)
		steps, err := input.ParseScript("<Right*43><Down*16>s")
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range steps {
			ed.HandleKey(st.Key)
		}
		return d, ed
	}
	want, byOne := hub()
	steps, err := input.ParseScript("m<Right*25><Down*6><Enter>")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range steps {
		byOne.HandleKey(st.Key)
	}

	d, ed := hub()
	f := startRunOn(t, ed, 104, 38, " NORMAL  43,16  1 selected")
	f.send("m" + strings.Repeat("\x1b[C", 25))
	f.waitFor("the box 25 to the right", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), " MOVE  68,16  +25,+0") })
	// More keys while it is behind, and a key that ends the move.
	f.send(strings.Repeat("\x1b[B", 6) + "\r")
	f.waitFor("the box put down", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), " NORMAL  68,22") })
	f.send("q")
	f.waitFor("the question", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), "Quit anyway?") })
	f.send("y")
	if err := f.finish(); err != nil {
		t.Errorf("Run = %v, want nil after quitting", err)
	}
	if a, b := string(d.Encode()), string(want.Encode()); a != b {
		t.Errorf("the drawing is\n%s\nand, with the keys one by one,\n%s", diagram.PlainText(d.Shapes(), false), diagram.PlainText(want.Shapes(), false))
	}
}

// The Esc key arrives as the same byte that starts every arrow key. Run has
// to decide it was Esc on its own, once nothing follows.
func TestRunTakesLoneEscAsEsc(t *testing.T) {
	f := startRun(t)
	f.send("l\x1b[C")
	f.waitFor("line mode", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), " LINE  1,0") })
	f.send("\x1b")
	f.waitFor("normal mode again", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), " NORMAL  1,0") })
	// Had the Esc still been held, this would be read as Alt-q and ignored.
	f.send("q")
	if err := f.finish(); err != nil {
		t.Errorf("Run = %v, want nil after quitting", err)
	}
}

func TestRunFollowsResize(t *testing.T) {
	f := startRun(t)
	f.send("thello\x1b")
	f.waitFor("the text", func(tm *vt.Terminal) bool { return strings.HasPrefix(tm.Text(), "hello\n") })

	f.mu.Lock()
	f.term.Resize(100, 12)
	f.w, f.h = 100, 12
	f.mu.Unlock()
	f.resized <- os.Interrupt // any signal will do; Run only asks for the size again
	f.waitFor("the screen at the new size", func(tm *vt.Terminal) bool {
		s := tm.Screen()
		// The status line has moved to the new last row and reaches the
		// new right edge.
		return s.Row(0) == "hello" && s.Row(7) == "" && strings.HasPrefix(s.Row(11), " NORMAL  0,0") &&
			s.At(99, 11).Style == term.Reverse
	})
	f.send("q")
	f.waitFor("the question", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), "Quit anyway?") })
	f.send("y")
	if err := f.finish(); err != nil {
		t.Errorf("Run = %v, want nil after quitting", err)
	}
}

// A window that is another size for a moment and back before the editor
// has looked has dropped what did not fit in between. The size is the one
// the editor painted for, and it has to paint all of it again all the same.
func TestResizePaintsEverythingAtTheSizeItWas(t *testing.T) {
	for name, between := range map[string][2]int{"narrower": {20, 8}, "lower": {60, 3}, "smaller": {7, 2}, "larger": {90, 12}} {
		hl, err := NewHeadless(editor.New(diagram.New(100, 50), 60, 8))
		if err != nil {
			t.Fatal(err)
		}
		// In the middle of typing a label, as in normal mode.
		for _, keys := range []string{"b<Right*30><Down*4><Enter>db", "<Esc>"} {
			if err := hl.Play(keys); err != nil {
				t.Fatal(err)
			}
			before := hl.Screen()
			hl.Term.Resize(between[0], between[1])
			hl.Term.Resize(60, 8)
			if err := hl.Play("<Resize 60x8>"); err != nil {
				t.Fatal(err)
			}
			if err := hl.Check(); err != nil {
				t.Errorf("%s in between, after %q: %v", name, keys, err)
			}
			if got := hl.Screen(); got != before {
				t.Errorf("%s in between, after %q: screen\n%s\nwant what it showed before\n%s", name, keys, got, before)
			}
		}
	}
}

func TestRunPaintsEverythingAfterResizeToTheSameSize(t *testing.T) {
	f := startRun(t)
	f.send("b\x1b[C\x1b[C\x1b[C\x1b[C\x1b[C\x1b[B\x1b[B\rdb")
	whole := func(tm *vt.Terminal) bool {
		s := tm.Screen()
		return s.Row(1) == "│ db │" && strings.HasPrefix(s.Row(7), " LABEL ") && s.At(79, 7).Style == term.Reverse
	}
	f.waitFor("the label being typed", whole)

	f.mu.Lock()
	f.term.Resize(3, 1)
	f.term.Resize(80, 8)
	f.mu.Unlock()
	f.resized <- os.Interrupt
	f.waitFor("the whole screen again", whole)
	f.send("\x1b")
	f.waitFor("normal mode", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), " NORMAL") })
	f.send("q")
	f.waitFor("the question", func(tm *vt.Terminal) bool { return strings.Contains(tm.Text(), "Quit anyway?") })
	f.send("y")
	if err := f.finish(); err != nil {
		t.Errorf("Run = %v, want nil after quitting", err)
	}
}

func TestRunEndsOnSignal(t *testing.T) {
	f := startRun(t)
	f.send("b")
	f.stop <- os.Interrupt
	err := f.finish()
	var stopped *StoppedError
	if !errors.As(err, &stopped) || stopped.Signal != os.Interrupt {
		t.Errorf("Run = %v, want a StoppedError for the signal", err)
	}
}

func TestRunEndsWhenInputCloses(t *testing.T) {
	f := startRun(t)
	f.keys.Close()
	if err := f.finish(); !errors.Is(err, ErrInputClosed) {
		t.Errorf("Run = %v, want ErrInputClosed", err)
	}
}

// A crash must not leave the user on the editor's screen with no cursor.
func TestRunGivesTheScreenBackOnPanic(t *testing.T) {
	keysR, keysW := io.Pipe()
	defer keysW.Close()
	tm := vt.New(80, 8)
	calls := 0
	size := func() (int, int) {
		if calls++; calls > 1 {
			panic("boom")
		}
		return 80, 8
	}
	resized := make(chan os.Signal, 1)
	resized <- os.Interrupt // makes Run ask for the size a second time

	func() {
		defer func() {
			if recover() == nil {
				t.Error("Run returned instead of passing the panic on")
			}
		}()
		Run(editor.New(diagram.New(100, 50), 80, 8), Host{In: keysR, Out: tm, Size: size, Resized: resized})
	}()
	if tm.AltScreen() || tm.BracketedPaste || tm.Mouse || tm.MouseDrag || tm.MouseSGR || !tm.Screen().CursorShown {
		t.Errorf("terminal not given back: alt screen %v, bracketed paste %v, mouse reports %v, %v and %v, cursor shown %v",
			tm.AltScreen(), tm.BracketedPaste, tm.Mouse, tm.MouseDrag, tm.MouseSGR, tm.Screen().CursorShown)
	}
}
