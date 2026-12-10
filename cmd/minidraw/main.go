// Command minidraw is a diagram editor for the terminal.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"syscall"

	"minidraw/internal/app"
	"minidraw/internal/diagram"
	"minidraw/internal/editor"
	"minidraw/internal/file"
	"minidraw/internal/input"
	"minidraw/internal/term"
)

// version is the release this is. It is what -version prints, and the
// first line of -h.
const version = "1.0.0"

const (
	// maxSide keeps sizes typed on the command line within reason.
	maxSide = diagram.MaxSide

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
	export := fs.String("export", "", "write the drawing in FILE out as text and exit, without a screen: `FORMAT` is txt for the drawing as it looks on screen, or ascii for the same with + - | for borders and lines and > < ^ v for arrow heads")
	commands := fs.String("run", "", "run the commands in the file `COMMANDS` on the drawing in FILE and exit, without a screen: the commands typed after : in the editor, one to a line, such as  export ascii flow.txt  (- reads them from the standard input)")
	overwrite := fs.Bool("overwrite", false, "with -run, let the commands write over files that are there already")
	sayVersion := fs.Bool("version", false, "print which minidraw this is, as  minidraw "+version+",  and exit")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "minidraw "+version+", a diagram editor for the terminal")
		fmt.Fprintln(stderr, "\nusage: minidraw [-canvas WIDTHxHEIGHT] [FILE]")
		fmt.Fprintln(stderr, "       minidraw -play KEYS [-size WIDTHxHEIGHT] [-cursor] [-canvas WIDTHxHEIGHT] [FILE]")
		fmt.Fprintln(stderr, "       minidraw -export FORMAT FILE [OUT]")
		fmt.Fprintln(stderr, "       minidraw -run COMMANDS [-overwrite] FILE")
		fmt.Fprintln(stderr, "       minidraw -version")
		fs.PrintDefaults()
		fmt.Fprintln(stderr, "\nFILE is the drawing to open. If there is no such file yet, it is the name")
		fmt.Fprintln(stderr, "that a new drawing is saved under. FILE can also be a diagram written as")
		fmt.Fprintln(stderr, "text, a line such as  box api \"API server\"  for each box and one such as")
		fmt.Fprintln(stderr, "web -> api  for each arrow: it opens as a new drawing of those boxes and")
		fmt.Fprintln(stderr, "arrows, and is itself left as it is.")
		fmt.Fprintln(stderr, "\nWith -export, OUT is the file to write, in place of what it held. Without")
		fmt.Fprintln(stderr, "OUT, or with - for it, the text goes to the standard output.")
		fmt.Fprintln(stderr, "\nWith -run, COMMANDS is a text file of the commands of the editor's command")
		fmt.Fprintln(stderr, "line, w, w NAME, q, q!, wq, export [txt|ascii] NAME and find TEXT, one to a")
		fmt.Fprintln(stderr, "line, with or without the colon. Lines that begin with # are remarks. It")
		fmt.Fprintln(stderr, "stops at the first command that cannot be carried out, with exit status 1.")
		fmt.Fprintln(stderr, "A command that would ask something is one of those, and so is one that")
		fmt.Fprintln(stderr, "would write over a file, unless -overwrite is given.")
		fmt.Fprintln(stderr, "\nIn a -play script ordinary characters are typed as they stand and other keys")
		fmt.Fprintln(stderr, "are named in angle brackets: <Right*12><S-Down><Enter><Esc><Resize 100x30>.")
		fmt.Fprintln(stderr, "A click of the mouse is <Click 12,5>, the column and the row on the screen,")
		fmt.Fprintln(stderr, "and a drag is <Press 12,5><Drag 14,6><Release 14,6>.")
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
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if *sayVersion {
		for _, other := range []string{"play", "size", "cursor", "canvas", "export", "run", "overwrite"} {
			if given[other] {
				return usage("-version says which minidraw this is and exits: it does not go with -%s", other)
			}
		}
		if fs.NArg() > 0 {
			return usage("-version says which minidraw this is and exits: it opens no file, so %q has no place after it", fs.Arg(0))
		}
		fmt.Fprintln(stdout, "minidraw "+version)
		return 0
	}
	if given["export"] {
		for _, other := range []string{"play", "size", "cursor", "canvas", "run", "overwrite"} {
			if given[other] {
				return usage("-export writes a file and exits: it does not go with -%s", other)
			}
		}
		return exportFile(*export, fs.Args(), stdout, stderr, usage)
	}
	if given["run"] {
		for _, other := range []string{"play", "size", "cursor", "canvas"} {
			if given[other] {
				return usage("-run runs commands on a drawing and exits: it does not go with -%s", other)
			}
		}
		return runCommands(*commands, *overwrite, fs.Args(), stdin, stdout, stderr, usage)
	}
	if given["overwrite"] {
		return usage("-overwrite is for the commands of -run")
	}
	if fs.NArg() > 1 {
		return usage("unexpected argument %q: one file at a time, and options go before it", fs.Arg(1))
	}
	name := fs.Arg(0)
	cw, ch, err := parseSize(*canvas)
	if err != nil {
		return usage("-canvas: %v", err)
	}
	playing, canvasGiven := given["play"], given["canvas"]

	// The screen size comes first: where the view starts on a drawing that
	// is opened depends on how much of it the screen shows.
	w, h := 80, 24
	if playing {
		if w, h, err = parseSize(*size); err != nil {
			return usage("-size: %v", err)
		}
	} else {
		if !term.IsTerminal(stdin) || !term.IsTerminal(stdout) {
			fmt.Fprintln(stderr, "minidraw: it is full-screen, so input and output must both be a terminal (use -play to run it without one)")
			return exitFailure
		}
		if tw, th, ok := term.Size(stdout); ok {
			w, h = tw, th
		}
	}

	ed := editor.New(diagram.New(cw, ch), w, h)
	if name != "" {
		// A file that is there is opened or, if it is not a whole
		// drawing or a description of one, refused here, before the
		// screen is taken over. It is never taken for an empty one.
		switch err := ed.Open(name); {
		case errors.Is(err, os.ErrNotExist):
			ed.NewFile(name)
		case err != nil:
			fmt.Fprintf(stderr, "minidraw: cannot open %s: %v\n", name, err)
			return exitFailure
		case canvasGiven && ed.File() == "":
			// Opened, and in no file: made from a description.
			b := ed.Doc().Bounds()
			return usage("-canvas is for a new drawing that is empty: the one made from the description in %s has a canvas of %dx%d", name, b.W, b.H)
		case canvasGiven:
			b := ed.Doc().Bounds()
			return usage("-canvas is for a new drawing: %s has its own canvas, %dx%d", name, b.W, b.H)
		}
	}

	if playing {
		screen, err := playScript(ed, *play)
		if err != nil {
			return usage("-play: %v", err)
		}
		if *cursor && screen.CursorShown {
			screen.Set(screen.CursorX, screen.CursorY, '█', 0)
		}
		io.WriteString(stdout, screen.Text())
		return 0
	}

	if err := interactive(ed, stdin, stdout); err != nil {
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

// exportFile writes the drawing in the file args[0], or the one that the
// description in it is of, as text, to the file args[1] or to the standard
// output. It needs no terminal. A file that is neither a whole drawing nor
// a description is refused, and then nothing is written.
func exportFile(format string, args []string, stdout, stderr *os.File, usage func(string, ...any) int) int {
	if format != "txt" && format != "ascii" {
		return usage("-export: %q is not a format (they are txt, for text as it looks on screen, and ascii)", format)
	}
	switch len(args) {
	case 0:
		return usage("-export needs the drawing to export: minidraw -export %s FILE [OUT]", format)
	case 1, 2:
	default:
		return usage("unexpected argument %q: -export takes the drawing and one file to write", args[2])
	}
	name, out := args[0], ""
	if len(args) == 2 && args[1] != "-" {
		out = args[1]
	}
	var disk file.Disk
	if out != "" && disk.Same(name, out) {
		return usage("%s is the drawing itself: export it to another file", out)
	}
	doc, _, err := disk.Read(name)
	if err != nil {
		fmt.Fprintf(stderr, "minidraw: cannot open %s: %v\n", name, err)
		return exitFailure
	}
	text := diagram.PlainText(doc.Shapes(), format == "ascii")
	if out == "" {
		out = "the standard output"
		var pathErr *iofs.PathError
		if _, err = io.WriteString(stdout, text); errors.As(err, &pathErr) {
			err = pathErr.Err // what went wrong, without "write /dev/stdout"
		}
	} else {
		err = disk.WriteText(out, []byte(text))
	}
	if err != nil {
		fmt.Fprintf(stderr, "minidraw: cannot write %s: %v\n", out, err)
		return exitFailure
	}
	if text == "" {
		fmt.Fprintf(stderr, "minidraw: %s is a drawing with nothing in it, and so is the export\n", name)
	}
	return 0
}

// runCommands runs the commands in the file script, or on the standard
// input if that is -, on the drawing in the file args[0], or on the one
// that the description in it is of. It needs no terminal. What the status
// line would say after each command goes to the standard output. The first
// command that is not carried out ends it, with the line and the reason.
func runCommands(script string, overwrite bool, args []string, stdin, stdout, stderr *os.File, usage func(string, ...any) int) int {
	switch len(args) {
	case 0:
		return usage("-run needs the drawing to run the commands on: minidraw -run COMMANDS FILE")
	case 1:
	default:
		return usage("unexpected argument %q: -run takes one drawing, and options go before it", args[1])
	}
	name := args[0]
	from, shown := stdin, "the standard input"
	if script != "-" {
		f, err := os.Open(script)
		if err != nil {
			var pathErr *iofs.PathError
			if errors.As(err, &pathErr) {
				err = pathErr.Err // what went wrong, without "open" and the name again
			}
			fmt.Fprintf(stderr, "minidraw: cannot read the commands in %s: %v\n", script, err)
			return exitFailure
		}
		defer f.Close()
		from, shown = f, script
	}
	// The screen is never shown; its size only says where the view is.
	ed := editor.New(diagram.New(1, 1), 80, 24)
	if err := ed.Open(name); err != nil {
		// A drawing that is not there is not begun, as it is in the
		// editor: there is nothing in it to run a command on.
		fmt.Fprintf(stderr, "minidraw: cannot open %s: %v\n", name, err)
		return exitFailure
	}
	err := app.Commands(ed, from, stdout, overwrite)
	var failed *app.CommandError
	switch {
	case errors.As(err, &failed):
		fmt.Fprintf(stderr, "minidraw: %s: line %d: %v\n", shown, failed.Line, failed.Err)
		return exitFailure
	case err != nil:
		fmt.Fprintf(stderr, "minidraw: %s: %v\n", shown, err)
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
func playScript(ed *editor.Editor, script string) (*term.Screen, error) {
	hl, err := app.NewHeadless(ed)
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
func interactive(ed *editor.Editor, stdin, stdout *os.File) error {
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

	return app.Run(ed, app.Host{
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
