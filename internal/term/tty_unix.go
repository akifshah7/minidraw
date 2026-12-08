//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package term

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"unsafe"
)

// State is a terminal's settings from before MakeRaw changed them.
type State struct {
	fd      uintptr
	termios syscall.Termios
}

// IsTerminal reports whether f is a terminal.
func IsTerminal(f *os.File) bool {
	var t syscall.Termios
	return ioctl(f.Fd(), ioctlGetTermios, unsafe.Pointer(&t)) == nil
}

// MakeRaw switches the terminal on f to raw mode: keys arrive one at a time
// as they are pressed, nothing is echoed, and Ctrl-C and the like arrive as
// bytes instead of signals.
func MakeRaw(f *os.File) (*State, error) {
	st := &State{fd: f.Fd()}
	if err := ioctl(st.fd, ioctlGetTermios, unsafe.Pointer(&st.termios)); err != nil {
		return nil, fmt.Errorf("cannot read the terminal settings of %s: %w", f.Name(), err)
	}
	raw := st.termios
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(st.fd, ioctlSetTermios, unsafe.Pointer(&raw)); err != nil {
		return nil, fmt.Errorf("cannot switch %s to raw mode: %w", f.Name(), err)
	}
	return st, nil
}

// Restore puts the terminal back the way MakeRaw found it.
func (st *State) Restore() error {
	return ioctl(st.fd, ioctlSetTermios, unsafe.Pointer(&st.termios))
}

// Size returns the terminal's size in columns and rows, or ok false if f is
// not a terminal or does not know its size.
func Size(f *os.File) (w, h int, ok bool) {
	var ws struct{ Row, Col, Xpixel, Ypixel uint16 }
	if err := ioctl(f.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, false
	}
	if ws.Col == 0 || ws.Row == 0 {
		return 0, 0, false
	}
	return int(ws.Col), int(ws.Row), true
}

// NotifyResize sends on ch whenever the terminal changes size.
func NotifyResize(ch chan<- os.Signal) { signal.Notify(ch, syscall.SIGWINCH) }

// NotifyStop sends on ch when the process is asked to end from outside: the
// terminal went away, or it was sent a termination or interrupt signal.
func NotifyStop(ch chan<- os.Signal) {
	signal.Notify(ch, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
}

func ioctl(fd, req uintptr, arg unsafe.Pointer) error {
	for {
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
		switch errno {
		case 0:
			return nil
		case syscall.EINTR:
			continue
		}
		return errno
	}
}
