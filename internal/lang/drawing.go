package lang

import (
	"fmt"
	"strings"

	"minidraw/internal/cells"
	"minidraw/internal/diagram"
)

// A description says nothing about where its boxes are, so Drawing works
// it out from the arrows: a box is below every box that points at it. The
// boxes are in layers, each a row across the drawing, and the arrows are
// drawn between the boxes where that puts them (layout.go).
const (
	// CanvasW and CanvasH are the canvas of the drawing, which is that of
	// a new drawing. It is higher where the boxes need more rows.
	CanvasW, CanvasH = 400, 200

	// marginX and marginY are the columns left of the first box of the
	// widest layer and the rows above the first layer, and gapX and gapY
	// the columns and rows between two boxes. Four columns are room for
	// two lines to pass between two boxes of a layer, with a column free
	// beside each box. Four rows are the two beside the boxes,
	// where the arrows that end on them from above and below have their
	// heads, and two between those for lines to run along from one side
	// of the drawing to the other, each in a row of its own.
	marginX, marginY = 2, 1
	gapX, gapY       = 4, 4
	// rowEnd is the column that no box but the first of its row reaches,
	// which is the last of the canvas but the margin, and maxBoxW the
	// widest a box is made: what a screen of 80 columns shows whole.
	rowEnd  = CanvasW - marginX
	maxBoxW = 80 - 2*marginX
	// padX is the room left either side of the longest line of a label.
	padX = 1
)

// Drawing makes the drawing the description is of: a box for each of its
// boxes, in the same order, with its label, and after the boxes a
// connector for each of its arrows. A box is as large as its label needs,
// with a cell to spare either side, and is in the layer its arrows give
// it (place). A label too long for a box as wide as a screen is broken to
// fit, as it is in any box, and the box is as high as the rows that makes.
//
// A connector is a line attached to its two boxes with an arrow head on
// the one it goes to, put where diagram.Connect finds it the best route
// between the boxes as they are. So it is one like any drawn in the
// editor, and follows its boxes from there on.
//
// The error is a *diagram.FormatError on the line of the box that there
// was no room for.
func (d *Description) Drawing() (*diagram.Document, error) {
	rects, end, err := d.place()
	if err != nil {
		return nil, err
	}
	// A row is left free under the lowest box, as there is one above the
	// first, where the canvas has it.
	doc := diagram.New(CanvasW, min(max(CanvasH, end+marginY), diagram.MaxSide))
	boxes := map[string]*diagram.Box{}
	for i, b := range d.Boxes {
		box, err := doc.AddBox(rects[i])
		if err != nil {
			return nil, &diagram.FormatError{Line: b.Line, Msg: fmt.Sprintf("box %q: %v", clip(b.Name), err)}
		}
		box.Label = b.Label
		boxes[b.Name] = box
	}
	// The arrows that are straight lines first, so that none of the
	// others takes the cell of a border that one of them needs. Then the
	// others in the order they are written in: each is routed clear of
	// the ones before it, so the first has the pick of the ways.
	straight := make([]bool, len(d.Arrows))
	for i, a := range d.Arrows {
		_, straight[i] = doc.ConnectStraight(boxes[a.From], boxes[a.To], true)
	}
	for i, a := range d.Arrows {
		if straight[i] {
			continue
		}
		if _, err := doc.Connect(boxes[a.From], boxes[a.To], true); err != nil {
			return nil, &diagram.FormatError{Line: a.Line, Msg: fmt.Sprintf("the arrow from %q to %q cannot be drawn: %v", clip(a.From), clip(a.To), err)}
		}
	}
	return doc, nil
}

// size is how large a box is made for its label: the border, the longest
// line with padX cells either side, and a row for each line. A box is no
// wider than maxBoxW: a label with a longer line is broken into rows by
// its box, as it is in any box, and the box has a row for each.
func size(label string) (w, h int) {
	for _, line := range strings.Split(label, "\n") {
		w = max(w, cells.StringWidth(line))
	}
	w = min(w+2*padX+2, maxBoxW)
	probe := diagram.Box{Rect: diagram.Rect{W: w, H: 3}, Label: label}
	return w, max(len(probe.LabelLayout(0, 0).Rows), 1) + 2
}
