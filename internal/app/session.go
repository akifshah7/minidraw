// Package app connects the editor to a terminal, real or emulated.
package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"minidraw/internal/editor"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// Session is an editor wired to a terminal's two byte streams: bytes from
// the keyboard go in through Input, and Paint writes escape codes out. It
// does nothing on its own; the caller decides when each thing happens, which
// is what lets tests step through it without a real terminal or a clock.
type Session struct {
	Editor *editor.Editor

	out     io.Writer
	decoder input.Decoder
	painter *term.Painter
}

// NewSession wires the editor to a terminal that is written to through
// out. The terminal is taken to have the size the editor was made for.
func NewSession(ed *editor.Editor, out io.Writer) *Session {
	return &Session{
		Editor:  ed,
		out:     out,
		painter: term.NewPainter(out),
	}
}

// Start takes over the terminal and paints the first screen.
func (s *Session) Start() error {
	if _, err := io.WriteString(s.out, term.Enter); err != nil {
		return err
	}
	return s.Paint()
}

// Stop gives the terminal back as it was before Start.
func (s *Session) Stop() error {
	_, err := io.WriteString(s.out, term.Leave)
	return err
}

// Input handles bytes that arrived from the keyboard.
func (s *Session) Input(b []byte) { s.keys(s.decoder.Feed(b)) }

// InputPending reports whether the input ended in the middle of something
// that could be either a whole key or the start of a longer one. If nothing
// more arrives shortly, the caller should call InputIdle.
func (s *Session) InputPending() bool { return s.decoder.Pending() }

// InputIdle says no more input arrived after InputPending reported true.
func (s *Session) InputIdle() { s.keys(s.decoder.Flush()) }

func (s *Session) keys(keys []input.Key) { s.Editor.HandleKeys(keys) }

// Progress returns a channel that is sent to when the editor, which has
// put off keys that it could not act on at once (see
// editor.Editor.Behind), may be able to act on them: the caller should
// then call CatchUp and paint. It is nil when there are no such keys.
func (s *Session) Progress() <-chan struct{} { return s.Editor.Progress() }

// CatchUp lets the editor act on keys that it has put off.
func (s *Session) CatchUp() { s.Editor.CatchUp() }

// Resize says the terminal has changed size and is now w columns by h
// rows. The next Paint writes the whole screen, also when that is the size
// it had: it may have been another in between, and what it showed then is
// not all there any more.
func (s *Session) Resize(w, h int) {
	s.Editor.Resize(w, h)
	s.painter.Forget()
}

// Paint brings the terminal up to date with the editor.
func (s *Session) Paint() error { return s.painter.Paint(s.Editor.Frame()) }

// Done reports whether the user has quit.
func (s *Session) Done() bool { return s.Editor.Done() }

// Host is the terminal the editor runs on, as Run needs it.
type Host struct {
	In  io.Reader
	Out io.Writer
	// Size returns the terminal's current size.
	Size func() (w, h int)
	// Resized receives a value each time the size may have changed.
	Resized <-chan os.Signal
	// Stop receives a signal when the program must end at once.
	Stop <-chan os.Signal
}

// ErrInputClosed is returned by Run when the keyboard input ends.
var ErrInputClosed = errors.New("terminal input closed")

// StoppedError is returned by Run when it ended because of a signal.
type StoppedError struct{ Signal os.Signal }

func (e *StoppedError) Error() string { return fmt.Sprintf("stopped by signal: %v", e.Signal) }

// escWait is how long a lone Esc byte is held to see whether it starts an
// arrow key or the like. Terminals send such sequences in one go, so this
// only has to cover delivery, not typing speed.
const escWait = 50 * time.Millisecond

// Run runs the editor on the host terminal until the user quits, which
// returns nil, or something outside ends it. The terminal's screen is given
// back in every case, including a panic.
func Run(ed *editor.Editor, host Host) (err error) {
	ed.Resize(host.Size())
	s := NewSession(ed, host.Out)
	defer func() {
		if stopErr := s.Stop(); err == nil {
			err = stopErr
		}
	}()
	if err := s.Start(); err != nil {
		return err
	}

	done := make(chan struct{})
	defer close(done)
	in := make(chan []byte)
	go func() {
		defer close(in)
		for {
			buf := make([]byte, 1024)
			n, err := host.In.Read(buf)
			if n > 0 {
				select {
				case in <- buf[:n]:
				case <-done:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	for !s.Done() {
		var idle <-chan time.Time
		if s.InputPending() {
			idle = time.After(escWait)
		}
		select {
		case b, ok := <-in:
			if !ok {
				return ErrInputClosed
			}
			s.Input(b)
		case <-s.Progress():
			s.CatchUp()
		case <-idle:
			s.InputIdle()
		case <-host.Resized:
			s.Resize(host.Size())
		case sig := <-host.Stop:
			return &StoppedError{Signal: sig}
		}
		if err := s.Paint(); err != nil {
			return err
		}
	}
	return nil
}
