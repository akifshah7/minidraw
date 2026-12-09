package editor

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"minidraw/internal/cells"
	"minidraw/internal/diagram"
	"minidraw/internal/file"
	"minidraw/internal/input"
)

// Files is where the editor keeps drawings, by name. The errors say what
// went wrong without the name, which the editor puts in front.
type Files interface {
	// Read returns the drawing kept under name. described says that what
	// is kept there is not the drawing but a description that it was made
	// from (see file.Decode), which the drawing must not be saved over.
	Read(name string) (doc *diagram.Document, described bool, err error)
	// Write keeps doc under name, in place of what was there.
	Write(name string, doc *diagram.Document) error
	// Exists reports whether something is kept under name.
	Exists(name string) bool
	// WriteText keeps text under name, in place of what was there. It is
	// for what a drawing is exported as.
	WriteText(name string, text []byte) error
	// Same reports whether two names are names for one file.
	Same(a, b string) bool
}

// export is an export on its way to a file: which shapes it is of is the
// selection, or the whole drawing if nothing is selected.
type export struct {
	// active says that the name being typed, or asked about, is the name
	// of the file to export to.
	active bool
	// ascii is for the picture in ASCII characters.
	ascii bool
}

// after is what a save was asked for on the way to.
type after int

const (
	nothing after = iota
	thenQuit
	thenOpen
)

// filing is what the editor knows about the file of one drawing. The
// drawing being edited has one, and so has every drawing that undo can go
// back to from before another was opened.
type filing struct {
	// file is the name of the file the drawing is kept in, as it was given,
	// or "" while it has none.
	file string
	// onDisk says that the file was read or written here, so that it holds
	// this drawing and saving over it needs no question.
	onDisk bool
	// saved is the drawing as it was last saved or opened, in the form it
	// has in a file. The drawing has changes to lose while it differs.
	saved []byte
	// lastExport is the file this drawing was last exported to, which is
	// the name offered next time, and exported are all the files it was
	// exported to, which are replaced without a question.
	lastExport string
	exported   map[string]bool
}

// prompt is what is being typed in the status line: a file name, the
// spacing of the grid, or a command.
type prompt struct {
	buf []rune
	// pos is where the next character goes, as in typing.
	pos int
}

// SetFiles makes the editor keep its drawings in files instead of on disk.
func (e *Editor) SetFiles(files Files) { e.files = files }

// File returns the name of the file the drawing is kept in, or "" if it
// has none yet.
func (e *Editor) File() string { return e.file }

// Modified reports whether the drawing differs from the one last saved or
// opened, or from an empty one if it was neither.
//
// It compares the drawing with the saved one as they would be written,
// rather than keeping count of changes: every command that changes the
// drawing is covered without knowing about this, and a change that is taken
// back leaves nothing to save.
func (e *Editor) Modified() bool { return !bytes.Equal(e.doc.Encode(), e.saved) }

// Open makes the drawing in the named file the one being edited. If the
// file cannot be read as a drawing, the error says why and the drawing
// being edited stays as it is.
//
// A file that holds a description of a drawing opens as a new drawing,
// made from it, that has no file yet: its first save asks for a name, and
// asks again before it writes over the description. It has no changes to
// lose until something in it is changed, since it can be made again.
func (e *Editor) Open(name string) error {
	doc, described, err := e.files.Read(name)
	if err != nil {
		return err
	}
	e.doc = doc
	e.filing = &filing{file: name, onDisk: true, saved: doc.Encode()}
	if described {
		// The file holds what the drawing was made from, not the drawing.
		e.filing = &filing{saved: doc.Encode()}
	}
	e.mode, e.typing, e.grab, e.prompt, e.after, e.exp = Normal, typing{}, grab{}, prompt{}, nothing, export{}
	e.deselect()

	// The cursor starts on the top left corner of the drawing. The view
	// starts at the corner of the canvas if all of the drawing shows from
	// there, as it did when the drawing was begun, and otherwise where the
	// drawing is, since a screen of blank canvas would look like a file
	// with nothing in it.
	e.cursor, e.home, e.keep = diagram.Point{}, diagram.Point{}, fullMargins
	if shapes := doc.Shapes(); len(shapes) > 0 {
		all := diagram.Extent(shapes)
		e.cursor = diagram.Point{X: all.X, Y: all.Y}
		vw, vh := e.viewSize()
		if all.Right()+marginX >= vw {
			e.home.X = max(all.X-marginX, 0)
		}
		if all.Bottom()+marginY >= vh {
			e.home.Y = max(all.Y-marginY, 0)
		}
	}
	e.view = e.follow(e.home)
	e.msg = fmt.Sprintf("Opened %s: %s", shownName(name), shapeCount(doc))
	if described {
		e.msg = fmt.Sprintf("New drawing from %s: %s", shownName(name), shapeCount(doc))
	}
	if len(e.hist.steps) > 0 {
		// Opened from inside the editor, which undo takes back like any
		// other change: the drawing that was open is the step before. It
		// is a step even if the two drawings are the same, since they are
		// not in the same file. A drawing that the editor is started on
		// is where the history begins instead.
		e.record("opening "+shownName(name), true)
	}
	return nil
}

// NewFile names the file that the drawing being edited will be saved in.
// Nothing is written until it is saved.
func (e *Editor) NewFile(name string) {
	e.file, e.onDisk = name, false
	e.msg = fmt.Sprintf("New drawing: w saves it as %s", shownName(name))
}

// save writes the drawing to its file, asking for a name first if it has
// none.
func (e *Editor) save() {
	if e.file == "" {
		e.askName(SaveAs, "")
		return
	}
	e.saveUnder(e.file)
}

// open asks which file to open, after asking about the changes that
// opening it would lose.
func (e *Editor) open() {
	if e.Modified() {
		e.mode = ConfirmOpen
		return
	}
	e.askName(OpenFile, "")
}

// askName starts the typing of a file name, with name to start from. A
// name that the status line cannot show as it is, which only one given on
// the command line can be, is not offered: it could not be seen to be
// edited.
func (e *Editor) askName(mode Mode, name string) {
	if !utf8.ValidString(name) || strings.ContainsFunc(name, func(r rune) bool { return !cells.Narrow(r) }) {
		name = ""
	}
	e.prompt = prompt{buf: []rune(name), pos: len([]rune(name))}
	e.mode = mode
}

// leaveFiles goes back to Normal mode from a question or a file name
// without doing what was asked.
func (e *Editor) leaveFiles() {
	e.mode, e.prompt, e.target, e.after, e.exp = Normal, prompt{}, "", nothing, export{}
}

// saveUnder writes the drawing to the named file, which becomes its file.
// A file that is there already and is not the one the drawing came from is
// asked about first.
func (e *Editor) saveUnder(name string) {
	if (name != e.file || !e.onDisk) && e.files.Exists(name) {
		e.target, e.mode = name, ConfirmOverwrite
		return
	}
	e.write(name)
}

func (e *Editor) write(name string) {
	then := e.after
	e.leaveFiles()
	if err := e.files.Write(name, e.doc); err != nil {
		// Whatever the save was on the way to is off: the drawing is
		// still only here.
		e.refuse("Not saved: %s: %v", shownName(name), err)
		return
	}
	e.file, e.onDisk, e.saved = name, true, e.doc.Encode()
	e.wrote(name)
	e.msg = fmt.Sprintf("Saved %s: %s", shownName(name), shapeCount(e.doc))
	switch then {
	case thenQuit:
		e.quit = true
	case thenOpen:
		e.askName(OpenFile, "")
	}
}

// askToQuit quits, or asks first if that would lose changes.
func (e *Editor) askToQuit() {
	if e.Modified() {
		e.mode = ConfirmQuit
	} else {
		e.quit = true
	}
}

// questionKey handles the answer to a question: ConfirmQuit, ConfirmOpen or
// ConfirmOverwrite. Only the keys the question names do anything; every
// other key is a no.
func (e *Editor) questionKey(k input.Key) {
	yes := k.Is('y', 0) || k.Is('Y', 0)
	saveFirst := k.Is('w', 0) || k.Is('s', input.Ctrl)
	switch mode := e.mode; {
	case mode == ConfirmQuit && (yes || isInterrupt(k)):
		e.leaveFiles()
		e.quit = true
	case mode == ConfirmQuit && saveFirst:
		e.after = thenQuit
		e.save()
	case mode == ConfirmOpen && yes:
		e.askName(OpenFile, "")
	case mode == ConfirmOpen && saveFirst:
		e.after = thenOpen
		e.save()
	case mode == ConfirmOverwrite && yes && e.exp.active:
		e.writeExport(e.target)
	case mode == ConfirmOverwrite && yes:
		e.write(e.target)
	default:
		exporting := e.exp.active
		e.leaveFiles()
		switch {
		case mode == ConfirmOverwrite && exporting:
			e.msg = "Not exported"
		case mode == ConfirmOverwrite:
			e.msg = "Not saved"
		}
	}
}

// promptKey handles a key while a file name, a spacing or a command is
// being typed.
func (e *Editor) promptKey(k input.Key) {
	p := &e.prompt
	switch {
	case k.Code == input.Esc, isInterrupt(k):
		e.leaveFiles()
	case k.Code == input.Backspace && e.mode == Command && len(p.buf) == 0:
		// Taking out the colon itself, as in vim.
		e.leaveFiles()
	case k.Code == input.Enter:
		name := strings.TrimSpace(string(p.buf))
		switch {
		case e.mode == Command:
			e.leaveFiles()
			e.runCommand(name)
		case name == "":
			// Nothing to act on yet; Esc is the way out.
		case e.mode == SaveAs:
			e.saveUnder(name)
		case e.mode == ExportTo:
			e.exportTo(name)
		case e.mode == Spacing:
			e.leaveFiles()
			e.setSpacing(name)
		default:
			e.leaveFiles()
			if err := e.Open(name); err != nil {
				e.msg = fmt.Sprintf("Cannot open %s: %v", shownName(name), err)
			}
		}
	case k.Code == input.Backspace:
		if p.pos > 0 {
			p.buf = append(p.buf[:p.pos-1:p.pos-1], p.buf[p.pos:]...)
			p.pos--
		}
	case k.Code == input.Delete:
		if p.pos < len(p.buf) {
			p.buf = append(p.buf[:p.pos:p.pos], p.buf[p.pos+1:]...)
		}
	case k.Is('u', input.Ctrl):
		// Clears what is before the caret, which after W is the whole
		// of the old name.
		p.buf, p.pos = append([]rune(nil), p.buf[p.pos:]...), 0
	case k.Code == input.Left:
		p.pos = max(p.pos-1, 0)
	case k.Code == input.Right:
		p.pos = min(p.pos+1, len(p.buf))
	case k.Code == input.Home, k.Is('a', input.Ctrl):
		p.pos = 0
	case k.Code == input.End, k.Is('e', input.Ctrl):
		p.pos = len(p.buf)
	case k.Code == input.Rune && k.Mod == 0:
		p.insert(string(k.Rune))
	case k.Code == input.Paste:
		// A name is one line; what was copied with it is not part of it.
		line, _, _ := strings.Cut(strings.TrimLeft(pasted(k.Text), "\n"), "\n")
		p.insert(strings.TrimSpace(line))
	}
}

// insert puts s in at the caret, leaving out characters that the status
// line could not show in one cell each.
func (p *prompt) insert(s string) {
	for _, r := range s {
		if !cells.Narrow(r) {
			continue
		}
		next := make([]rune, 0, len(p.buf)+1)
		p.buf = append(append(append(next, p.buf[:p.pos]...), r), p.buf[p.pos:]...)
		p.pos++
	}
}

// asking reports whether something is being typed in the status line: a
// file name, the spacing of the grid, or a command.
func (e *Editor) asking() bool {
	return e.mode == SaveAs || e.mode == OpenFile || e.mode == ExportTo || e.mode == Spacing || e.mode == Command
}

// promptLine is the status line while a file name is being typed, and the
// column of the caret in it. What comes before the name gives way to it as
// the screen narrows or the name grows; a name wider than the screen shows
// the part the caret is in. A command keeps its colon in front of it for
// as long as both fit.
func (e *Editor) promptLine() (line []rune, caret int) {
	verb, label := "save", "Save as: "
	switch {
	case e.mode == OpenFile:
		verb, label = "open", "Open: "
	case e.mode == ExportTo && len(e.sel) > 0:
		verb, label = "export", "Export selection to: "
	case e.mode == ExportTo:
		verb, label = "export", "Export to: "
	case e.mode == Spacing:
		verb, label = "set", "Grid spacing, columns x rows: "
	}
	mode := " " + e.mode.String()
	p := &e.prompt
	leads := []string{
		mode + " │ Enter " + verb + "  Esc cancel │ " + label,
		mode + " │ " + label,
		" " + label,
		" ",
		"",
	}
	if e.mode == Command {
		leads = []string{
			mode + " │ Enter run  Esc cancel │ :",
			mode + " │ :",
			":",
			"",
		}
	}
	for _, lead := range leads {
		// One cell more than the name, for the caret after its end.
		if lead := []rune(lead); len(lead)+len(p.buf)+1 <= e.w {
			return append(lead, p.buf...), len(lead) + p.pos
		}
	}
	if e.w <= 0 {
		return nil, 0
	}
	start := max(p.pos-(e.w-1), 0)
	line = append(line, p.buf[start:min(start+e.w, len(p.buf))]...)
	if start > 0 && e.w >= 2 {
		line[0] = '…'
	}
	return line, p.pos - start
}

// question returns the wordings of the question being asked, fullest
// first.
func (e *Editor) question() []string {
	if e.mode == ConfirmOverwrite {
		name := shownName(e.target)
		return []string{
			name + " is already there. Overwrite it?  y overwrite  other keys stay",
			name + " is already there. Overwrite it?  y overwrite",
			"Overwrite " + name + "?  y overwrite",
			"Overwrite? y",
		}
	}
	if e.mode == ExportAs {
		what := "the drawing"
		if len(e.sel) > 0 {
			what = "the selection"
		}
		return []string{
			"Export " + what + " as text:  t as on screen  a in ASCII (+ - |)  other keys cancel",
			"Export " + what + " as text:  t as on screen  a in ASCII",
			"Export " + what + ":  t as on screen  a ASCII",
			"Export:  t text  a ASCII",
			"Export? t a",
		}
	}
	return hints[e.mode]
}

// export starts an export of the selection, or of the whole drawing if
// nothing is selected, by asking what kind of text it is to be.
func (e *Editor) export() {
	if e.canExport() {
		e.mode = ExportAs
	}
}

// canExport reports whether there is anything to export, and says so in
// the status line if there is not.
func (e *Editor) canExport() bool {
	if len(e.exportShapes()) == 0 {
		e.refuse("Nothing to export: the drawing is empty")
		return false
	}
	return true
}

// exportAs starts the export that t picks after E, as text the way it
// looks on screen, or the one that a picks, in ASCII: to the named file,
// or with the name asked for as it is there if none is given.
func (e *Editor) exportAs(ascii bool, name string) {
	if !e.canExport() {
		return
	}
	e.exp = export{active: true, ascii: ascii}
	if name == "" {
		e.askName(ExportTo, e.exportName())
		return
	}
	e.exportTo(name)
}

// exportShapes returns the shapes an export is of, bottom first.
func (e *Editor) exportShapes() []diagram.Shape {
	if len(e.sel) > 0 {
		return e.Selected()
	}
	return e.doc.Shapes()
}

// exportKey handles the answer to ExportAs and goes on to ask for the name
// of the file. Any key that is not a kind of text is a no.
func (e *Editor) exportKey(k input.Key) {
	text, ascii := k.Is('t', 0) || k.Is('T', 0), k.Is('a', 0) || k.Is('A', 0)
	if !text && !ascii {
		e.leaveFiles()
		return
	}
	e.exp = export{active: true, ascii: ascii}
	e.askName(ExportTo, e.exportName())
}

// exportName is the name offered for an export: the one used last or, the
// first time, the name of the drawing's file with .txt at its end.
func (e *Editor) exportName() string {
	if e.lastExport != "" || e.file == "" {
		return e.lastExport
	}
	name := strings.TrimSuffix(e.file, filepath.Ext(e.file)) + ".txt"
	if e.files.Same(name, e.file) {
		return ""
	}
	return name
}

// exportTo writes the export to the named file. A file that is there
// already is asked about first, unless this drawing was exported to it
// before, and the drawing's own file is never exported over.
func (e *Editor) exportTo(name string) {
	switch {
	case e.file != "" && e.files.Same(name, e.file):
		e.leaveFiles()
		e.refuse("Not exported: %s is the file of the drawing itself", shownName(name))
	case e.files.Exists(name) && !e.exported[name]:
		e.target, e.mode = name, ConfirmOverwrite
	default:
		e.writeExport(name)
	}
}

func (e *Editor) writeExport(name string) {
	shapes, ascii := e.exportShapes(), e.exp.ascii
	what := shapeCount(e.doc)
	if len(e.sel) > 0 {
		what = fmt.Sprintf("the selection, %d of %s", len(shapes), what)
	}
	if ascii {
		what += ", in ASCII"
	}
	e.leaveFiles()
	if err := e.files.WriteText(name, []byte(diagram.PlainText(shapes, ascii))); err != nil {
		e.refuse("Not exported: %s: %v", shownName(name), err)
		return
	}
	if e.exported == nil {
		e.exported = map[string]bool{}
	}
	e.lastExport, e.exported[name] = name, true
	e.wrote(name)
	e.msg = fmt.Sprintf("Exported to %s: %s", shownName(name), what)
}

// fileNote is what the status line says about the file: its name, with a
// star while the drawing has changes that are not in it. A drawing with no
// file has no note.
func (e *Editor) fileNote() string {
	if e.file == "" {
		return ""
	}
	name := clipName(filepath.Base(e.file), 24)
	if e.Modified() {
		name += "*"
	}
	return "  " + name
}

// shownName is a file name as messages show it.
func shownName(name string) string { return clipName(name, 40) }

// clipName makes a file name fit to show: characters the status line cannot
// show in one cell become ?, and of a name longer than limit the end is
// kept, which is the part that tells files apart.
func clipName(name string, limit int) string {
	rs := []rune(strings.ToValidUTF8(name, "?"))
	for i, r := range rs {
		if !cells.Narrow(r) {
			rs[i] = '?'
		}
	}
	if len(rs) > limit {
		rs = append([]rune{'…'}, rs[len(rs)-limit+1:]...)
	}
	return string(rs)
}

// shapeCount says how much is in a drawing, for a message.
func shapeCount(doc *diagram.Document) string {
	switch n := len(doc.Shapes()); n {
	case 0:
		return "no shapes"
	case 1:
		return "1 shape"
	default:
		return fmt.Sprintf("%d shapes", n)
	}
}

// disk is where drawings are kept unless SetFiles says otherwise.
var disk Files = file.Disk{}
