package input

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Step is one action of a script: a key press, or the screen changing size.
type Step struct {
	Key Key
	// Resize is set when the step changes the screen size to W by H instead
	// of pressing a key.
	Resize bool
	W, H   int
}

var named = map[string]Key{
	"up":    {Code: Up},
	"down":  {Code: Down},
	"left":  {Code: Left},
	"right": {Code: Right},
	"enter": {Code: Enter},
	"esc":   {Code: Esc},
	"bs":    {Code: Backspace},
	"tab":   {Code: Tab},
	"del":   {Code: Delete},
	"home":  {Code: Home},
	"end":   {Code: End},
	"space": {Code: Rune, Rune: ' '},
	"lt":    {Code: Rune, Rune: '<'},
	"gt":    {Code: Rune, Rune: '>'},
}

// ParseScript reads the notation used to drive the editor without a
// keyboard. Ordinary characters are typed as they stand. Anything else is
// written between angle brackets:
//
//	<Up> <Down> <Left> <Right> <Enter> <Esc> <BS> <Tab> <Del> <Space>
//	<Home> <End>
//	<lt> <gt>            the characters < and >
//	<S-Right> <C-Up>     with Shift, Ctrl or Alt (A-) held; they combine
//	<C-c> <A-Enter>      Ctrl or Alt with a letter or a named key
//	<Right*12>           the same key twelve times
//	<Click 12,5>         the left mouse button pressed and let go on column
//	                     12, row 5 of the screen, counted from 0,0 in the
//	                     top left corner
//	<Press 12,5>         the button going down there, <Drag 13,5> the mouse
//	<Drag 13,5>          moved to a cell with the button held, and
//	<Release 13,5>       <Release 13,5> the button let go
//	<Resize 100x30>      the screen becomes 100 columns by 30 rows
//
// Names are not case-sensitive. Line breaks in the script are ignored, so a
// long script can be wrapped.
func ParseScript(s string) ([]Step, error) {
	var steps []Step
	for len(s) > 0 {
		if s[0] != '<' {
			r, size := utf8.DecodeRuneInString(s)
			s = s[size:]
			if r != '\n' && r != '\r' {
				steps = append(steps, Step{Key: Char(r)})
			}
			continue
		}
		end := strings.IndexByte(s, '>')
		if end < 0 {
			return nil, fmt.Errorf("script: %q has no closing > (write <lt> for a literal <)", clip(s))
		}
		more, err := parseTag(s[1:end])
		if err != nil {
			return nil, err
		}
		steps = append(steps, more...)
		s = s[end+1:]
	}
	return steps, nil
}

func parseTag(tag string) ([]Step, error) {
	bad := func(why string) ([]Step, error) {
		return nil, fmt.Errorf("script: <%s>: %s", tag, why)
	}
	if rest, ok := cutPrefixFold(tag, "resize "); ok {
		w, h, err := ParseSize(strings.TrimSpace(rest))
		if err != nil {
			return bad(err.Error())
		}
		return []Step{{Resize: true, W: w, H: h}}, nil
	}

	name, count := tag, 1
	if i := strings.LastIndexByte(tag, '*'); i > 0 {
		n, err := strconv.Atoi(tag[i+1:])
		if err != nil || n < 1 || n > 100000 {
			return bad("the repeat count after * must be a number from 1 to 100000")
		}
		name, count = tag[:i], n
	}

	var mod Mod
	for len(name) > 2 && name[1] == '-' {
		switch name[0] {
		case 'S', 's':
			mod |= Shift
		case 'C', 'c':
			mod |= Ctrl
		case 'A', 'a':
			mod |= Alt
		default:
			return bad("modifiers are S-, C- and A-")
		}
		name = name[2:]
	}

	// What the mouse does, each with the cell it does it on. A click is
	// two keys: the button goes down and is let go.
	var mouse []Code
	what, cell, _ := strings.Cut(name, " ")
	switch strings.ToLower(what) {
	case "click":
		mouse = []Code{Press, Release}
	case "press":
		mouse = []Code{Press}
	case "drag":
		mouse = []Code{Drag}
	case "release":
		mouse = []Code{Release}
	}
	if mouse != nil {
		xs, ys, _ := strings.Cut(cell, ",")
		x, errX := strconv.Atoi(strings.TrimSpace(xs))
		y, errY := strconv.Atoi(strings.TrimSpace(ys))
		if errX != nil || errY != nil || x < 0 || y < 0 {
			return bad("the mouse is written <Click COLUMN,ROW>, and <Press>, <Drag> and <Release> likewise, counted from 0,0 in the top left corner of the screen")
		}
		var steps []Step
		for ; count > 0; count-- {
			for _, code := range mouse {
				steps = append(steps, Step{Key: Key{Code: code, X: x, Y: y, Mod: mod}})
			}
		}
		return steps, nil
	}

	k, ok := named[strings.ToLower(name)]
	if !ok {
		rs := []rune(name)
		if len(rs) != 1 {
			return bad("unknown key name")
		}
		k = Char(rs[0])
	}
	k.Mod = mod
	if len(Encode(k)) == 0 {
		return bad("a terminal cannot send this key")
	}

	steps := make([]Step, count)
	for i := range steps {
		steps[i] = Step{Key: k}
	}
	return steps, nil
}

// ParseSize reads a size written as WIDTHxHEIGHT, such as 80x24.
func ParseSize(s string) (w, h int, err error) {
	ws, hs, ok := strings.Cut(strings.ToLower(s), "x")
	if ok {
		w, err = strconv.Atoi(ws)
		if err == nil {
			h, err = strconv.Atoi(hs)
		}
	}
	if !ok || err != nil || w < 1 || h < 1 {
		return 0, 0, fmt.Errorf("size %q is not WIDTHxHEIGHT with both at least 1", s)
	}
	return w, h, nil
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return "", false
}

func clip(s string) string {
	if rs := []rune(s); len(rs) > 20 {
		return string(rs[:20]) + "…"
	}
	return s
}
