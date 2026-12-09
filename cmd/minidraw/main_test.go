package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The tests run the real program as a separate process. Rather than build it
// somewhere, they start this test binary again with runMainEnv set, which
// makes it behave as minidraw.
const runMainEnv = "MINIDRAW_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// minidraw returns a command that runs the program with args. It is killed
// when the test ends, or after a minute, so it can never be left running.
func minidraw(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	cmd.Env = append(os.Environ(), runMainEnv+"=1")
	return cmd
}

// runProgram runs the program with no terminal and returns what it printed and its
// exit code.
func runProgram(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	return runProgramIn(t, "", args...)
}

// runProgramIn is runProgram with the program started in the folder dir, so
// that files can be named without their path.
func runProgramIn(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := minidraw(t, args...)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("minidraw %q: %v", args, err)
	}
	return out.String(), errOut.String(), cmd.ProcessState.ExitCode()
}

func TestPlayPrintsTheScreen(t *testing.T) {
	stdout, stderr, code := runProgram(t, "-size", "30x6", "-play", "b<Right*5><Down*2><Enter>hi<Esc>l<S-Right><Enter>")
	want := "┌────┐\n│ hi │\n└────┴────────\n\n\n NORMAL │ Attached to box \"hi\"\n"
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	// A box picked up and moved: the selection shows in the text as well.
	stdout, stderr, code = runProgram(t, "-size", "44x7", "-play", "b<Right*5><Down*2><Enter>hi<Esc>m<Right*3><Down>")
	want = "\n   ┌─◆──┐\n   ◆ hi ◆\n   └─◆──┘\n\n\n MOVE  8,3  +3,+1 │ Enter done  Esc put back\n"
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	// A box of each style, the heavy one selected: its marks leave its style
	// in view.
	script := "<Right*2><Down>"
	for i, name := range []string{"single", "double", "rounded", "heavy", "dashed"} {
		if i > 0 {
			script += "<Up*4><Right*3>"
		}
		script += "b<Right*10><Down*4><Enter>" + name + "<Esc>" + string(rune('1'+i))
	}
	stdout, stderr, code = runProgram(t, "-size", "80x9", "-play", script+"<Esc><Left*17><Up>s")
	want = strings.Join([]string{
		"",
		"  ┌─────────┐  ╔═════════╗  ╭─────────╮  ┏━━━━◆━━━━┓  ┌┄┄┄┄┄┄┄┄┄┐",
		"  │         │  ║         ║  │         │  ┃         ┃  ┆         ┆",
		"  │ single  │  ║ double  ║  │ rounded │  ◆  heavy  ◆  ┆ dashed  ┆",
		"  │         │  ║         ║  │         │  ┃         ┃  ┆         ┆",
		"  └─────────┘  ╚═════════╝  ╰─────────╯  ┗━━━━◆━━━━┛  └┄┄┄┄┄┄┄┄┄┘",
		"",
		"",
		" NORMAL  47,4  1 selected │ m move  r resize  d del  c copy  + dup  1-5 style",
		"",
	}, "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	// The default screen is 80 by 24, and an empty script is still a script.
	stdout, stderr, code = runProgram(t, "-play", "")
	lines := strings.Split(stdout, "\n")
	if code != 0 || stderr != "" || len(lines) != 25 || !strings.HasPrefix(lines[23], " NORMAL  0,0 │ b box") {
		t.Errorf("empty script: exit %d, stderr %q, %d lines, status %q", code, stderr, len(lines)-1, lines[min(23, len(lines)-1)])
	}

	// The canvas size is honoured: on a 6 by 2 canvas the cursor stops at 5,1.
	stdout, _, code = runProgram(t, "-canvas", "6x2", "-size", "20x4", "-play", "<S-Right*3><S-Down>")
	if want := "      ░░░░░░░░░░░░░░\n      ░░░░░░░░░░░░░░\n░░░░░░░░░░░░░░░░░░░░\n NORMAL  5,1\n"; stdout != want || code != 0 {
		t.Errorf("small canvas: exit %d, stdout:\n%s\nwant:\n%s", code, stdout, want)
	}
}

// -cursor marks the cell the cursor is on, which plain text cannot show.
func TestPlayCanMarkTheCursor(t *testing.T) {
	stdout, stderr, code := runProgram(t, "-size", "30x4", "-cursor", "-play", "thi<Esc><Right*4><Down>")
	want := "hi\n    █\n\n NORMAL  4,1 │ b l t e  q quit\n"
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
}

func TestBadArguments(t *testing.T) {
	tests := []struct {
		args    []string
		mention string
	}{
		{[]string{"-play", "<Bogus>"}, "<Bogus>"},
		{[]string{"-play", "a<Up"}, "no closing >"},
		{[]string{"-play", "", "-size", "80"}, "-size"},
		{[]string{"-play", "", "-size", "0x24"}, "-size"},
		{[]string{"-canvas", "big"}, "-canvas"},
		{[]string{"-canvas", "20000x20"}, "larger than"},
		{[]string{"-nope"}, "usage: minidraw"},
		{[]string{"a.mdr", "b.mdr"}, `unexpected argument "b.mdr": one file at a time`},
		{[]string{"a.mdr", "-size", "80x24"}, "options go before it"},
	}
	for _, tt := range tests {
		stdout, stderr, code := runProgram(t, tt.args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, tt.mention) {
			t.Errorf("minidraw %q: exit %d, stdout %q, stderr %q; want exit 2 and a message mentioning %q", tt.args, code, stdout, stderr, tt.mention)
		}
	}

	if _, stderr, code := runProgram(t, "-h"); code != 0 || !strings.Contains(stderr, "-play") {
		t.Errorf("minidraw -h: exit %d, stderr %q; want exit 0 and the usage", code, stderr)
	}
}

// Started without a terminal, the program says so and ends; it must not sit
// waiting for keys that cannot come.
func TestRefusesToRunWithoutATerminal(t *testing.T) {
	stdout, stderr, code := runProgram(t)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "terminal") || !strings.Contains(stderr, "-play") {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 1 and a message about needing a terminal", code, stdout, stderr)
	}
}

// joined draws two boxes with an arrow from the one to the other, attached
// at both ends, and leaves the cursor at 16,2.
const joined = "<Right*2><Down>b<Right*8><Down*2><Enter>a<Esc><Right*6><Up*2>b<Right*8><Down*2><Enter>b<Esc>" +
	"<Left*14><Up>l<Right*6><gt><Enter>"

const joinedFile = `minidraw 1
canvas 400x200

box 1 at 2,1 size 9x3 label "a"
box 2 at 16,1 size 9x3 label "b"
line 3 from 10,2 on box 1 to 16,2 on box 2 arrow
end
`

// canvasRows returns a printed screen without its status line.
func canvasRows(screen string) string {
	rows := strings.Split(strings.TrimSuffix(screen, "\n"), "\n")
	return strings.Join(rows[:len(rows)-1], "\n")
}

// A drawing is saved to the file named on the command line, and the next
// run opens it as it was.
func TestSavesToAndOpensTheFileNamed(t *testing.T) {
	dir := t.TempDir()
	const name = "joined.mdr"
	path := filepath.Join(dir, name)

	// The file is not there yet: a new drawing, saved under that name.
	stdout, stderr, code := runProgramIn(t, dir, "-size", "110x6", "-play", "", name)
	if want := " NORMAL  0,0  joined.mdr │ New drawing: w saves it as joined.mdr\n"; code != 0 || stderr != "" || !strings.HasSuffix(stdout, want) {
		t.Errorf("a new file: exit %d, stderr %q, stdout:\n%s\nwant the status line %q", code, stderr, stdout, want)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the file was made before anything was saved")
	}

	drawn, stderr, code := runProgramIn(t, dir, "-size", "110x6", "-play", joined+"w", name)
	want := strings.Join([]string{
		"",
		"  ┌───────┐     ┌───────┐",
		"  │   a   ├────►│   b   │",
		"  └───────┘     └───────┘",
		"",
		" NORMAL  16,2  joined.mdr │ Saved joined.mdr: 3 shapes",
		"",
	}, "\n")
	if drawn != want || stderr != "" || code != 0 {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, drawn, want)
	}
	file, err := os.ReadFile(path)
	if err != nil || string(file) != joinedFile {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, joinedFile)
	}

	// Opened again: the same picture, with the cursor on its corner.
	opened, stderr, code := runProgramIn(t, dir, "-size", "110x6", "-cursor", "-play", "", name)
	if code != 0 || stderr != "" || canvasRows(opened) != strings.Replace(canvasRows(drawn), "  ┌", "  █", 1) {
		t.Errorf("opened: exit %d, stderr %q, stdout:\n%s\nwant the canvas as it was drawn, with the cursor on the first corner:\n%s", code, stderr, opened, drawn)
	}
	if want := " NORMAL  2,1  joined.mdr │ Opened joined.mdr: 3 shapes\n"; !strings.HasSuffix(opened, want) {
		t.Errorf("opened, the status line is %q, want %q", opened[strings.LastIndex(opened[:len(opened)-1], "\n")+1:], want)
	}

	// Saved again without a change, the file is the same to the byte.
	if _, stderr, code := runProgramIn(t, dir, "-play", "w", name); code != 0 || stderr != "" {
		t.Errorf("saving again: exit %d, stderr %q", code, stderr)
	}
	if again, _ := os.ReadFile(path); string(again) != joinedFile {
		t.Errorf("saved again, the file holds:\n%s\nwant:\n%s", again, joinedFile)
	}

	// The line is still attached: the box it points at is moved, and the
	// line follows.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "110x8", "-play", "<Right*18><Down>sm<Right*4><Down*2><Enter><Esc>w", name)
	want = strings.Join([]string{
		"",
		"  ┌───────┐",
		"  │   a   ├────┐",
		"  └───────┘    │    ┌───────┐",
		"               └───►│   b   │",
		"                    └───────┘",
		"",
		" NORMAL  24,4  joined.mdr │ Saved joined.mdr: 3 shapes",
		"",
	}, "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), "line 3 from 10,2 on box 1 via 15,2 15,4 to 20,4 on box 2 arrow\n") {
		t.Errorf("after the move the file holds:\n%s", file)
	}

	// -canvas is for a new drawing. A file has its own.
	_, stderr, code = runProgramIn(t, dir, "-canvas", "50x20", "-play", "", name)
	if code != 2 || !strings.Contains(stderr, "has its own canvas, 400x200") {
		t.Errorf("-canvas with a file that is there: exit %d, stderr %q", code, stderr)
	}
	const small = "small.mdr"
	if _, stderr, code = runProgramIn(t, dir, "-canvas", "50x20", "-play", "thi<Esc>w", small); code != 0 || stderr != "" {
		t.Errorf("-canvas with a new file: exit %d, stderr %q", code, stderr)
	}
	if file, _ := os.ReadFile(filepath.Join(dir, small)); string(file) != "minidraw 1\ncanvas 50x20\n\ntext 1 at 0,0 \"hi\"\nend\n" {
		t.Errorf("small.mdr holds:\n%s", file)
	}
}

// Undo goes back past a save without touching the file, and then the
// drawing has changes that are not in it. A drawing that was opened is
// where undo stops.
func TestUndoWithAFileOnDisk(t *testing.T) {
	dir := t.TempDir()
	const name = "undone.mdr"
	path := filepath.Join(dir, name)

	stdout, stderr, code := runProgramIn(t, dir, "-size", "110x6", "-play", joined+"wu", name)
	want := strings.Join([]string{
		"",
		"  ┌───────┐     ┌───────┐",
		"  │   a   │     │   b   │",
		"  └───────┘     └───────┘",
		"",
		" NORMAL  10,2  undone.mdr* │ Undid new line: U redoes it",
		"",
	}, "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	if file, err := os.ReadFile(path); err != nil || string(file) != joinedFile {
		t.Fatalf("after the undo the file holds (%v):\n%s\nwant what was saved:\n%s", err, file, joinedFile)
	}

	// Opened from the command line, the drawing is the start of the
	// history: there is nothing to go back to before it.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "110x6", "-play", "u", name)
	if want := " NORMAL  2,1  undone.mdr │ Nothing to undo\n"; code != 0 || stderr != "" || !strings.HasSuffix(stdout, want) || !strings.Contains(stdout, "├────►│") {
		t.Errorf("undo in a drawing just opened: exit %d, stderr %q, stdout:\n%s\nwant the drawing and the status line %q", code, stderr, stdout, want)
	}

	// Two changes, undone and saved: the file is what it was, to the byte.
	if _, stderr, code := runProgramIn(t, dir, "-play", "<Right*2><Down>sm<Down*3><Enter>3uuw", name); code != 0 || stderr != "" {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if file, _ := os.ReadFile(path); string(file) != joinedFile {
		t.Errorf("after a move and a style that were undone, the file holds:\n%s\nwant:\n%s", file, joinedFile)
	}

	// Redo back to what was saved, and nothing is left to save.
	stdout, _, _ = runProgramIn(t, dir, "-size", "110x6", "-play", "3wuU", name)
	if want := " NORMAL  2,1  1 selected  undone.mdr │ Redid style change: u undoes it\n"; !strings.HasSuffix(stdout, want) {
		t.Errorf("after undo and redo the screen is:\n%s\nwant the status line %q", stdout, want)
	}
	if file, _ := os.ReadFile(path); !strings.Contains(string(file), "style rounded") {
		t.Errorf("the file holds:\n%s", file)
	}
}

// Groups and locks are in the file on disk, and are there again when the
// program is started on it.
func TestGroupsAndLocksOnDisk(t *testing.T) {
	dir := t.TempDir()
	const name = "grouped.mdr"
	path := filepath.Join(dir, name)

	// The three shapes are picked up by an area, grouped, locked and saved.
	stdout, stderr, code := runProgramIn(t, dir, "-size", "110x6", "-play", joined+"<Left*16><Up*2>v<Right*26><Down*4><Enter>gkw", name)
	if want := " NORMAL  26,4  grouped.mdr │ Saved grouped.mdr: 3 shapes\n"; code != 0 || stderr != "" || !strings.HasSuffix(stdout, want) {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant the status line %q", code, stderr, stdout, want)
	}
	const locked = `minidraw 2
canvas 400x200

box 1 at 2,1 size 9x3 label "a" locked
box 2 at 16,1 size 9x3 label "b" locked
line 3 from 10,2 on box 1 to 16,2 on box 2 arrow locked
group 4 of 1 2 3
end
`
	if file, err := os.ReadFile(path); err != nil || string(file) != locked {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, locked)
	}

	// Opened again, the group is locked: nothing picks it.
	stdout, _, _ = runProgramIn(t, dir, "-size", "110x6", "-play", "sm", name)
	if want := " NORMAL  2,1  grouped.mdr │ Box \"a\" is in a group that is locked: K unlocks it\n"; !strings.HasSuffix(stdout, want) {
		t.Errorf("s and m on the locked group: the screen is:\n%s\nwant the status line %q", stdout, want)
	}
	// Unlocked, it is moved as one, by any of its shapes.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "110x8", "-play", "K<Esc><Right*10><Down>sm<Down*2><Right*3><Enter>w", name)
	want := strings.Join([]string{
		"",
		"",
		"",
		"     ┌───◆───┐     ┌───◆───┐",
		"     ◆   a   ◆──◆─►◆   b   ◆",
		"     └───◆───┘     └───◆───┘",
		"",
		" NORMAL  15,4  3 selected  grouped.mdr │ Saved grouped.mdr: 3 shapes",
		"",
	}, "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	const moved = `minidraw 2
canvas 400x200

box 1 at 5,3 size 9x3 label "a"
box 2 at 19,3 size 9x3 label "b"
line 3 from 13,4 on box 1 to 19,4 on box 2 arrow
group 4 of 1 2 3
end
`
	if file, _ := os.ReadFile(path); string(file) != moved {
		t.Errorf("after the move the file holds:\n%s\nwant:\n%s", file, moved)
	}
	// The export is the picture, which groups and locks are no part of.
	stdout, stderr, code = runProgram(t, "-export", "ascii", path)
	if want := "+-------+     +-------+\n|   a   +---->|   b   |\n+-------+     +-------+\n"; stdout != want || stderr != "" || code != 0 {
		t.Errorf("-export: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	// Ungrouped, the file is one that an older minidraw reads.
	if _, stderr, code := runProgramIn(t, dir, "-play", "sGw", name); code != 0 || stderr != "" {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if file, _ := os.ReadFile(path); !strings.HasPrefix(string(file), "minidraw 1\n") || strings.Contains(string(file), "group") {
		t.Errorf("ungrouped, the file holds:\n%s", file)
	}
}

// A file that is not a whole drawing is refused with the reason and the
// line. The program does not start on it as if it were empty, and does not
// touch it.
func TestRefusesAFileThatIsNotADrawing(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name, content, mention string
	}{
		{"cut.mdr", joinedFile[:len(joinedFile)-30], "line 6: not written out in full"},
		{"cut-in-a-word.mdr", joinedFile[:len(joinedFile)-2], "line 7: not written out in full"},
		{"empty.mdr", "", "the file is empty"},
		{"notes.txt", "remember the milk\n", "line 1: not a minidraw drawing"},
		{"binary.mdr", "\x89PNG\r\n\x1a\n\x00\x00", "line 1: not a minidraw drawing"},
		{"newer.mdr", "minidraw 7\ncanvas 10x10\nend\n", "line 1: this is format 7, written by a newer minidraw"},
		{"typo.mdr", strings.Replace(joinedFile, "size 9x3", "size 9", 1), `line 4: expected the size of the box as WIDTHxHEIGHT, found "9"`},
		{"loose.mdr", strings.Replace(joinedFile, "from 10,2", "from 11,2", 1), "line 6: the start of line 3 is at 11,2, which is not on the border of box 1"},
	}
	for _, tt := range tests {
		name := filepath.Join(dir, tt.name)
		if err := os.WriteFile(name, []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		// With a script that would save: nothing may be saved over it.
		stdout, stderr, code := runProgramIn(t, dir, "-play", "tx<Esc>w", tt.name)
		if want := "minidraw: cannot open " + tt.name + ": "; code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) || !strings.Contains(stderr, tt.mention) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 1 and %q with %q", tt.name, code, stdout, stderr, want, tt.mention)
		}
		if strings.Count(stderr, "\n") != 1 {
			t.Errorf("%s: the error takes more than one line: %q", tt.name, stderr)
		}
		if now, _ := os.ReadFile(name); string(now) != tt.content {
			t.Errorf("%s was changed:\n%s", tt.name, now)
		}
	}

	_, stderr, code := runProgram(t, "-play", "", dir)
	if code != 1 || !strings.Contains(stderr, "it is a folder") {
		t.Errorf("a folder: exit %d, stderr %q", code, stderr)
	}
}

// Labels with quotes, backslashes, a line break, an accent typed after its
// letter and characters two cells wide go to the disk and come back: the
// file says what was typed, the drawing opens looking as it did, and saved
// under another name it is the same file to the byte.
func TestAwkwardLabelsOnDisk(t *testing.T) {
	const (
		acute = "\u0301"
		coder = "👩\u200d💻"
		heart = "\u2764\ufe0f"
	)
	dir := t.TempDir()
	keys := `<Right*2><Down>b<Right*15><Down*4><Enter>say "hi"<Enter>C:\temp\new<Esc><Esc>` +
		"<Right*11><Up*4>b<Right*13><Down*4><Enter>cafe" + acute + " 日本語<Enter>🚀 " + coder + heart + "<Esc><Esc>" +
		"<Left*24><Up*2>l<Right*11><gt><Enter>"
	drawn, stderr, code := runProgramIn(t, dir, "-size", "60x9", "-play", keys+"w", "a.mdr")
	want := strings.Join([]string{
		"",
		"  ┌──────────────┐          ┌────────────┐",
		`  │   say "hi"   │          │cafe` + acute + ` 日本語 │`,
		`  │ C:\temp\new  ├─────────►│  🚀 ` + coder + heart + `   │`,
		"  │              │          │            │",
		"  └──────────────┘          └────────────┘",
		"",
		"",
		" NORMAL  28,3  a.mdr │ Saved a.mdr: 3 shapes",
		"",
	}, "\n")
	if drawn != want || stderr != "" || code != 0 {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, drawn, want)
	}
	wantFile := "minidraw 1\ncanvas 400x200\n\n" +
		`box 1 at 2,1 size 16x5 label "say \"hi\"\nC:\\temp\\new"` + "\n" +
		`box 2 at 28,1 size 14x5 label "cafe` + acute + ` 日本語\n🚀 ` + coder + heart + `"` + "\n" +
		"line 3 from 17,3 on box 1 to 28,3 on box 2 arrow\n" +
		"end\n"
	file, err := os.ReadFile(filepath.Join(dir, "a.mdr"))
	if err != nil || string(file) != wantFile {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, wantFile)
	}

	opened, stderr, code := runProgramIn(t, dir, "-size", "60x9", "-play", "W<C-u>b.mdr<Enter>", "a.mdr")
	if code != 0 || stderr != "" || canvasRows(opened) != canvasRows(drawn) {
		t.Errorf("opened: exit %d, stderr %q, stdout:\n%s\nwant the canvas as it was drawn:\n%s", code, stderr, opened, drawn)
	}
	if again, err := os.ReadFile(filepath.Join(dir, "b.mdr")); err != nil || !bytes.Equal(again, file) {
		t.Errorf("saved again the file holds (%v):\n%s\nwant:\n%s", err, again, file)
	}

	// Exported, it is the picture that was on the screen, and in ASCII
	// the wide characters are where they were.
	box := []string{
		"┌──────────────┐          ┌────────────┐",
		`│   say "hi"   │          │cafe` + acute + ` 日本語 │`,
		`│ C:\temp\new  ├─────────►│  🚀 ` + coder + heart + `   │`,
		"│              │          │            │",
		"└──────────────┘          └────────────┘",
		"",
	}
	exported, stderr, code := runProgramIn(t, dir, "-export", "txt", "a.mdr")
	if want := strings.Join(box, "\n"); exported != want || stderr != "" || code != 0 {
		t.Errorf("exported: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, exported, want)
	}
	ascii := strings.NewReplacer("┌", "+", "┐", "+", "└", "+", "┘", "+", "├", "+", "─", "-", "│", "|", "►", ">").Replace(strings.Join(box, "\n"))
	exported, stderr, code = runProgramIn(t, dir, "-export", "ascii", "a.mdr")
	if exported != ascii || stderr != "" || code != 0 {
		t.Errorf("exported in ASCII: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, exported, ascii)
	}
}

// joinedText is the drawing of joined as -export writes it, and
// joinedASCII the same in ASCII.
const (
	joinedText  = "┌───────┐     ┌───────┐\n│   a   ├────►│   b   │\n└───────┘     └───────┘\n"
	joinedASCII = "+-------+     +-------+\n|   a   +---->|   b   |\n+-------+     +-------+\n"
)

// -export writes a drawing out as text with no screen and no terminal: to
// a file, in place of what it held, or to the standard output.
func TestExport(t *testing.T) {
	dir := t.TempDir()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if err := os.WriteFile(filepath.Join(dir, "joined.mdr"), []byte(joinedFile), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runProgramIn(t, dir, "-export", "txt", "joined.mdr", "out.txt")
	if code != 0 || stdout != "" || stderr != "" {
		t.Errorf("to a file: exit %d, stdout %q, stderr %q; want nothing said", code, stdout, stderr)
	}
	if got := read("out.txt"); got != joinedText {
		t.Errorf("out.txt holds:\n%s\nwant:\n%s", got, joinedText)
	}
	// Again, over the file that is there now, in ASCII.
	stdout, stderr, code = runProgramIn(t, dir, "-export", "ascii", "joined.mdr", "out.txt")
	if code != 0 || stdout != "" || stderr != "" || read("out.txt") != joinedASCII {
		t.Errorf("in ASCII: exit %d, stdout %q, stderr %q, out.txt:\n%s\nwant:\n%s", code, stdout, stderr, read("out.txt"), joinedASCII)
	}
	// To the standard output, with no OUT and with -.
	for _, args := range [][]string{{"-export", "txt", "joined.mdr"}, {"-export", "txt", "joined.mdr", "-"}} {
		stdout, stderr, code = runProgramIn(t, dir, args...)
		if code != 0 || stdout != joinedText || stderr != "" {
			t.Errorf("%q: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", args, code, stderr, stdout, joinedText)
		}
	}
	if got := read("joined.mdr"); got != joinedFile {
		t.Errorf("the drawing was changed:\n%s", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Errorf("the folder holds %d files, want the drawing and out.txt", len(entries))
	}

	// A drawing with nothing in it is an empty file, and a word about it.
	if err := os.WriteFile(filepath.Join(dir, "empty.mdr"), []byte("minidraw 1\ncanvas 40x10\nend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = runProgramIn(t, dir, "-export", "txt", "empty.mdr", "nothing.txt")
	if code != 0 || stdout != "" || !strings.Contains(stderr, "empty.mdr is a drawing with nothing in it") || read("nothing.txt") != "" {
		t.Errorf("an empty drawing: exit %d, stdout %q, stderr %q, file %q", code, stdout, stderr, read("nothing.txt"))
	}
}

// A file that is not a whole drawing is not exported: the error says what
// is wrong with it, and what was in OUT before is still there.
func TestExportRefusesABrokenDrawing(t *testing.T) {
	dir := t.TempDir()
	const kept = "what was here before\n"
	tests := []struct {
		name, content, mention string
	}{
		{"cut.mdr", joinedFile[:len(joinedFile)-30], "line 6: not written out in full"},
		{"empty.mdr", "", "the file is empty"},
		{"notes.txt", "remember the milk\n", "line 1: not a minidraw drawing"},
		{"typo.mdr", strings.Replace(joinedFile, "size 9x3", "size 9", 1), `line 4: expected the size of the box as WIDTHxHEIGHT, found "9"`},
		{"loose.mdr", strings.Replace(joinedFile, "from 10,2", "from 11,2", 1), "line 6: the start of line 3 is at 11,2, which is not on the border of box 1"},
		{"tab.mdr", strings.Replace(joinedFile, `"a"`, "\"a\tb\"", 1), `line 4: box 1: in its label, character '\t' cannot be shown`},
	}
	for _, tt := range tests {
		if err := os.WriteFile(filepath.Join(dir, tt.name), []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "out.txt"), []byte(kept), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, format := range []string{"txt", "ascii"} {
			stdout, stderr, code := runProgramIn(t, dir, "-export", format, tt.name, "out.txt")
			if want := "minidraw: cannot open " + tt.name + ": "; code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) || !strings.Contains(stderr, tt.mention) {
				t.Errorf("%s as %s: exit %d, stdout %q, stderr %q; want exit 1 and %q with %q", tt.name, format, code, stdout, stderr, want, tt.mention)
			}
			if strings.Count(stderr, "\n") != 1 {
				t.Errorf("%s: the error takes more than one line: %q", tt.name, stderr)
			}
			if now, _ := os.ReadFile(filepath.Join(dir, "out.txt")); string(now) != kept {
				t.Errorf("%s: out.txt now holds %q", tt.name, now)
			}
		}
		// To the standard output: nothing of a picture gets out.
		if stdout, _, code := runProgramIn(t, dir, "-export", "txt", tt.name); code != 1 || stdout != "" {
			t.Errorf("%s to the standard output: exit %d, stdout %q", tt.name, code, stdout)
		}
		if now, _ := os.ReadFile(filepath.Join(dir, tt.name)); string(now) != tt.content {
			t.Errorf("%s was changed:\n%s", tt.name, now)
		}
	}

	// No such drawing: it is not made, and neither is OUT.
	stdout, stderr, code := runProgramIn(t, dir, "-export", "txt", "nowhere.mdr", "new.txt")
	if code != 1 || stdout != "" || stderr != "minidraw: cannot open nowhere.mdr: no such file or directory\n" {
		t.Errorf("no such drawing: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for _, name := range []string{"nowhere.mdr", "new.txt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was made", name)
		}
	}

	// OUT that cannot be written.
	if err := os.WriteFile(filepath.Join(dir, "joined.mdr"), []byte(joinedFile), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = runProgramIn(t, dir, "-export", "txt", "joined.mdr", filepath.Join("no", "out.txt"))
	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "minidraw: cannot write "+filepath.Join("no", "out.txt")+": there is no folder") {
		t.Errorf("OUT in a folder that is not there: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestExportBadArguments(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "joined.mdr"), []byte(joinedFile), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		args    []string
		mention string
	}{
		{[]string{"-export", "svg", "joined.mdr"}, `"svg" is not a format (they are txt`},
		{[]string{"-export", "txt"}, "-export needs the drawing to export"},
		{[]string{"-export", "txt", "joined.mdr", "a.txt", "b.txt"}, `unexpected argument "b.txt"`},
		{[]string{"-export", "txt", "joined.mdr", "joined.mdr"}, "joined.mdr is the drawing itself"},
		{[]string{"-export", "ascii", "joined.mdr", filepath.Join(".", "joined.mdr")}, "is the drawing itself"},
		{[]string{"-export", "txt", "-play", "q", "joined.mdr"}, "does not go with -play"},
		{[]string{"-export", "txt", "-canvas", "10x10", "joined.mdr"}, "does not go with -canvas"},
		{[]string{"-export"}, "flag needs an argument"},
	}
	for _, tt := range tests {
		stdout, stderr, code := runProgramIn(t, dir, tt.args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, tt.mention) {
			t.Errorf("minidraw %q: exit %d, stdout %q, stderr %q; want exit 2 and a message mentioning %q", tt.args, code, stdout, stderr, tt.mention)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "joined.mdr")); string(got) != joinedFile {
		t.Errorf("the drawing was changed:\n%s", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("the folder holds %d files, want only the drawing", len(entries))
	}
}

// A ragged row in a file on disk is tidied and saved, and tidied, undone
// and saved, which leaves the file as it was.
func TestTidyOnDisk(t *testing.T) {
	dir := t.TempDir()
	const name = "row.mdr"
	path := filepath.Join(dir, name)
	const ragged = `minidraw 1
canvas 400x200

box 1 at 2,2 size 9x4 label "web"
box 2 at 15,3 size 11x5 label "api"
box 3 at 33,1 size 9x5 label "queue"
box 4 at 50,3 size 8x4 label "db"
line 5 from 10,4 on box 1 to 15,4 on box 2 arrow
line 6 from 25,4 on box 2 to 33,4 on box 3 arrow
line 7 from 41,4 on box 3 to 50,4 on box 4 arrow
end
`
	if err := os.WriteFile(path, []byte(ragged), 0o644); err != nil {
		t.Fatal(err)
	}
	// An area round all of it, then the tops in line, one size, and evenly
	// spread.
	const tidy = "v<Right*60><Down*9><Enter>TtTsTa"
	stdout, stderr, code := runProgramIn(t, dir, "-size", "80x14", "-play", tidy+"<Esc>w", name)
	want := strings.Join([]string{
		"",
		"  ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐",
		"  │         ├────►│         │     │         ├────►│         │",
		"  │   web   │     │   api   ├────►│  queue  │     │   db    │",
		"  │         │     │         │     │         │     │         │",
		"  └─────────┘     └─────────┘     └─────────┘     └─────────┘",
		"", "", "", "", "", "", "",
		" NORMAL  62,10  row.mdr │ Saved row.mdr: 7 shapes",
		"",
	}, "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	const neat = `minidraw 1
canvas 400x200

box 1 at 2,1 size 11x5 label "web"
box 2 at 18,1 size 11x5 label "api"
box 3 at 34,1 size 11x5 label "queue"
box 4 at 50,1 size 11x5 label "db"
line 5 from 12,2 on box 1 to 18,2 on box 2 arrow
line 6 from 28,3 on box 2 to 34,3 on box 3 arrow
line 7 from 44,2 on box 3 to 50,2 on box 4 arrow
end
`
	if file, err := os.ReadFile(path); err != nil || string(file) != neat {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, neat)
	}

	// The same from the start, with each of the three undone before the
	// drawing is saved under another name: that file is the ragged row
	// again, to the byte.
	if err := os.WriteFile(path, []byte(ragged), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = runProgramIn(t, dir, "-size", "80x10", "-play", tidy+"uuuW.was<Enter>", name)
	if !strings.HasSuffix(stdout, "│ Saved row.mdr.was: 7 shapes\n") || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s", code, stderr, stdout)
	}
	if file, err := os.ReadFile(path + ".was"); err != nil || string(file) != ragged {
		t.Errorf("tidied and undone, the file holds (%v):\n%s\nwant:\n%s", err, file, ragged)
	}
}

// The grid, the guides and the rulers through the program itself and a
// file on disk: a box drawn with the grid on lands on the grid and on a
// guide, the file keeps the grid and the guide, the drawing comes back
// with them, and a move goes to the next line with the grid on and to the
// next cell with it off.
func TestGridAndGuidesOnDisk(t *testing.T) {
	dir := t.TempDir()
	const name = "plan.mdr"
	path := filepath.Join(dir, name)
	// A grid of 8x4, on, the rulers, a guide on column 20, and a box begun
	// at 5,3: it starts on 8,4, and two steps right and one down take its
	// other corner to column 16, then to the guide, and to row 8.
	const draw = "#s<C-u>8x4<Enter>#g#u<Right*20>#c<Left*15><Down*3>b<Right*2><Down><Enter>api<Esc>"
	stdout, stderr, code := runProgramIn(t, dir, "-size", "50x14", "-play", draw+"w", name)
	picture := []string{
		"    0    ╷    10   ╷    ▼    ╷    30   ╷    40   ╷",
		"  0 ·       ·       ·   ┊   ·       ·       ·",
		"  1                     ┊",
		"  2                     ┊",
		"  3                     ┊",
		"  4 ·       ┌───────────┐   ·       ·       ·",
		"  5         │           │",
		"  6         │    api    │",
		"  7         │           │",
		"  8 ·       └───────────┘   ·       ·       ·",
		"  9                     ┊",
		" 10                     ┊",
		" 11                     ┊",
	}
	want := strings.Join(append(picture, " NORMAL  20,8  plan.mdr │ Saved plan.mdr: 1 shape", ""), "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	const saved = `minidraw 3
canvas 400x200
grid 8x4 on
ruler on
guide column 20

box 1 at 8,4 size 13x5 label "api"
end
`
	if file, err := os.ReadFile(path); err != nil || string(file) != saved {
		t.Fatalf("the file holds (%v):\n%s\nwant:\n%s", err, file, saved)
	}

	// Opened again, it is all there.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "50x14", "-play", "", name)
	want = strings.Join(append(picture, " NORMAL  8,4  plan.mdr │ Opened plan.mdr: 1 shape", ""), "\n")
	if stdout != want || stderr != "" || code != 0 {
		t.Errorf("opened again: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	// A step right with the grid on is 8 columns, to the next line; the
	// same key with the grid off is one. Then the guide is taken away,
	// which is undone before the drawing is saved.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "50x14", "-play", "sm<Right><Enter>#gm<Right><Enter><Right*3>#cuw", name)
	if !strings.HasSuffix(stdout, "│ Saved plan.mdr: 1 shape\n") || stderr != "" || code != 0 {
		t.Errorf("moved: exit %d, stderr %q, stdout:\n%s", code, stderr, stdout)
	}
	moved := strings.NewReplacer("grid 8x4 on", "grid 8x4 off", "at 8,4", "at 17,4").Replace(saved)
	if file, err := os.ReadFile(path); err != nil || string(file) != moved {
		t.Errorf("moved, the file holds (%v):\n%s\nwant:\n%s", err, file, moved)
	}
}

// A file that holds a diagram written in the text language opens as a new
// drawing of its boxes. The file is left as it was written: the drawing is
// saved under a name of its own, and is exported without being saved at
// all.
func TestOpensADescription(t *testing.T) {
	dir := t.TempDir()
	const text = "# the shop\nbox web \"Web shop\"\nbox api \"API\\nserver\"\n\nbox db   # labelled with its name\n\nweb -> api\napi -> db\n"
	if err := os.WriteFile(filepath.Join(dir, "shop.txt"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	picture := strings.Join([]string{
		"",
		"  ┌──────────┐",
		"  │ Web shop │",
		"  └────┬─────┘",
		"       │",
		"       │",
		"       │",
		"       ▼",
		"   ┌────────┐",
		"   │  API   │",
		"   │ server │",
		"   └───┬────┘",
		"       │",
		"       │",
		"       │",
		"       ▼",
		"     ┌────┐",
		"     │ db │",
		"     └────┘",
		"",
	}, "\n")

	stdout, stderr, code := runProgramIn(t, dir, "-size", "60x20", "-play", "", "shop.txt")
	if want := picture + " NORMAL  2,1 │ New drawing from shop.txt: 5 shapes\n"; code != 0 || stderr != "" || stdout != want {
		t.Errorf("exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	// w asks for a name, and the description is not the file it writes.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "60x20", "-play", "wshop.mdr<Enter>", "shop.txt")
	if want := picture + " NORMAL  2,1  shop.mdr │ Saved shop.mdr: 5 shapes\n"; code != 0 || stderr != "" || stdout != want {
		t.Errorf("saving: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}
	const saved = "minidraw 1\ncanvas 400x200\n\n" +
		"box 1 at 2,1 size 12x3 label \"Web shop\"\n" +
		"box 2 at 3,8 size 10x4 label \"API\\nserver\"\n" +
		"box 3 at 5,16 size 6x3 label \"db\"\n" +
		"line 4 from 7,3 on box 1 to 7,8 on box 2 arrow\n" +
		"line 5 from 7,11 on box 2 to 7,16 on box 3 arrow\nend\n"
	if got := read("shop.mdr"); got != saved {
		t.Errorf("shop.mdr holds:\n%s\nwant:\n%s", got, saved)
	}
	stdout, _, _ = runProgramIn(t, dir, "-size", "60x20", "-play", "", "shop.mdr")
	if got := canvasRows(stdout) + "\n"; got != picture {
		t.Errorf("shop.mdr opens as:\n%s\nwant:\n%s", got, picture)
	}
	// Under the name of the description it asks first.
	stdout, stderr, code = runProgramIn(t, dir, "-size", "80x7", "-play", "wshop.txt<Enter>", "shop.txt")
	if want := " SAVE  2,1 │ shop.txt is already there. Overwrite it?  y overwrite\n"; code != 0 || stderr != "" || !strings.HasSuffix(stdout, want) {
		t.Errorf("saving over the description: exit %d, stderr %q, stdout:\n%s\nwant the status line %q", code, stderr, stdout, want)
	}

	// Straight to a picture, with no editor in between.
	const ascii = `+----------+
| Web shop |
+----+-----+
     |
     |
     |
     v
 +--------+
 |  API   |
 | server |
 +---+----+
     |
     |
     |
     v
   +----+
   | db |
   +----+
`
	stdout, stderr, code = runProgramIn(t, dir, "-export", "ascii", "shop.txt")
	if code != 0 || stderr != "" || stdout != ascii {
		t.Errorf("-export ascii: exit %d, stderr %q, stdout:\n%s\nwant:\n%s", code, stderr, stdout, ascii)
	}
	stdout, stderr, code = runProgramIn(t, dir, "-export", "txt", "shop.txt", "shop.out")
	if want := strings.TrimSpace(strings.ReplaceAll(picture, "\n  ", "\n")) + "\n"; code != 0 || stderr != "" || stdout != "" || read("shop.out") != want {
		t.Errorf("-export txt: exit %d, stderr %q, stdout %q, shop.out:\n%s\nwant:\n%s", code, stderr, stdout, read("shop.out"), want)
	}
	_, stderr, code = runProgramIn(t, dir, "-export", "txt", "shop.txt", "./shop.txt")
	if code != 2 || !strings.Contains(stderr, "export it to another file") {
		t.Errorf("-export over the description: exit %d, stderr %q", code, stderr)
	}

	// The canvas is not the description's to have, nor the command
	// line's to give.
	_, stderr, code = runProgramIn(t, dir, "-canvas", "100x50", "-play", "", "shop.txt")
	if want := "minidraw: -canvas is for a new drawing that is empty: the one made from the description in shop.txt has a canvas of 400x200\n"; code != 2 || stderr != want {
		t.Errorf("-canvas: exit %d, stderr %q, want %q", code, stderr, want)
	}

	if got := read("shop.txt"); got != text {
		t.Errorf("the description was changed:\n%s", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 3 {
		t.Errorf("the folder holds %d files, want the description, shop.mdr and shop.out", len(entries))
	}
}

// A description with a mistake in it is not opened and not exported: the
// error names the line, in one line, and nothing is written.
func TestRefusesABrokenDescription(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name, content, mention string
	}{
		{"twice.txt", "box a\nbox b\nbox a \"again\"\n", `line 3: there is a box "a" on line 1 already`},
		{"arrow.txt", "box a\nbox b\na -> c\n", `line 3: there is no box "c": a box that an arrow names has a line of its own, box c`},
		{"joined.txt", "box a\nbox b\na->b\n", `line 3: "a->b" is one word: an arrow has a space on either side of it, as in  web -> api`},
		{"back.txt", "box a\nbox b\na <- b\n", `line 3: expected a box (box NAME) or an arrow (NAME -> NAME), found "a"`},
		{"name.txt", "box api.server\n", `line 1: "api.server" cannot be the name of a box: a name is made of letters, digits, _ and - and begins with a letter or _`},
		{"label.txt", "box a \"A\n", `line 1: the text that starts with "A has no closing "`},
		{"comments.txt", "# to do\n", "a description with no box in it"},
		{"headless.mdr", strings.TrimPrefix(joinedFile, "minidraw 1\n"), `line 1: not a minidraw drawing or a description of one: it begins with neither "minidraw 1" nor "box" nor an arrow`},
	}
	for _, tt := range tests {
		name := filepath.Join(dir, tt.name)
		if err := os.WriteFile(name, []byte(tt.content), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"-play", "tx<Esc>wout.mdr<Enter>", tt.name}, {"-export", "txt", tt.name, "out.txt"}} {
			stdout, stderr, code := runProgramIn(t, dir, args...)
			if want := "minidraw: cannot open " + tt.name + ": " + tt.mention; code != 1 || stdout != "" || !strings.HasPrefix(stderr, want) || strings.Count(stderr, "\n") != 1 {
				t.Errorf("%q: exit %d, stdout %q, stderr %q; want exit 1 and one line that starts with %q", args, code, stdout, stderr, want)
			}
		}
		if now, _ := os.ReadFile(name); string(now) != tt.content {
			t.Errorf("%s was changed:\n%s", tt.name, now)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != len(tests) {
		t.Errorf("the folder holds %d files, want the %d that were refused and nothing written", len(entries), len(tests))
	}
}
