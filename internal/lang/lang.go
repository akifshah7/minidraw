// Package lang reads the small text language that a diagram can be written
// in, and makes the drawing that such a description is of.
//
// A description is a text file with a statement to a line:
//
//	# the shop
//	box web "Web shop"
//	box order-service
//	box db  "orders\ndatabase"
//
//	web -> order-service
//	order-service -> db
//
// A box has a name, which is what the rest of the description calls it by,
// and a label, which is what it shows. The label is written as in the file
// of a drawing: between double quotes, with \n for a line break and \" and
// \\ for a quote and a backslash. A box with no label shows its name.
//
// An arrow is the names of two boxes with -> between them, and is a
// connector from the first to the second with an arrow head on the second.
// It may come before the boxes it names or after them, but they are boxes
// of the description: a name that no box has is an error.
//
// Everything from a # to the end of its line is a comment, unless the # is
// inside a label.
//
// A name is made of letters, digits, _ and -, as in order-service, and
// begins with a letter or _. A line is broken into its words at spaces and
// nowhere else, so a - inside a word is part of a name, and what is written
// between names, as -> is, has spaces around it and does not begin like a
// name. Nor does a number, so no line of the file of a drawing, where a
// number follows "box", can be read as a statement.
//
// The language says what is in the diagram and not where: Drawing puts
// the boxes in layers from the top down, each box below the boxes that
// point at it, and the connectors where they are routed best between
// them.
package lang

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"minidraw/internal/cells"
	"minidraw/internal/diagram"
)

// Description is a diagram as it is written: what is in it, in the order
// of the file.
type Description struct {
	Boxes  []Box
	Arrows []Arrow
}

// Box is one box of a description.
type Box struct {
	// Name is what the description calls the box by. No two boxes have
	// the same.
	Name string
	// Label is what the box shows, which is its name if the description
	// gives it no label.
	Label string
	// Line is the line of the file the box is on, counted from 1.
	Line int
}

// Arrow is one arrow of a description: a connector from one box to
// another, with an arrow head on the box it goes to.
type Arrow struct {
	// From and To are the names of the two boxes, which are boxes of the
	// description and not the same one. No two arrows have the same two
	// in the same order.
	From, To string
	// Line is the line of the file the arrow is on, counted from 1.
	Line int
}

const (
	// keyword is the word a statement about a box begins with.
	keyword = "box"
	// arrow is the word between the two names of an arrow.
	arrow = "->"
)

// Parse reads a description. The error is a *diagram.FormatError with the
// line it is about, as for the file of a drawing, and like a drawing a
// description is read whole or not at all: anything Parse does not know
// is an error.
func Parse(data []byte) (*Description, error) {
	p := parser{d: &Description{}, named: map[string]int{}, drawn: map[[2]string]int{}}
	statements := 0
	lines := strings.Split(string(bytes.TrimPrefix(data, []byte("\ufeff"))), "\n")
	for i, line := range lines {
		p.line = i + 1
		line = strings.Trim(line, " \t\r")
		if line == "" || line[0] == '#' {
			continue
		}
		statements++
		// What kind of file it is comes before what is wrong with a line
		// of it, so that a file that was never a description is not
		// called one with a mistake in it.
		if first, second := firstWords(line); statements == 1 && first != keyword && second != arrow && !strings.Contains(first, arrow) {
			return nil, p.errf(`not a minidraw drawing or a description of one: it begins with neither "minidraw 1" nor %q nor an arrow`, keyword)
		}
		if !utf8.ValidString(line) {
			return nil, p.errf("this line is not text (not valid UTF-8)")
		}
		toks, err := scan(line)
		if err != nil {
			return nil, p.errf("%v", err)
		}
		if err := p.statement(append(toks, token{end: true}, token{end: true}, token{end: true})); err != nil {
			return nil, err
		}
	}
	if statements == 0 {
		return nil, &diagram.FormatError{Msg: "a description with no box in it: there is nothing but comments"}
	}
	// The boxes of the arrows, now that every box has been read: an arrow
	// may come before its boxes.
	for _, a := range p.d.Arrows {
		for _, name := range [2]string{a.From, a.To} {
			if p.named[name] == 0 {
				p.line = a.Line
				return nil, p.errf("there is no box %q: a box that an arrow names has a line of its own, %s %s", clip(name), keyword, clip(name))
			}
		}
	}
	return p.d, nil
}

// firstWords returns the first word of a line that begins with one, and
// the second, or "" if it has none.
func firstWords(line string) (first, second string) {
	first, rest, _ := strings.Cut(strings.ReplaceAll(line, "\t", " "), " ")
	second, _, _ = strings.Cut(strings.TrimLeft(rest, " "), " ")
	return first, second
}

// parser reads the statements of a description one by one.
type parser struct {
	d *Description
	// line is the line being read, counted from 1.
	line int
	// named is the line each box is on, by its name, and drawn the line
	// of each arrow, by the names it is from and to.
	named map[string]int
	drawn map[[2]string]int
}

func (p *parser) errf(format string, a ...any) error {
	return &diagram.FormatError{Line: p.line, Msg: fmt.Sprintf(format, a...)}
}

// statement reads one statement from the words of its line, which have
// the end of the line after them, more than once.
func (p *parser) statement(toks []token) error {
	for _, t := range toks {
		// An arrow with a name right up against it, not some other sign
		// that has -> in it.
		if !t.quoted && strings.Contains(t.text, arrow) && strings.ContainsFunc(t.text, unicode.IsLetter) {
			return p.errf("%s is one word: an arrow has a space on either side of it, as in  web %s api", t, arrow)
		}
	}
	switch {
	case !toks[0].quoted && toks[0].text == keyword:
		return p.box(toks[1:])
	case !toks[1].quoted && toks[1].text == arrow:
		return p.arrow(toks[0], toks[2:])
	}
	return p.errf("expected a box (%s NAME) or an arrow (NAME %s NAME), found %s", keyword, arrow, toks[0])
}

// box reads what comes after the keyword of a box: its name and, if it
// has one, its label.
func (p *parser) box(toks []token) error {
	name := toks[0]
	switch {
	case name.end || name.quoted:
		return p.errf("expected the name of the box, found %s", name)
	case name.text == keyword:
		return p.errf("%q cannot be the name of a box: it is a word of the language", keyword)
	case !isName(name.text):
		return p.errf("%s cannot be the name of a box: a name is made of letters, digits, _ and - and begins with a letter or _", name)
	case p.named[name.text] != 0:
		return p.errf("there is a box %s on line %d already", name, p.named[name.text])
	}
	// A name can be what the box shows, so it is one that can be shown.
	if err := diagram.CheckContent(name.text); err != nil {
		return p.errf("%s cannot be the name of a box: %v", name, err)
	}
	b := Box{Name: name.text, Label: name.text, Line: p.line}
	switch label := toks[1]; {
	case label.end:
	case !label.quoted:
		return p.errf(`expected the label of box %s between " and ", found %s`, name, label)
	case !toks[2].end:
		return p.errf("expected the end of the line, found %s", toks[2])
	default:
		if err := diagram.CheckContent(label.text); err != nil {
			return p.errf("box %s: in its label, %v", name, err)
		}
		b.Label = label.text
	}
	p.named[b.Name] = b.Line
	p.d.Boxes = append(p.d.Boxes, b)
	return nil
}

// arrow reads an arrow: the name before the arrow word, and what comes
// after that word, which is the other name. Whether there are boxes of
// those names is looked at when the whole description has been read.
func (p *parser) arrow(from token, toks []token) error {
	to := toks[0]
	switch {
	case from.quoted:
		return p.errf("expected the name of a box before %q, found %s", arrow, from)
	case to.end || to.quoted:
		return p.errf("expected the name of the box the arrow goes to, found %s", to)
	case !toks[1].end:
		return p.errf("expected the end of the line, found %s", toks[1])
	case from.text == to.text:
		return p.errf("an arrow goes from one box to another, and this one comes back to %s", from)
	}
	pair := [2]string{from.text, to.text}
	if was := p.drawn[pair]; was != 0 {
		return p.errf("there is an arrow from %s to %s on line %d already", from, to, was)
	}
	p.drawn[pair] = p.line
	p.d.Arrows = append(p.d.Arrows, Arrow{From: from.text, To: to.text, Line: p.line})
	return nil
}

// isName reports whether s can be the name of a box.
func isName(s string) bool {
	for i, r := range s {
		switch {
		case r == '_' || unicode.IsLetter(r):
		case i > 0 && (r == '-' || unicode.IsDigit(r)):
		default:
			return false
		}
	}
	return s != ""
}

// token is one word of a line, one quoted string with its quotes and
// backslashes taken off, or the end of the line.
type token struct {
	text   string
	quoted bool
	end    bool
}

// String describes the token for an error message.
func (t token) String() string {
	switch {
	case t.end:
		return "the end of the line"
	case t.quoted:
		return "the text " + fmt.Sprintf("%q", clip(t.text))
	}
	return fmt.Sprintf("%q", clip(t.text))
}

// scan breaks a line that has something on it into its words and quoted
// strings, up to the end of the line or the # of a comment.
func scan(s string) ([]token, error) {
	var toks []token
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == ' ' || c == '\t':
			i++
		case c == '#':
			return toks, nil
		case c == '"':
			text, n, err := diagram.Unquote(s[i:])
			if err != nil {
				return nil, err
			}
			i += n
			if i < len(s) && s[i] != ' ' && s[i] != '\t' {
				return nil, fmt.Errorf(`expected a space after the closing ", found %q`, clip(s[i:]))
			}
			toks = append(toks, token{text: text, quoted: true})
		default:
			end := i
			for end < len(s) && s[end] != ' ' && s[end] != '\t' {
				end++
			}
			toks = append(toks, token{text: s[i:end]})
			i = end
		}
	}
	return toks, nil
}

// clip shortens something quoted in an error message, and leaves out what
// would not print.
func clip(s string) string {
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
