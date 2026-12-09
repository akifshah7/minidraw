package diagram

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"minidraw/internal/cells"
)

// A drawing is kept in a file as text, one shape to a line, in the order
// the shapes are drawn:
//
//	minidraw 1
//	canvas 400x200
//
//	box 1 at 2,1 size 14x5 style double label "api\nserver"
//	box 2 at 30,2 size 12x5 label "db"
//	line 3 from 15,3 on box 1 via 22,3 22,4 to 30,4 on box 2 arrow
//	text 4 at 4,8 "calls the \"db\""
//	end
//
// Positions are column,row and sizes are WIDTHxHEIGHT, as in the status
// line. The number after the kind is the shape's ID, which is what "on box"
// names. Everything a shape has that is not on its line has the value a new
// shape has: a single border, no label, no arrow head, a free end.
//
// An attached end is written as the box alone. The side it is on and how
// far along follow from where the end is and which way the line leaves it,
// so a file cannot say one thing with its numbers and another with its
// words. Decode refuses an end that is not on the border of its box.
//
// A shape that is locked has "locked" as the last word of its line. After
// the shapes comes a line for each group, with its own number and the
// numbers of what is in it, shapes and other groups:
//
//	text 4 at 4,8 "calls the \"db\"" locked
//	group 5 of 1 2 3
//	group 7 of 5 6
//
// A file that has either is format 2, and its first line says so; a
// drawing with no group and no lock is written as format 1, as it always
// was, so that an older minidraw still reads it.
//
// The grid and the guides come after the canvas, before the shapes: the
// spacing of the grid as COLUMNSxROWS and whether it is on, whether the
// rulers show, and a line for each guide:
//
//	canvas 400x200
//	grid 4x2 on
//	ruler on
//	guide column 20
//	guide row 12
//
// A drawing that has any of them is format 3. One whose grid is as it is
// in a new drawing, off and 4x2 with no rulers, and that has no guides
// has none of these lines and is written as format 1 or 2.
//
// The last line is "end". A file without it was not written out in full,
// and is refused instead of being opened with the shapes it happens to
// hold.

// MaxSide is the largest width or height a canvas can have.
const MaxSide = 10000

const (
	formatName = "minidraw"
	// formatVersion is the newest format there is: the one that has a
	// grid and guides. formatGroups has groups and locks and no more, and
	// formatPlain has none of these.
	formatVersion = 3
	formatGroups  = 2
	formatPlain   = 1
	formatEnd     = "end"

	// maxDigits keeps every number in a file far inside an int.
	maxDigits = 9
)

// FormatError says what is wrong with a file that is not a drawing Decode
// can read.
type FormatError struct {
	// Line is the line of the file the trouble is on, counted from 1, or 0
	// if it is with the file as a whole.
	Line int
	Msg  string
}

func (e *FormatError) Error() string {
	if e.Line == 0 {
		return e.Msg
	}
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}

// Encode returns the drawing as the text of a file. The same drawing always
// gives the same text, and Decode gives the drawing back from it.
func (d *Document) Encode() []byte {
	var b bytes.Buffer
	groups := members(d.shapes)
	version := formatPlain
	if len(groups) > 0 || slices.ContainsFunc(d.shapes, Shape.Locked) {
		version = formatGroups
	}
	plain := Grid{X: DefaultGridX, Y: DefaultGridY}
	if d.grid != plain || len(d.guides[Across])+len(d.guides[Down]) > 0 {
		version = formatVersion
	}
	fmt.Fprintf(&b, "%s %d\ncanvas %dx%d\n", formatName, version, d.w, d.h)
	if g := d.grid; g.On || g.X != plain.X || g.Y != plain.Y {
		state := "off"
		if g.On {
			state = "on"
		}
		fmt.Fprintf(&b, "grid %dx%d %s\n", g.X, g.Y, state)
	}
	if d.grid.Ruler {
		b.WriteString("ruler on\n")
	}
	for _, at := range d.guides[Across] {
		fmt.Fprintf(&b, "guide column %d\n", at)
	}
	for _, at := range d.guides[Down] {
		fmt.Fprintf(&b, "guide row %d\n", at)
	}
	b.WriteByte('\n')
	for _, s := range d.shapes {
		switch s := s.(type) {
		case *Box:
			fmt.Fprintf(&b, "box %d at %d,%d size %dx%d", s.id, s.Rect.X, s.Rect.Y, s.Rect.W, s.Rect.H)
			if s.Style != Single {
				fmt.Fprintf(&b, " style %s", s.Style)
			}
			if s.Label != "" {
				fmt.Fprintf(&b, " label %s", quote(s.Label))
			}
		case *Line:
			fmt.Fprintf(&b, "line %d", s.id)
			for i, p := range s.Points {
				switch last := len(s.Points) - 1; {
				case i == 0:
					fmt.Fprintf(&b, " from %d,%d%s", p.X, p.Y, encodeEnd(s.Ends[0]))
				case i == last:
					fmt.Fprintf(&b, " to %d,%d%s", p.X, p.Y, encodeEnd(s.Ends[1]))
				case i == 1:
					fmt.Fprintf(&b, " via %d,%d", p.X, p.Y)
				default:
					fmt.Fprintf(&b, " %d,%d", p.X, p.Y)
				}
			}
		case *Text:
			fmt.Fprintf(&b, "text %d at %d,%d %s", s.id, s.At.X, s.At.Y, quote(s.Content))
		}
		if s.Locked() {
			b.WriteString(" locked")
		}
		b.WriteByte('\n')
	}
	// The groups, and what is in each, in the order of their numbers.
	var ids []ID
	for g := range groups {
		ids = append(ids, g)
	}
	slices.Sort(ids)
	for _, g := range ids {
		fmt.Fprintf(&b, "group %d of", g)
		in := slices.Clone(groups[g])
		slices.Sort(in)
		for _, m := range in {
			fmt.Fprintf(&b, " %d", m)
		}
		b.WriteByte('\n')
	}
	b.WriteString(formatEnd + "\n")
	return b.Bytes()
}

func encodeEnd(e End) string {
	s := ""
	if e.Attach.Box != 0 {
		s = fmt.Sprintf(" on box %d", e.Attach.Box)
	}
	if e.Arrow {
		s += " arrow"
	}
	return s
}

// quote writes a label or a text between double quotes on one line: a new
// line becomes \n, and a quote or a backslash gets a backslash before it.
func quote(s string) string { return `"` + quoter.Replace(s) + `"` }

var quoter = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)

// Decode reads a drawing from the text of a file. It returns a FormatError
// if the text is not a whole, valid drawing: a file is either opened as it
// was saved or not at all.
func Decode(data []byte) (*Document, error) {
	lines := strings.Split(string(bytes.TrimPrefix(data, []byte("\ufeff"))), "\n")
	var used []int // the lines with something on them, counted from 0
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
		if lines[i] != "" {
			used = append(used, i)
		}
	}
	fail := func(i int, format string, a ...any) (*Document, error) {
		return nil, &FormatError{Line: i + 1, Msg: fmt.Sprintf(format, a...)}
	}
	if len(used) == 0 {
		return nil, &FormatError{Msg: "the file is empty"}
	}

	// What kind of file it is comes before whether it is whole, so that a
	// file that was never a drawing is not called a half-written one.
	first := used[0]
	version, ok := strings.CutPrefix(lines[first], formatName+" ")
	if !ok {
		return fail(first, "not a minidraw drawing: its first line is not %q", fmt.Sprintf("%s %d", formatName, formatPlain))
	}
	switch v, ok := number(strings.TrimSpace(version)); {
	case !ok || v < 1:
		return fail(first, "not a minidraw drawing: %q is not a format number", clipWord(version))
	case v > formatVersion:
		return fail(first, "this is format %d, written by a newer minidraw; this one reads up to format %d", v, formatVersion)
	}
	last := used[len(used)-1]
	if lines[last] != formatEnd || len(used) < 2 {
		return fail(last, "not written out in full: the file stops here, before its last line, %q", formatEnd)
	}
	for _, i := range used {
		if !utf8.ValidString(lines[i]) {
			return fail(i, "this line is not text (not valid UTF-8)")
		}
	}

	body := used[1 : len(used)-1]
	if len(body) == 0 {
		return fail(last, `expected the canvas size, such as "canvas 400x200", before %q`, formatEnd)
	}
	p, err := newLineParser(lines[body[0]], body[0])
	if err != nil {
		return nil, err
	}
	if err := p.want("canvas"); err != nil {
		return nil, err
	}
	w, h, err := p.size("the canvas size")
	if err != nil {
		return nil, err
	}
	if w > MaxSide || h > MaxSide {
		return nil, p.errf("a canvas of %dx%d is larger than %dx%d", w, h, MaxSide, MaxSide)
	}
	if err := p.done(); err != nil {
		return nil, err
	}

	d := New(w, h)
	r := reader{doc: d, at: map[ID]placed{}}
	for _, i := range body[1:] {
		if lines[i] == formatEnd {
			return fail(i, "%q is not the last line: there is more on line %d", formatEnd, used[indexOf(used, i)+1]+1)
		}
		p, err := newLineParser(lines[i], i)
		if err != nil {
			return nil, err
		}
		if set, err := r.setting(p); err != nil {
			return nil, err
		} else if set {
			continue
		}
		if err := r.shape(p); err != nil {
			return nil, err
		}
	}
	if err := r.attach(); err != nil {
		return nil, err
	}
	if err := r.group(); err != nil {
		return nil, err
	}
	return d, nil
}

func indexOf(list []int, v int) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return -1
}

// reader builds a document from the lines of a file.
type reader struct {
	doc *Document
	// at says where in the file each shape read so far is.
	at map[ID]placed
	// ends are the line ends that name a box, to be attached when all the
	// boxes have been read: a line may come before its box.
	ends []pendingEnd
	// groups are the groups read so far, to be made when all the shapes
	// have been read, and grouped says where each of them is.
	groups  []pendingGroup
	grouped map[ID]int
	// gridAt and rulerAt are the lines that say what the grid is and
	// whether the rulers show, counted from 1, or 0 if there is none yet.
	gridAt, rulerAt int
}

type pendingGroup struct {
	id ID
	in []ID
	at int // the line of the file, counted from 0
}

type placed struct {
	shape Shape
	line  int // counted from 0
}

type pendingEnd struct {
	line *Line
	end  int
	box  ID
	at   int // the line of the file, counted from 0
}

// setting reads a line that is about the grid: its spacing and whether it
// is on, whether the rulers show, or where a guide is. It reports whether
// the line was one of those.
func (r *reader) setting(p *lineParser) (bool, error) {
	onOff := func() (bool, error) {
		switch {
		case p.accept("on"):
			return true, p.done()
		case p.accept("off"):
			return false, p.done()
		}
		return false, p.errf(`expected "on" or "off", found %s`, p.found())
	}
	switch {
	case p.accept("grid"):
		if r.gridAt != 0 {
			return true, p.errf(`there is a "grid" on line %d already`, r.gridAt)
		}
		r.gridAt = p.line + 1
		x, y, ok := 0, 0, false
		if word, isWord := p.word(); isWord {
			if x, y, ok = twoNumbers(word, "x"); !ok {
				p.next--
			}
		}
		if !ok {
			return true, p.errf(`expected the spacing of the grid as COLUMNSxROWS, such as "%dx%d", found %s`, DefaultGridX, DefaultGridY, p.found())
		}
		if x < 1 || y < 1 || x > MaxSpacing || y > MaxSpacing {
			return true, p.errf("a grid of %dx%d cannot be: %v", x, y, ErrSpacing)
		}
		on, err := onOff()
		r.doc.grid.X, r.doc.grid.Y, r.doc.grid.On = x, y, on
		return true, err
	case p.accept("ruler"):
		if r.rulerAt != 0 {
			return true, p.errf(`there is a "ruler" on line %d already`, r.rulerAt)
		}
		r.rulerAt = p.line + 1
		on, err := onOff()
		r.doc.grid.Ruler = on
		return true, err
	case p.accept("guide"):
		axis, what := Across, "column"
		switch {
		case p.accept("column"):
		case p.accept("row"):
			axis, what = Down, "row"
		default:
			return true, p.errf(`expected "column" or "row", found %s`, p.found())
		}
		at, err := p.number("the number of the " + what)
		if err != nil {
			return true, err
		}
		added, err := r.doc.AddGuide(axis, at)
		switch {
		case err != nil:
			return true, p.errf("a guide on %s %d is off the canvas, whose last %s is %d", what, at, what, r.doc.size(axis)-1)
		case !added:
			return true, p.errf("there is a guide on %s %d already", what, at)
		}
		return true, p.done()
	}
	return false, nil
}

// shape reads one shape and adds it to the document.
func (r *reader) shape(p *lineParser) error {
	kind, ok := p.word()
	if !ok {
		return p.errf(`expected "box", "line", "text", "group", "grid", "ruler" or "guide", found %s`, p.found())
	}
	switch kind {
	case "box", "line", "text", "group":
	default:
		return p.errf(`expected "box", "line", "text", "group", "grid", "ruler" or "guide", found %q`, clipWord(kind))
	}
	n, err := p.number("the number of the " + kind)
	if err != nil {
		return err
	}
	if n < 1 {
		return p.errf("a %s cannot have the number 0", kind)
	}
	id := ID(n)
	name := fmt.Sprintf("%s %d", kind, id)
	if was, ok := r.at[id]; ok {
		return p.errf("%s: the number %d is already used on line %d", name, id, was.line+1)
	}
	if was, ok := r.grouped[id]; ok {
		return p.errf("%s: the number %d is already used on line %d", name, id, was+1)
	}
	if kind == "group" {
		g := pendingGroup{id: id, at: p.line}
		if err := p.want("of"); err != nil {
			return err
		}
		for first := true; first || p.next < len(p.toks); first = false {
			m, err := p.number("the number of a shape or group in the group")
			if err != nil {
				return err
			}
			g.in = append(g.in, ID(m))
		}
		if r.grouped == nil {
			r.grouped = map[ID]int{}
		}
		r.groups, r.grouped[id] = append(r.groups, g), p.line
		r.doc.lastID = max(r.doc.lastID, id)
		return nil
	}

	var s Shape
	d := r.doc
	switch kind {
	case "box":
		b := &Box{id: id}
		s = b
		if err := p.want("at"); err != nil {
			return err
		}
		at, err := p.point("the position of the box")
		if err != nil {
			return err
		}
		if err := p.want("size"); err != nil {
			return err
		}
		w, h, err := p.size("the size of the box")
		if err != nil {
			return err
		}
		b.Rect = Rect{X: at.X, Y: at.Y, W: w, H: h}
		if p.accept("style") {
			style, ok := p.word()
			if !ok {
				return p.errf("expected a style after %q, found %s", "style", p.found())
			}
			if b.Style, ok = styleNamed(style); !ok {
				return p.errf("%s: %q is not a style (they are %s)", name, clipWord(style), strings.Join(styleNames[:], ", "))
			}
		}
		if p.accept("label") {
			if b.Label, err = p.quoted("the label"); err != nil {
				return err
			}
			if err := CheckContent(b.Label); err != nil {
				return p.errf("%s: in its label, %v", name, err)
			}
		}
		switch {
		case w < 2 || h < 2:
			return p.errf("%s is %dx%d: a box is at least 2x2", name, w, h)
		case !d.Bounds().ContainsRect(b.Rect):
			return p.errf("%s reaches %d,%d, which is off the canvas of %dx%d", name, b.Rect.Right(), b.Rect.Bottom(), d.w, d.h)
		}

	case "line":
		l := &Line{id: id}
		s = l
		if err := p.want("from"); err != nil {
			return err
		}
		for e := 0; e < 2; e++ {
			at, err := p.point([2]string{"where the line starts", "where the line ends"}[e])
			if err != nil {
				return err
			}
			l.Points = append(l.Points, at)
			if p.accept("on") {
				if err := p.want("box"); err != nil {
					return err
				}
				box, err := p.number("the number of the box")
				if err != nil {
					return err
				}
				r.ends = append(r.ends, pendingEnd{line: l, end: e, box: ID(box), at: p.line})
			}
			l.Ends[e].Arrow = p.accept("arrow")
			if e == 1 {
				break
			}
			if p.accept("via") {
				for first := true; first || p.pointNext(); first = false {
					at, err := p.point("a corner of the line")
					if err != nil {
						return err
					}
					l.Points = append(l.Points, at)
				}
			}
			if err := p.want("to"); err != nil {
				return err
			}
		}
		for i, at := range l.Points {
			if !d.Bounds().Contains(at) {
				return p.errf("%s is at %d,%d, which is off the canvas of %dx%d", name, at.X, at.Y, d.w, d.h)
			}
			if i == 0 {
				continue
			}
			switch prev := l.Points[i-1]; {
			case at == prev:
				return p.errf("%s has %d,%d twice in a row", name, at.X, at.Y)
			case at.X != prev.X && at.Y != prev.Y:
				return p.errf("%s goes from %d,%d to %d,%d, which is neither straight across nor straight down", name, prev.X, prev.Y, at.X, at.Y)
			}
		}

	case "text":
		t := &Text{id: id}
		s = t
		if err := p.want("at"); err != nil {
			return err
		}
		if t.At, err = p.point("the position of the text"); err != nil {
			return err
		}
		if t.Content, err = p.quoted("what the text says"); err != nil {
			return err
		}
		switch err := d.check(t); {
		case err == ErrEmptyText:
			return p.errf("%s says nothing", name)
		case err == ErrOutside:
			b := t.Bounds()
			return p.errf("%s reaches %d,%d, which is off the canvas of %dx%d", name, max(b.Right(), b.X), b.Bottom(), d.w, d.h)
		case err != nil:
			return p.errf("%s: %v", name, err)
		}
	}
	s.member().locked = p.accept("locked")
	if err := p.done(); err != nil {
		return err
	}
	if err := d.check(s); err != nil {
		return p.errf("%s: %v", name, err)
	}
	d.shapes = append(d.shapes, s)
	d.lastID = max(d.lastID, id)
	r.at[id] = placed{shape: s, line: p.line}
	return nil
}

// attach attaches the line ends that name a box, now that every shape has
// been read.
func (r *reader) attach() error {
	for _, pe := range r.ends {
		fail := func(format string, a ...any) error {
			which := [2]string{"start", "end"}[pe.end]
			msg := fmt.Sprintf("the %s of line %d ", which, pe.line.id) + fmt.Sprintf(format, a...)
			return &FormatError{Line: pe.at + 1, Msg: msg}
		}
		on, ok := r.at[pe.box]
		if !ok {
			return fail("is on box %d, and the file has no shape with that number", pe.box)
		}
		b, ok := on.shape.(*Box)
		if !ok {
			kind := "line"
			if _, ok := on.shape.(*Text); ok {
				kind = "text"
			}
			return fail("is on box %d, but %d is a %s (line %d)", pe.box, pe.box, kind, on.line+1)
		}
		at, next := pe.line.end(pe.end)
		a, ok := attachOn(b, at, next)
		switch {
		case ok:
			pe.line.Ends[pe.end].Attach = a
		case !b.OnEdge(at):
			return fail("is at %d,%d, which is not on the border of box %d (at %d,%d, size %dx%d)",
				at.X, at.Y, b.id, b.Rect.X, b.Rect.Y, b.Rect.W, b.Rect.H)
		default:
			return fail("runs along the border of box %d at %d,%d and does not meet it", b.id, at.X, at.Y)
		}
	}
	return nil
}

// group puts the shapes in the groups that the file has, now that every
// shape and every group has been read: a group may come before what is in
// it. Each group has two members or more, which are shapes and groups of
// the file, each of them in one group only, and no group is inside itself.
func (r *reader) group() error {
	in := map[ID]ID{} // the group that each shape and group is in
	for _, g := range r.groups {
		fail := func(format string, a ...any) error {
			return &FormatError{Line: g.at + 1, Msg: fmt.Sprintf("group %d ", g.id) + fmt.Sprintf(format, a...)}
		}
		for i, m := range g.in {
			_, shape := r.at[m]
			_, group := r.grouped[m]
			switch {
			case m == g.id:
				return fail("has itself in it")
			case slices.Contains(g.in[:i], m):
				return fail("has %d in it twice", m)
			case !shape && !group:
				return fail("has %d in it, and the file has no shape or group with that number", m)
			case in[m] != 0:
				return fail("has %d in it, which is in group %d already (line %d)", m, in[m], r.grouped[in[m]]+1)
			}
			in[m] = g.id
		}
		if len(g.in) < 2 {
			return fail("has only %d in it: a group is two or more shapes or groups", g.in[0])
		}
	}
	for _, g := range r.groups {
		for up, n := in[g.id], 0; up != 0; up, n = in[up], n+1 {
			if up == g.id {
				return &FormatError{Line: g.at + 1, Msg: fmt.Sprintf("group %d is inside itself, by way of group %d", g.id, in[g.id])}
			}
			if n > len(r.groups) {
				break // inside a group that is inside itself, which is said of that one
			}
		}
	}
	for _, s := range r.doc.shapes {
		m := s.member()
		for g := in[s.ID()]; g != 0; g = in[g] {
			m.groups = append(m.groups, g)
		}
		m.groups = trimmed(m.groups)
	}
	return nil
}

// attachOn works out how a line end is attached to b from where it is: on
// the cell at, with the line going on towards next. An end on a side that
// the line leaves straight away from is attached from outside, and one on
// a side that it leaves across the box from inside. It reports false for an
// end that is not on the border or only runs along it.
func attachOn(b *Box, at, next Point) (Attach, bool) {
	out := dirOf(at, next)
	if out == 0 || !b.OnEdge(at) {
		return Attach{}, false
	}
	for _, a := range [2]Attach{attachAt(b, out, false, at), attachAt(b, out.opposite(), true, at)} {
		if a.Cell(b) == at {
			return a, true
		}
	}
	return Attach{}, false
}

func styleNamed(name string) (Style, bool) {
	for i, n := range styleNames {
		if n == name {
			return Style(i), true
		}
	}
	return 0, false
}

// token is one word of a line, or one quoted string with its quotes and
// backslashes taken off.
type token struct {
	text   string
	quoted bool
}

// lineParser reads the words of one line of a file from left to right.
type lineParser struct {
	toks []token
	next int
	line int // counted from 0
}

func newLineParser(s string, line int) (*lineParser, error) {
	p := &lineParser{line: line}
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == ' ' || c == '\t':
			i++
		case c == '"':
			text, n, err := Unquote(s[i:])
			if err != nil {
				return nil, p.errf("%v", err)
			}
			i += n
			if i < len(s) && s[i] != ' ' && s[i] != '\t' {
				return nil, p.errf(`expected a space after the closing ", found %q`, clipWord(s[i:]))
			}
			p.toks = append(p.toks, token{text: text, quoted: true})
		default:
			end := i
			for end < len(s) && s[end] != ' ' && s[end] != '\t' {
				end++
			}
			p.toks = append(p.toks, token{text: s[i:end]})
			i = end
		}
	}
	return p, nil
}

// Unquote reads the quoted string that s starts with, the way a label or a
// text is written in a file (\n is a new line, \" a quote and \\ a
// backslash), and returns what it says and how many bytes of s it takes up.
func Unquote(s string) (text string, n int, err error) {
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '"':
			return b.String(), i + 1, nil
		case '\\':
			i++
			switch {
			case i == len(s):
				return "", 0, fmt.Errorf(`the text that starts with %s has no closing "`, clipWord(s))
			case s[i] == 'n':
				b.WriteByte('\n')
			case s[i] == '"' || s[i] == '\\':
				b.WriteByte(s[i])
			default:
				r, _ := utf8.DecodeRuneInString(s[i:])
				return "", 0, fmt.Errorf(`\%c means nothing here: only \n, \" and \\ are used`, r)
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return "", 0, fmt.Errorf(`the text that starts with %s has no closing "`, clipWord(s))
}

func (p *lineParser) errf(format string, a ...any) error {
	return &FormatError{Line: p.line + 1, Msg: fmt.Sprintf(format, a...)}
}

// found describes the next token for an error message.
func (p *lineParser) found() string {
	if p.next >= len(p.toks) {
		return "the end of the line"
	}
	if t := p.toks[p.next]; t.quoted {
		return "the text " + quote(clipWord(t.text))
	}
	return fmt.Sprintf("%q", clipWord(p.toks[p.next].text))
}

// word returns the next token if it is a word and not a quoted string.
func (p *lineParser) word() (string, bool) {
	if p.next >= len(p.toks) || p.toks[p.next].quoted {
		return "", false
	}
	p.next++
	return p.toks[p.next-1].text, true
}

// accept takes the next token if it is the given word.
func (p *lineParser) accept(word string) bool {
	if p.next < len(p.toks) && !p.toks[p.next].quoted && p.toks[p.next].text == word {
		p.next++
		return true
	}
	return false
}

func (p *lineParser) want(word string) error {
	if !p.accept(word) {
		return p.errf("expected %q, found %s", word, p.found())
	}
	return nil
}

// done checks that the line has nothing more on it.
func (p *lineParser) done() error {
	if p.next < len(p.toks) {
		return p.errf("expected the end of the line, found %s", p.found())
	}
	return nil
}

func (p *lineParser) quoted(what string) (string, error) {
	if p.next >= len(p.toks) || !p.toks[p.next].quoted {
		return "", p.errf(`expected %s between " and ", found %s`, what, p.found())
	}
	p.next++
	return p.toks[p.next-1].text, nil
}

func (p *lineParser) number(what string) (int, error) {
	if w, ok := p.word(); ok {
		if n, ok := number(w); ok {
			return n, nil
		}
		p.next--
	}
	return 0, p.errf("expected %s, found %s", what, p.found())
}

// pointNext reports whether the next token is written like a position.
func (p *lineParser) pointNext() bool {
	if p.next >= len(p.toks) || p.toks[p.next].quoted {
		return false
	}
	_, _, ok := twoNumbers(p.toks[p.next].text, ",")
	return ok
}

// point reads a position written as COLUMN,ROW.
func (p *lineParser) point(what string) (Point, error) {
	if !p.pointNext() {
		return Point{}, p.errf("expected %s as COLUMN,ROW, found %s", what, p.found())
	}
	x, y, _ := twoNumbers(p.toks[p.next].text, ",")
	p.next++
	return Point{X: x, Y: y}, nil
}

// size reads a size written as WIDTHxHEIGHT, both at least 1.
func (p *lineParser) size(what string) (w, h int, err error) {
	if word, ok := p.word(); ok {
		if w, h, ok := twoNumbers(word, "x"); ok && w >= 1 && h >= 1 {
			return w, h, nil
		}
		p.next--
	}
	return 0, 0, p.errf("expected %s as WIDTHxHEIGHT, found %s", what, p.found())
}

// twoNumbers reads two numbers with sep between them.
func twoNumbers(s, sep string) (a, b int, ok bool) {
	as, bs, ok := strings.Cut(s, sep)
	if ok {
		if a, ok = number(as); ok {
			b, ok = number(bs)
		}
	}
	return a, b, ok
}

// number reads a number written in digits and nothing else.
func number(s string) (int, bool) {
	if s == "" || len(s) > maxDigits {
		return 0, false
	}
	n := 0
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// clipWord shortens something quoted in an error message, and leaves out
// what would not print.
func clipWord(s string) string {
	rs := []rune(strings.ToValidUTF8(s, "?"))
	for i, r := range rs {
		if !cells.Narrow(r) {
			rs[i] = '?'
		}
	}
	if len(rs) > 24 {
		return string(rs[:24]) + "…"
	}
	return string(rs)
}
