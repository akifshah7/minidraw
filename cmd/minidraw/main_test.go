package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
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
	cmd := minidraw(t, args...)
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
		{[]string{"drawing.txt"}, "drawing.txt"},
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
