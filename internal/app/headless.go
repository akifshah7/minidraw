package app

import (
	"fmt"

	"minidraw/internal/diagram"
	"minidraw/internal/input"
	"minidraw/internal/vt"
)

// Headless runs the editor on an emulated terminal, so it can be driven by a
// script instead of a keyboard and its screen read back as text.
//
// Nothing is skipped on the way: each scripted key is turned into the bytes
// a terminal would send, decoded like real input, and the editor's output is
// the same stream of escape codes a real terminal would receive.
type Headless struct {
	*Session
	Term *vt.Terminal
}

// NewHeadless starts the editor for doc on an emulated terminal of w columns
// by h rows.
func NewHeadless(doc *diagram.Document, w, h int) (*Headless, error) {
	t := vt.New(w, h)
	hl := &Headless{Session: NewSession(doc, t, w, h), Term: t}
	return hl, hl.Start()
}

// Play carries out a script in the notation of input.ParseScript, painting
// after every step as the real program does.
func (hl *Headless) Play(script string) error {
	steps, err := input.ParseScript(script)
	if err != nil {
		return err
	}
	for _, st := range steps {
		if err := hl.Step(st); err != nil {
			return err
		}
		if hl.Done() {
			break
		}
	}
	return nil
}

// Step carries out one step of a script and paints.
func (hl *Headless) Step(st input.Step) error {
	if st.Resize {
		hl.Term.Resize(st.W, st.H)
		hl.Resize(st.W, st.H)
	} else {
		hl.Input(input.Encode(st.Key))
		// A scripted key is complete, so there is nothing to wait for.
		if hl.InputPending() {
			hl.InputIdle()
		}
	}
	return hl.Paint()
}

// Screen returns what the emulated terminal shows, as text: one line per
// row, the last being the status line.
func (hl *Headless) Screen() string { return hl.Term.Text() }

// Check compares the emulated terminal with what the editor meant to show
// and reports the first difference. It is how tests catch a painter that
// leaves stale characters behind.
func (hl *Headless) Check() error {
	if u := hl.Term.Unhandled; len(u) > 0 {
		return fmt.Errorf("the editor wrote escape codes the emulator does not know: %q", u)
	}
	want, got := hl.Editor.Frame(), hl.Term.Screen()
	if want.W != got.W || want.H != got.H {
		return fmt.Errorf("terminal is %dx%d, editor drew %dx%d", got.W, got.H, want.W, want.H)
	}
	for y := 0; y < want.H; y++ {
		for x := 0; x < want.W; x++ {
			if w, g := want.At(x, y), got.At(x, y); w != g {
				return fmt.Errorf("cell %d,%d shows %q (style %d), editor drew %q (style %d)", x, y, g.Ch, g.Style, w.Ch, w.Style)
			}
		}
	}
	if want.CursorShown != got.CursorShown {
		return fmt.Errorf("cursor shown is %v, editor wanted %v", got.CursorShown, want.CursorShown)
	}
	if want.CursorShown && (want.CursorX != got.CursorX || want.CursorY != got.CursorY) {
		return fmt.Errorf("cursor is at %d,%d, editor put it at %d,%d", got.CursorX, got.CursorY, want.CursorX, want.CursorY)
	}
	return nil
}
