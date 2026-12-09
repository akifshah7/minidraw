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
