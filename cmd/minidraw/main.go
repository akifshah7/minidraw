// Command minidraw is a diagram editor for the terminal.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"syscall"

	"minidraw/internal/app"
	"minidraw/internal/diagram"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

const (
	// maxSide keeps sizes typed on the command line within reason.
	maxSide = 10000

	exitFailure = 1
	exitUsage   = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin, stdout, stderr *os.File) int {
	fs := flag.NewFlagSet("minidraw", flag.ContinueOnError)
	fs.SetOutput(stderr)
	canvas := fs.String("canvas", "400x200", "canvas size in cells, as `WIDTHxHEIGHT`")
	play := fs.String("play", "", "run without a terminal: press the `KEYS` in this script, print the final screen as text, and exit")
	size := fs.String("size", "80x24", "screen size for -play, as `WIDTHxHEIGHT`")
	cursor := fs.Bool("cursor", false, "with -play, show the cell the cursor is on as █ in the printed screen")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: minidraw [-canvas WIDTHxHEIGHT]")
		fmt.Fprintln(stderr, "       minidraw -play KEYS [-size WIDTHxHEIGHT] [-cursor] [-canvas WIDTHxHEIGHT]")
		fs.PrintDefaults()
		fmt.Fprintln(stderr, "\nIn a -play script ordinary characters are typed as they stand and other keys")
		fmt.Fprintln(stderr, "are named in angle brackets: <Right*12><S-Down><Enter><Esc><Resize 100x30>.")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return exitUsage
	}
	usage := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "minidraw: "+format+"\n", a...)
		return exitUsage
	}
	if fs.NArg() > 0 {
		return usage("unexpected argument %q", fs.Arg(0))
	}
	cw, ch, err := parseSize(*canvas)
	if err != nil {
		return usage("-canvas: %v", err)
	}
	doc := diagram.New(cw, ch)

	playing := false
	fs.Visit(func(f *flag.Flag) { playing = playing || f.Name == "play" })
	if playing {
		w, h, err := parseSize(*size)
		if err != nil {
			return usage("-size: %v", err)
		}
		screen, err := playScript(doc, *play, w, h)
		if err != nil {
			return usage("-play: %v", err)
		}
		if *cursor && screen.CursorShown {
			screen.Set(screen.CursorX, screen.CursorY, '█', 0)
		}
		io.WriteString(stdout, screen.Text())
		return 0
	}

	if err := interactive(doc, stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "minidraw: %v\n", err)
		var stopped *app.StoppedError
		if errors.As(err, &stopped) {
			if sig, ok := stopped.Signal.(syscall.Signal); ok {
				// The shell convention for a program ended by a signal.
				return 128 + int(sig)
			}
		}
		return exitFailure
	}
	return 0
}

func parseSize(s string) (w, h int, err error) {
	w, h, err = input.ParseSize(s)
	if err == nil && (w > maxSide || h > maxSide) {
		err = fmt.Errorf("size %q is larger than %dx%d", s, maxSide, maxSide)
	}
	return w, h, err
}

// playScript runs the editor on an emulated terminal and returns its final
// screen.
func playScript(doc *diagram.Document, script string, w, h int) (*term.Screen, error) {
	hl, err := app.NewHeadless(doc, w, h)
	if err != nil {
		return nil, err
	}
	if err := hl.Play(script); err != nil {
		return nil, err
	}
	return hl.Term.Screen(), nil
}

// interactive runs the editor on the terminal the program was started in.
// It returns nil when the user quits.
func interactive(doc *diagram.Document, stdin, stdout *os.File) error {
	if !term.IsTerminal(stdin) || !term.IsTerminal(stdout) {
		return errors.New("it is full-screen, so input and output must both be a terminal (use -play to run it without one)")
	}
	state, err := term.MakeRaw(stdin)
	if err != nil {
		return err
	}
	// Deferred rather than called at the end so that a panic also leaves the
	// terminal usable.
	defer state.Restore()

	resized := make(chan os.Signal, 1)
	term.NotifyResize(resized)
	stop := make(chan os.Signal, 1)
	term.NotifyStop(stop)

	return app.Run(doc, app.Host{
		In:  stdin,
		Out: stdout,
		Size: func() (int, int) {
			if w, h, ok := term.Size(stdout); ok {
				return w, h
			}
			return 80, 24
		},
		Resized: resized,
		Stop:    stop,
	})
}
