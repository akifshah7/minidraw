# Features

The whole plan, in the order it is meant to be built. Checked items work and
are covered by tests.

## 1. Canvas (done)

- [x] Full-screen canvas larger than the window (400x200 cells by default, `-canvas WxH`)
- [x] Arrow keys move the cursor; with Shift, Ctrl or Alt they jump 8 columns or 4 rows
- [x] The view scrolls to follow the cursor, keeping a few cells in sight ahead of it, and stops at the canvas edges
- [x] Shapes can be larger than the window; the view follows the cursor from one corner to the other
- [x] Status line with mode, cursor position, and the keys that apply or a message
- [x] On a narrow screen the status line shortens in steps: long reminders first, `q quit` kept to 22 columns, the mode kept to the last
- [x] Terminal resize handled down to a single cell: the cursor stays on screen, and growing the window again brings back the same view
- [x] Clean quit: `q` or Ctrl-C, asking first when there is a drawing to lose; the terminal is restored on quit, on a kill signal and on a crash
- [x] Shapes kept as objects with stable IDs, never as painted characters

## 2. Drawing (done)

- [x] Box: `b` marks one corner, move, `Enter` or `b` marks the other
- [x] Box label: typed straight after placing the box, centred, several lines with Alt+Enter
- [x] Label wider or taller than its box is cut with `…` on screen and kept in full
- [x] Container title: a box with boxes inside shows its label top left, just under its top edge, instead of centred
- [x] The title takes that place by itself, whichever was drawn first: a container drawn around boxes, or a box put inside a labelled one
- [x] The title is still the box's label: `e` on the container edits it
- [x] Inner boxes never cover the title; one that sits in the title row has its top edge overwritten by the title
- [x] Line: `l`, move, `Enter` or `l`; straight across or down
- [x] Bent line with one corner when the end is off to the side; `Tab` picks which way it bends
- [x] Corners, tees and crosses wherever lines and box edges share a cell
- [x] Boxes are opaque: a line passing through one is hidden inside it and joins its edges, and a later box covers an earlier one
- [x] Lines that stay inside a box (dividers, lines inside a container) and boxes inside a box still show
- [x] Snapping: a line end one cell short of a box edge moves onto it and joins with `├ ┤ ┬ ┴`, when the line is placed and when a box is placed next to it
- [x] Ends two or more cells away, running alongside an edge, or already on one are left where they are
- [x] Free text anywhere: `t`, type, `Enter`; several lines with Alt+Enter
- [x] `e` (or `Enter`) on a box or text types into it again; `Esc` puts back what was there
- [x] The shape being placed is previewed, highlighted, exactly as placing will leave it
- [x] Pasted text is typed into a text or label and never run as commands

## 3. Testing without a keyboard (done)

- [x] Key scripts (`b<Right*12><Enter>`), run through the same decoding as real keys
- [x] Terminal emulator that rebuilds the screen from the program's output, read back as text
- [x] `minidraw -play SCRIPT -size WxH` prints the final screen and exits; `-cursor` marks the cursor's cell
- [x] End-to-end test on a real pseudo-terminal: raw mode, resize, signals, restore

## 4. Editing shapes

- [ ] Select the shape under the cursor; show what is selected
- [ ] Delete
- [ ] Move a shape with the arrow keys
- [ ] Resize a box; move the end or a corner of a line
- [ ] Undo and redo
- [ ] Move the caret inside a text or label while typing (now: add and delete at the end only)
- [ ] Select several shapes (rectangle sweep), move and delete them together
- [ ] Copy, cut, paste, duplicate
- [ ] Bring to front, send to back
- [ ] Lines with more than one corner, drawn point by point
- [ ] Keep the title row clear: a box placed in a container's title row is moved down a row or refused, so the title never overwrites an edge
- [ ] Snap again when a box is moved or resized next to a line end

## 5. Arrows and connectors

- [ ] Arrowheads on either end of a line
- [ ] Connector: a line whose ends are attached to boxes
- [ ] Connectors stay attached and re-route when a box is moved or resized
- [ ] Choice of the side and position where a connector meets a box
- [ ] Routing around boxes in the way
- [ ] Label on a line or connector

## 6. Files

- [ ] Save to and load from a file given on the command line
- [ ] File format that is readable and diffs well in version control
- [ ] Unsaved-changes marker in the status line; quit asks only when there are changes
- [ ] Save under another name
- [ ] No lost work: write to a temporary file and rename; recover after a crash

## 7. Export

- [ ] Plain text, cropped to the drawing
- [ ] Plain text with ASCII only (`+`, `-`, `|`), for places that cannot show box-drawing characters
- [ ] SVG
- [ ] Export from the command line without opening the editor

## 8. Later

- [ ] Help screen listing the keys
- [ ] Mouse: click to move the cursor, drag to draw and move, wheel to scroll
- [ ] Double-width characters (CJK, emoji) in text and labels
- [ ] Line styles: dashed, double, heavy; rounded box corners
- [ ] Colour for shapes
- [ ] Grow the canvas when drawing reaches its edge
- [ ] Jump to a shape by searching its text
