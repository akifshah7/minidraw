//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package term

import (
	"errors"
	"os"
	"os/signal"
)

// State is a terminal's settings from before MakeRaw changed them.
type State struct{}

// IsTerminal cannot tell on this system and says no.
func IsTerminal(f *os.File) bool { return false }

// MakeRaw is not available on this system, so the editor can only run
// headless here.
func MakeRaw(f *os.File) (*State, error) {
	return nil, errors.New("full-screen terminals are not supported on this system")
}

// Restore does nothing.
func (st *State) Restore() error { return nil }

// Size never knows the terminal's size on this system.
func Size(f *os.File) (w, h int, ok bool) { return 0, 0, false }

// NotifyResize never sends, since the size is unknown on this system.
func NotifyResize(ch chan<- os.Signal) {}

// NotifyStop sends on ch when the process is interrupted.
func NotifyStop(ch chan<- os.Signal) { signal.Notify(ch, os.Interrupt) }
