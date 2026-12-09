package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"minidraw/internal/term"
	"minidraw/internal/vt"
)

// terminal is the program running on a real pseudo-terminal, with a
// terminal emulator reading everything it writes. This is the one place the
// parts that need a real terminal are exercised: raw mode, the window size,
// the resize signal, and putting everything back on the way out.
type terminal struct {
	t      *testing.T
	master int // our end: what we write here, the program reads as keys
	slave  int // the program's end, kept open to inspect its settings
	// tty wraps slave. It is held here because an os.File closes its
	// descriptor when it is garbage collected.
	tty    *os.File
	cmd    *exec.Cmd
	exited chan struct{} // closed once the program has ended

	mu     sync.Mutex
	screen *vt.Terminal

	before syscall.Termios // the settings before the program started
}

type winsize struct{ Row, Col, Xpixel, Ypixel uint16 }

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

func startOnTerminal(t *testing.T, w, h int, args ...string) *terminal {
	t.Helper()
	master, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals here: %v", err)
	}
	var unlock int32
	var number uint32
	if err := ioctl(master, syscall.TIOCSPTLCK, unsafe.Pointer(&unlock)); err != nil {
		t.Fatal(err)
	}
	if err := ioctl(master, syscall.TIOCGPTN, unsafe.Pointer(&number)); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("/dev/pts/%d", number)
	slave, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}

	tm := &terminal{t: t, master: master, slave: slave, screen: vt.New(w, h), exited: make(chan struct{})}
	if err := ioctl(master, syscall.TIOCSWINSZ, unsafe.Pointer(&winsize{Row: uint16(h), Col: uint16(w)})); err != nil {
		t.Fatal(err)
	}
	tm.before = tm.settings()

	tm.tty = os.NewFile(uintptr(slave), name)
	tm.cmd = minidraw(t, args...)
	tm.cmd.Stdin, tm.cmd.Stdout, tm.cmd.Stderr = tm.tty, tm.tty, tm.tty
	// Its own session with the pseudo-terminal as controlling terminal, as
	// when started from a shell in a terminal window.
	tm.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := tm.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		tm.cmd.Wait()
		close(tm.exited)
	}()

	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		buf := make([]byte, 4096)
		for {
			n, err := syscall.Read(master, buf)
			if n > 0 {
				tm.mu.Lock()
				tm.screen.Write(buf[:n])
				tm.mu.Unlock()
			}
			if err == syscall.EINTR {
				continue
			}
			if err != nil || n == 0 {
				return
			}
		}
	}()

	t.Cleanup(func() {
		tm.cmd.Process.Kill()
		select {
		case <-tm.exited:
		case <-time.After(10 * time.Second):
			t.Error("the program could not be killed")
		}
		// With the program gone and our copy of its end closed, reading
		// our end fails, which ends the reader.
		tm.tty.Close()
		<-readerDone
		syscall.Close(master)
	})
	return tm
}

func (tm *terminal) settings() syscall.Termios {
	tm.t.Helper()
	var s syscall.Termios
	if err := ioctl(tm.slave, syscall.TCGETS, unsafe.Pointer(&s)); err != nil {
		tm.t.Fatal(err)
	}
	return s
}

func (tm *terminal) send(keys string) {
	tm.t.Helper()
	if _, err := syscall.Write(tm.master, []byte(keys)); err != nil {
		tm.t.Fatal(err)
	}
}

func (tm *terminal) resize(w, h int) {
	tm.t.Helper()
	tm.mu.Lock()
	tm.screen.Resize(w, h)
	tm.mu.Unlock()
	// Setting the size makes the kernel send the program SIGWINCH, exactly
	// as a terminal window being resized does.
	if err := ioctl(tm.master, syscall.TIOCSWINSZ, unsafe.Pointer(&winsize{Row: uint16(h), Col: uint16(w)})); err != nil {
		tm.t.Fatal(err)
	}
}

func (tm *terminal) waitFor(what string, cond func(*vt.Terminal) bool) {
	tm.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		tm.mu.Lock()
		ok, text := cond(tm.screen), tm.screen.Text()
		tm.mu.Unlock()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			tm.t.Fatalf("timed out waiting for %s; screen:\n%s", what, text)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (tm *terminal) waitForStatus(prefix string) {
	tm.t.Helper()
	tm.waitFor("a status line starting "+prefix, func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(scr.Row(scr.H-1), prefix)
	})
}

// waitForExit waits for the program to end, returns its exit code, and
// checks that it left the terminal as it found it.
func (tm *terminal) waitForExit() int {
	tm.t.Helper()
	select {
	case <-tm.exited:
	case <-time.After(15 * time.Second):
		tm.t.Fatal("the program did not exit")
	}
	if after := tm.settings(); after != tm.before {
		tm.t.Errorf("terminal settings were not put back:\n got %+v\nwant %+v", after, tm.before)
	}
	// The last of its output may still be on the way to the emulator.
	tm.waitFor("the shell's screen to come back", func(s *vt.Terminal) bool {
		return !s.AltScreen() && s.Screen().CursorShown && !s.BracketedPaste && !s.NoWrap && !s.Mouse && !s.MouseDrag && !s.MouseSGR
	})
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if u := tm.screen.Unhandled; len(u) > 0 {
		tm.t.Errorf("the program wrote escape codes the emulator does not know: %q", u)
	}
	return tm.cmd.ProcessState.ExitCode()
}

func isRaw(s syscall.Termios) bool {
	return s.Lflag&(syscall.ICANON|syscall.ECHO|syscall.ISIG) == 0
}

func TestOnARealTerminal(t *testing.T) {
	tm := startOnTerminal(t, 80, 24)
	if isRaw(tm.before) {
		t.Fatal("the new pseudo-terminal is already raw, so the test cannot tell what the program changes")
	}
	tm.waitForStatus(" NORMAL  0,0 │ b box")
	if !isRaw(tm.settings()) {
		t.Error("terminal is not in raw mode while the editor runs")
	}
	tm.mu.Lock()
	alt, paste, noWrap := tm.screen.AltScreen(), tm.screen.BracketedPaste, tm.screen.NoWrap
	mouse, mouseSGR := tm.screen.Mouse && tm.screen.MouseDrag, tm.screen.MouseSGR
	tm.mu.Unlock()
	if !alt || !paste || !noWrap {
		t.Errorf("alternate screen %v, bracketed paste %v, rows kept apart %v; want all on", alt, paste, noWrap)
	}
	if !mouse || !mouseSGR {
		t.Errorf("mouse reports of buttons and dragging %v, with the cell in digits %v; want both on", mouse, mouseSGR)
	}

	// A box: b, Shift-Right, two Downs, Enter, a label, Esc. The label has
	// an accent typed after its letter and characters two cells wide,
	// which arrive as several bytes each; then it is typed over.
	tm.send("b\x1b[1;2C\x1b[B\x1b[B\r日e\u0301 🚀\x1b")
	tm.waitFor("the box with a wide label", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "┌───────┐\n│日e\u0301 🚀 │\n└───────┘\n")
	})
	tm.send("e\x7f\x7f\x7f\x7fdb\x1b")
	tm.waitFor("the box", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "┌───────┐\n│  db   │\n└───────┘\n")
	})
	tm.waitForStatus(" NORMAL  8,2 │ ")

	// The window grows: the status line moves to the new last row and
	// nothing is left behind where it was.
	tm.resize(100, 30)
	tm.waitFor("the screen at 100x30", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(scr.Row(29), " NORMAL  8,2 │ ") && scr.Row(23) == "" && scr.Row(1) == "│  db   │"
	})
	// And shrinks to less than the box, leaving its corner by the cursor.
	tm.resize(6, 3)
	tm.waitFor("the screen at 6x3", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return scr.Row(2) == "NORMAL" && scr.Row(0) == "   │" && scr.Row(1) == "───┘" && scr.CursorX == 3 && scr.CursorY == 1
	})
	// Down to a single cell, which still shows the cursor.
	tm.resize(1, 1)
	tm.waitFor("the screen at 1x1", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return scr.Row(0) == "┘" && scr.CursorShown && scr.CursorX == 0 && scr.CursorY == 0
	})
	// Back at the first size the view is back where it was, too.
	tm.resize(80, 24)
	tm.waitFor("the screen back at 80x24", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(s.Text(), "┌───────┐\n│  db   │\n└───────┘\n") &&
			strings.HasPrefix(scr.Row(23), " NORMAL  8,2 │ b box") && scr.CursorX == 8 && scr.CursorY == 2
	})
	// A window that is smaller for a moment only, as one may be on its
	// way to half the screen, has cut off what did not fit. It is all
	// there again although the size is the one it was painted for.
	tm.resize(30, 10)
	tm.resize(80, 24)
	tm.waitFor("the whole screen at 80x24 again", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(s.Text(), "┌───────┐\n│  db   │\n└───────┘\n") &&
			strings.HasPrefix(scr.Row(23), " NORMAL  8,2 │ b box") && scr.At(79, 23).Style == term.Reverse &&
			scr.CursorX == 8 && scr.CursorY == 2
	})

	// Select the box, which gets its marks, and start moving it. Esc
	// on its own, with nothing after it, is the Esc key: the first puts the
	// box back, the second lets go of it.
	tm.send("s")
	tm.waitFor("the box selected", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "┌───◆───┐\n◆  db   ◆\n└───◆───┘\n")
	})
	tm.waitForStatus(" NORMAL  8,2  1 selected │ ")
	tm.send("m\x1b[C")
	tm.waitFor("the box moved", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), " ┌───◆───┐\n ◆  db   ◆\n └───◆───┘\n")
	})
	tm.waitForStatus(" MOVE  9,2  +1,+0 │ ")
	tm.send("\x1b")
	tm.waitForStatus(" NORMAL  8,2  1 selected │ ")
	tm.send("\x1b")
	tm.waitFor("the box as it was", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "┌───────┐\n│  db   │\n└───────┘\n")
	})
	tm.waitForStatus(" NORMAL  8,2 │ ")

	// A click on the top of the box, as the terminal reports it: the
	// button down and the button let go. It selects the box and takes
	// the cursor there.
	tm.send("\x1b[<0;5;1M\x1b[<0;5;1m")
	tm.waitFor("the box selected by a click", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(s.Text(), "┌───◆───┐\n◆  db   ◆\n└───◆───┘\n") && scr.CursorX == 4 && scr.CursorY == 0
	})
	tm.waitForStatus(" NORMAL  4,0  1 selected │ ")
	// A drag, as a terminal reports it: the button down, the cells the
	// mouse goes to, one of them twice, and the button let go. The box
	// goes along, and undo brings it back.
	tm.send("\x1b[<0;5;1M\x1b[<32;6;1M\x1b[<32;6;1M\x1b[<32;7;2M")
	tm.waitForStatus(" MOVE  6,1  +2,+1 │ ")
	tm.send("\x1b[<0;7;2m")
	tm.waitFor("the box dragged", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(s.Text(), "\n  ┌───◆───┐\n  ◆  db   ◆\n  └───◆───┘\n") && scr.CursorX == 6 && scr.CursorY == 1
	})
	tm.waitForStatus(" NORMAL  6,1  1 selected │ ")
	tm.send("u")
	tm.waitForStatus(" NORMAL  4,0  1 selected │ Undid move")
	// The same by the bottom right corner of the box, which resizes it.
	tm.send("\x1b[<0;9;3M\x1b[<32;10;3M\x1b[<32;11;4M")
	tm.waitForStatus(" RESIZE  10,3  11x4 │ ")
	tm.send("\x1b[<0;11;4m")
	tm.waitFor("the box resized", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasPrefix(s.Text(), "┌────◆────┐\n") && scr.CursorX == 10 && scr.CursorY == 3
	})
	tm.waitForStatus(" NORMAL  10,3  1 selected │ ")
	tm.send("u")
	tm.waitForStatus(" NORMAL  8,2  1 selected │ Undid resize")
	tm.send("\x1b")
	tm.waitForStatus(" NORMAL  8,2 │ ")

	tm.send("\x1b[Cl\x1b[C")
	tm.waitForStatus(" LINE  10,2 │ ")
	tm.send("\x1b")
	tm.waitForStatus(" NORMAL  10,2 │ ")

	// The Delete key deletes what is selected.
	tm.send("\x1b[Dl\x1b[C\rs")
	tm.waitForStatus(" NORMAL  10,2  1 selected │ ")
	tm.send("\x1b[3~")
	tm.waitForStatus(" NORMAL  10,2 │ Deleted line")

	// Ctrl-Z reaches the editor as a key, and undoes, instead of
	// stopping the program as it does in a shell; Ctrl-Y redoes.
	tm.send("\x1a")
	tm.waitForStatus(" NORMAL  10,2  1 selected │ Undid delete: U redoes it")
	tm.send("\x19")
	tm.waitForStatus(" NORMAL  10,2 │ Redid delete: u undoes it")
	tm.send("\x1b[D")
	tm.waitForStatus(" NORMAL  9,2 │ ")

	// Ctrl-C reaches the editor as a key instead of killing it.
	tm.send("\x03")
	tm.waitForStatus(" QUIT  9,2 │ ")
	tm.send("n")
	tm.waitForStatus(" NORMAL  9,2 │ ")

	tm.send("q")
	tm.waitForStatus(" QUIT  9,2 │ ")
	tm.send("y")
	if code := tm.waitForExit(); code != 0 {
		t.Errorf("exit code %d after quitting, want 0", code)
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if got := strings.TrimSpace(tm.screen.Text()); got != "" {
		t.Errorf("after quitting, the shell's screen shows:\n%s\nwant it untouched", got)
	}
}

// Killed from outside, the program still puts the terminal back.
func TestTerminalIsRestoredWhenKilled(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			tm := startOnTerminal(t, 80, 24)
			tm.waitForStatus(" NORMAL  0,0 │ ")
			tm.send("b\x1b[C\x1b[B")
			tm.waitForStatus(" BOX  1,1  2x2 │ ")
			if err := tm.cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if code, want := tm.waitForExit(), 128+int(sig); code != want {
				t.Errorf("exit code %d, want %d", code, want)
			}
			tm.waitFor("the reason on the shell's screen", func(s *vt.Terminal) bool {
				return strings.Contains(s.Text(), "minidraw: stopped by signal")
			})
		})
	}
}

// A drawing is saved on the way out, opened by the next run, changed and
// saved again; a file that is not a drawing is refused before the terminal
// is touched.
func TestFilesOnARealTerminal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db.mdr")

	tm := startOnTerminal(t, 80, 24, path)
	// The path is long, so the message leaves no room for the position.
	tm.waitForStatus(" NORMAL │ New drawing: w saves it as ")
	tm.send("b\x1b[1;2C\x1b[B\x1b[B\rdb\x1b")
	tm.waitForStatus(" NORMAL  8,2  db.mdr* │ ")
	// :q and Enter ask what q asks, and any key but y and w stays.
	tm.send(":q")
	tm.waitForStatus(" COMMAND │ Enter run  Esc cancel │ :q")
	tm.send("\r")
	tm.waitForStatus(" QUIT  8,2  db.mdr* │ Unsaved changes. Quit anyway?  y quit  w save first")
	tm.send("n")
	tm.waitForStatus(" NORMAL  8,2  db.mdr* │ ")
	tm.send("q")
	tm.waitForStatus(" QUIT  8,2  db.mdr* │ Unsaved changes. Quit anyway?  y quit  w save first")
	tm.send("w")
	if code := tm.waitForExit(); code != 0 {
		t.Errorf("exit code %d after saving on the way out, want 0", code)
	}
	want := "minidraw 1\ncanvas 400x200\n\nbox 1 at 0,0 size 9x3 label \"db\"\nend\n"
	if file, err := os.ReadFile(path); err != nil || string(file) != want {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, want)
	}

	tm = startOnTerminal(t, 80, 24, path)
	tm.waitFor("the box that was saved", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "┌───────┐\n│  db   │\n└───────┘\n")
	})
	tm.waitForStatus(" NORMAL  0,0  db.mdr │ Opened ")
	// Ctrl+S reaches the editor as a key: the terminal does not take it
	// as a request to stop the output.
	tm.send("2")
	tm.waitFor("the box with a double border", func(s *vt.Terminal) bool {
		return strings.HasPrefix(s.Text(), "╔═══◆═══╗\n")
	})
	tm.send("\x1b[C")
	tm.waitForStatus(" NORMAL  1,0  1 selected  db.mdr* │ ")
	tm.send("\x13")
	tm.waitForStatus(" NORMAL │ Saved ")
	tm.send("\x1b[D")
	tm.waitForStatus(" NORMAL  0,0  1 selected  db.mdr │ ")
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), "size 9x3 style double label") {
		t.Errorf("after Ctrl+S the file holds:\n%s", file)
	}
	// :w and Enter, as typed in vim, save as well. The cursor is on the
	// box, and the Enter does not go on to edit its label.
	tm.send("3")
	tm.waitForStatus(" NORMAL │ Rounded: ")
	tm.send(":w")
	tm.waitForStatus(" COMMAND │ Enter run  Esc cancel │ :w")
	tm.send("\r")
	tm.waitForStatus(" NORMAL │ Saved ")
	tm.send("\x1b[C")
	tm.waitForStatus(" NORMAL  1,0  1 selected  db.mdr │ ")
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), "size 9x3 style rounded label") {
		t.Errorf("after :w the file holds:\n%s", file)
	}
	// :wq saves and quits, and the terminal is given back as it is
	// after q.
	tm.send("4")
	tm.waitForStatus(" NORMAL │ Heavy: ")
	tm.send(":wq\r")
	if code := tm.waitForExit(); code != 0 {
		t.Errorf("exit code %d after :wq, want 0", code)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), "size 9x3 style heavy label") {
		t.Errorf("after :wq the file holds:\n%s", file)
	}

	// With everything saved, :q asks nothing.
	tm = startOnTerminal(t, 80, 24, path)
	tm.waitForStatus(" NORMAL  0,0  db.mdr │ Opened ")
	tm.send(":q\r")
	if code := tm.waitForExit(); code != 0 {
		t.Errorf("exit code %d after :q, want 0", code)
	}

	// :q! asks nothing either with a change that is not saved, and the
	// file is as it was.
	tm = startOnTerminal(t, 80, 24, path)
	tm.waitForStatus(" NORMAL  0,0  db.mdr │ Opened ")
	// :find takes the cursor back to the box.
	tm.send("\x1b[1;2C\x1b[B")
	tm.waitForStatus(" NORMAL  8,1  db.mdr │ ")
	tm.send(":find DB\r")
	tm.waitForStatus(` NORMAL  0,0  db.mdr │ Found "DB"`)
	// Then :w with a name, which saves the drawing in a file of that
	// name. That is its file from then on.
	other := filepath.Join(dir, "other.mdr")
	tm.send(":w " + other + "\r")
	tm.waitFor("the status line to say that other.mdr is saved", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasSuffix(scr.Row(scr.H-1), "other.mdr: 1 shape")
	})
	tm.send("\x1b[C")
	tm.waitForStatus(" NORMAL  1,0  other.mdr │ ")
	// :export with a name writes the picture.
	picture := filepath.Join(dir, "db.txt")
	tm.send(":export " + picture + "\r")
	tm.waitFor("the status line to say that db.txt is written", func(s *vt.Terminal) bool {
		scr := s.Screen()
		return strings.HasSuffix(scr.Row(scr.H-1), "db.txt: 1 shape")
	})
	if file, _ := os.ReadFile(picture); string(file) != "┏━━━━━━━┓\n┃  db   ┃\n┗━━━━━━━┛\n" {
		t.Errorf("after :export db.txt holds:\n%s", file)
	}
	tm.send("5")
	tm.waitForStatus(" NORMAL │ Dashed: ")
	tm.send(":q!\r")
	if code := tm.waitForExit(); code != 0 {
		t.Errorf("exit code %d after :q!, want 0", code)
	}
	for _, name := range []string{path, other} {
		if file, _ := os.ReadFile(name); !strings.Contains(string(file), "size 9x3 style heavy label") {
			t.Errorf("after :q! %s holds:\n%s", name, file)
		}
	}

	if err := os.WriteFile(path, []byte(want[:len(want)-9]), 0o644); err != nil {
		t.Fatal(err)
	}
	tm = startOnTerminal(t, 80, 24, path)
	if code := tm.waitForExit(); code != 1 {
		t.Errorf("exit code %d for a file cut short, want 1", code)
	}
	// The message is longer than the screen is wide, and where the
	// terminal breaks it depends on the name of the folder, which is
	// another one every time: between two words, or before the colon.
	// So it is looked for without its spaces and line breaks.
	solid := func(text string) string { return strings.Join(strings.Fields(text), "") }
	tm.waitFor("the reason on the shell's screen", func(s *vt.Terminal) bool {
		text := solid(s.Text())
		return strings.Contains(text, solid("minidraw: cannot open "+path+": line 4: not written out in full"))
	})
}
