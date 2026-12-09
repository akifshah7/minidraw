package editor

import (
	"fmt"

	"minidraw/internal/diagram"
	"minidraw/internal/input"
)

// tidyWays are the keys of Tidy mode and what each does to the selection,
// with the words for it: what undo calls it, what the status line says
// when it is done, with the shapes named in place of %s, and what it says
// when there was nothing to do.
var tidyWays = []struct {
	key                 rune
	how                 diagram.Tidy
	name, done, already string
}{
	{'l', diagram.AlignLeft, "align left", "Aligned %s on the left", "Their left edges are in line already"},
	{'r', diagram.AlignRight, "align right", "Aligned %s on the right", "Their right edges are in line already"},
	{'t', diagram.AlignTop, "align top", "Aligned %s at the top", "Their top edges are in line already"},
	{'b', diagram.AlignBottom, "align bottom", "Aligned %s at the bottom", "Their bottom edges are in line already"},
	{'c', diagram.AlignCentre, "align centres", "Centred %s on one column", "Their centres are in one column already"},
	{'m', diagram.AlignMiddle, "align middles", "Centred %s on one row", "Their centres are in one row already"},
	{'a', diagram.SpreadAcross, "spread across", "Spread %s evenly across", "They are evenly spread across already"},
	{'d', diagram.SpreadDown, "spread down", "Spread %s evenly down", "They are evenly spread down already"},
	{'w', diagram.SameWidth, "same width", "Made %s the same width", "They are the same width already"},
	{'h', diagram.SameHeight, "same height", "Made %s the same height", "They are the same height already"},
	{'s', diagram.SameSize, "same size", "Made %s the same size", "They are the same size already"},
}

// startTidy waits for the key that says how to tidy the selection, if
// there is enough selected to tidy.
func (e *Editor) startTidy() {
	shapes := e.Selected()
	if len(shapes) == 0 {
		e.msg = "Nothing selected: select the shapes to tidy with s and a, or with v"
		return
	}
	if units, _ := e.doc.TidyUnits(shapes); units < 2 {
		e.msg = "Tidying needs two or more shapes: a adds the shape under the cursor"
		if units == 0 {
			e.msg = "Lines attached to boxes follow their boxes: select the boxes to tidy"
		}
		return
	}
	e.mode = Tidy
}

// tidyKey tidies the selection the way the key says. Any other key leaves
// it as it is. Either way that is the end of Tidy mode: each way of
// tidying is a change of its own, which undo takes back by itself.
func (e *Editor) tidyKey(k input.Key) {
	e.mode = Normal
	for _, way := range tidyWays {
		if !k.Is(way.key, 0) {
			continue
		}
		shapes := e.Selected()
		done := e.doc.Tidy(shapes, way.how)
		switch {
		case done.Units < way.how.Needs() && way.how.Needs() > 2:
			e.msg = "Spreading needs three or more shapes: the two at the ends stay where they are"
		case done.Units < way.how.Needs() && way.how >= diagram.SameWidth:
			e.msg = "Only boxes and groups have a size to set: select two or more of them"
		case done.Units < way.how.Needs():
			e.msg = "Tidying needs two or more shapes: a adds the shape under the cursor"
		case done.Changed == 0 && done.Short == 0:
			e.msg = way.already
		case done.Changed == 0:
			e.msg = "No room: a shape would leave the canvas, or a line attached to a box needs a cell beside it"
		default:
			e.join()
			e.did(way.name)
			e.msg = fmt.Sprintf(way.done, tidied(shapes, done.Units))
			switch {
			case done.Short > 0:
				e.msg += fmt.Sprintf(", %d of them not all the way: no room", done.Short)
			case done.Behind == 1:
				e.msg += ", and a line passes behind a box: no way round"
			case done.Behind > 1:
				e.msg += fmt.Sprintf(", and %d lines pass behind boxes: no way round", done.Behind)
			}
		}
		return
	}
}

// tidied names the n things among the shapes that were tidied for a
// message. A group counts as one of them.
func tidied(shapes []diagram.Shape, n int) string {
	groups := map[diagram.ID]bool{}
	for _, s := range shapes {
		if g := s.Group(); g != 0 {
			groups[g] = true
		}
	}
	switch {
	case len(groups) == 0:
		return plural(n, "shape")
	case len(groups) >= n:
		return plural(n, "group")
	}
	return fmt.Sprintf("%d shapes and groups", n)
}
