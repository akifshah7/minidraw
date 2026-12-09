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
- [x] Box label: typed straight after placing the box, centred; `Enter` starts a new line and `Esc` is done
- [x] A label too long for one row is broken at the spaces to fit the box, every row centred; a word wider than the box is broken where the row is full
- [x] A label with more rows than its box has is cut: the rows that fit show, the last ends in `…`, nothing crosses the border, and the label is kept in full
- [x] Container title: a box with boxes inside shows its label top left, just under its top edge, instead of centred
- [x] The title takes that place by itself, whichever was drawn first: a container drawn around boxes, or a box put inside a labelled one
- [x] The title is still the box's label: `e` on the container edits it
- [x] Inner boxes never cover the title; one that sits in the title row has its top edge overwritten by the title
- [x] Line: `l`, move, `Enter` or `l`; straight across or down
- [x] Bent line with one corner when the end is off to the side; `Tab` picks which way it bends
- [x] Corners, tees and crosses wherever lines and box edges share a cell
- [x] Lines that only cross are not joined: the one going down is unbroken and the one going across has a gap (`──│──`); `┼` is kept for real junctions, where a line ends or turns
- [x] Boxes are opaque: a line passing through one is hidden inside it and joins its edges, and a later box covers an earlier one
- [x] Lines that stay inside a box (dividers, lines inside a container) and boxes inside a box still show
- [x] Snapping: a line end one cell short of a box edge moves onto it and joins with `├ ┤ ┬ ┴`, when the line is placed and when a box is placed next to it
- [x] Ends two or more cells away, running alongside an edge, or already on one are left where they are
- [x] Free text anywhere: `t`, type, `Esc`; `Enter` starts a new line
- [x] `e` (or `Enter`) on a box or text types into it again; `Ctrl+C` puts back what was there
- [x] The shape being placed is previewed, highlighted, exactly as placing will leave it
- [x] Pasted text is typed into a text or label and never run as commands

## 3. Testing without a keyboard (done)

- [x] Key scripts (`b<Right*12><Enter>`), run through the same decoding as real keys
- [x] Terminal emulator that rebuilds the screen from the program's output, read back as text
- [x] `minidraw -play SCRIPT -size WxH` prints the final screen and exits; `-cursor` marks the cursor's cell
- [x] End-to-end test on a real pseudo-terminal: raw mode, resize, signals, restore

## 4. Editing shapes

- [x] Select the shape under the cursor (`s`); selected shapes are highlighted and carry `◆` marks, which show in a plain text screen and leave the box's style in view
- [x] Where shapes overlap, the one showing in the cell is picked first: text, then a box if the cursor is on its border, then a line, then the box the cursor is inside; `s` again steps to the ones underneath
- [x] Add shapes to the selection one at a time, or take them out (`a`)
- [x] Select several shapes by marking an area (`v`): every shape wholly inside is added
- [x] Delete the selection (`d` or the Delete key)
- [x] Move the selection with the arrow keys (`m`); it stops at the canvas edge as one; `Esc` puts it back
- [x] Resize a box by any corner (`r`, `Tab` for the next corner); several selected boxes change by the same amount
- [x] Move the end or a corner of a line (`r`, `Tab` for the next point); the rest of the line follows and stays straight
- [ ] Undo and redo
- [x] Move the caret inside a text or label while typing: arrow keys, `Home` and `End`; characters go in at the caret, `Backspace` and `Delete` take them out there
- [x] Resizing a box breaks its label into rows again for the new size
- [x] The status line says which part of a label is cut: while it is typed, while its box is resized, and when the box is selected
- [x] A label with more rows than its box shows scrolls with the caret while it is edited
- [x] A title is broken into rows too, and keeps to the rows above the boxes inside
- [ ] Say so in the status line when a box put, moved or pasted inside another leaves the outer box's title cut (now: only the `…` shows, until the outer box is selected or edited)
- [ ] Up and Down keep the column the caret set out from, across shorter rows (now: the column it is in, so a short row pulls it left)
- [ ] `End` on a row that ends inside a word too wide for the box keeps the caret on that row (now: it shows at the start of the next row)
- [x] Copy (`c`), cut (`x`) and paste (`p`) the selection; the pasted shapes land with their top left corner at the cursor and are selected
- [x] Duplicate the selection (`+`): a copy a step down and right, selected
- [x] Box styles: single, double, rounded, heavy and dashed, set on the selected boxes with `1` to `5`
- [x] The style stays with the box when it is moved, resized, duplicated, copied or cut and pasted
- [ ] Style for new boxes: the one used last, or one chosen before drawing (now: always single)
- [x] Lines join boxes of every style, in the nearest character there is where the exact join does not exist
- [x] Shapes copied together stay together: a line copied with its boxes ends on the copies
- [x] A paste never lands exactly on a shape just like it (it steps aside) or off the canvas, and pasting with nothing copied only says so
- [ ] Bring to front, send to back
- [ ] Lines with more than one corner, drawn point by point
- [ ] Keep the title row clear: a box placed in a container's title row is moved down a row or refused, so the title never overwrites an edge
- [x] Snap again when a box is moved or resized next to a line end: when the move or resize is finished

## 5. Arrows and connectors

- [x] Arrowheads on either end of a line or on both: `>` for the end and `<` for the start, while the line is placed or on the selected lines afterwards
- [x] A head sits on the last cell of a free end, and on the cell before the border where the line ends on a box, which leaves the border whole
- [x] Connector: a line whose ends are attached to boxes. An end is attached to the box whose side it meets, from outside or, like a divider, from inside
- [x] A line drawn into a box, or begun inside one, is attached where it crosses the border
- [x] Line ends are attached whenever a change leaves them on a box: a line or box placed, a move or resize finished, shapes pasted
- [x] Connectors stay attached and re-route when a box is moved or resized, with right-angle corners and as few of them as will do
- [x] A connector keeps its own route while that is as good as any, and a box moved away and back in one go leaves it as it was; `Esc` puts connectors back with their boxes
- [x] Resizing a box leaves a connector on the cell it is on while that is still on the side; a divider stays a divider
- [x] An attached end slides along its side (`r` on the line); moved off the side it comes off the box, and put on a box it is attached again
- [x] Shapes copied together are attached to each other like the originals; deleting a box leaves its lines where they are, with free ends
- [ ] Choice of the side and position where a connector meets a box (now: an end slides along its side with `r`; to change sides it is taken off the box and put on the other side)
- [x] A connector changes sides by itself when its box goes past the box at its other end: it is on the sides that face each other, never on a corner, and straight where the boxes are level
- [x] An arrow head has the line coming straight to it, not round a corner in its own cell, wherever there is a second cell to turn in
- [x] Connectors go round the boxes in their way and pass behind one only where there is no way round, which the status line says
- [x] A box moved, resized or drawn onto a connector between two others pushes it aside, for as long as it is there
- [x] Connectors keep apart: one may cross another but does not run along it or turn where its arrow head is; lines drawn to share cells may go on sharing them
- [x] A connector between two boxes that touch or overlap stays between them, out of sight, and does not go all the way round
- [x] A connector does not cross another right behind its arrow head, or pass through the cell where another line has a free end
- [x] A junction stays: a connector that another line ends on still passes through that cell when it is routed again
- [ ] A line end attached to a line, so that it follows when that line moves as a whole or has to leave the junction (now: the end stays where it is, like any free end)
- [ ] A line that crosses the border of a box, as one from a box in a container to a box outside does, drawn as crossing it (now: `┼` on the border, like a junction)
- [ ] A box pasted or duplicated onto a connector pushes it aside (now: only once it is moved)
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
- [ ] Line styles: dashed, double, heavy
- [ ] Colour for shapes
- [ ] Grow the canvas when drawing reaches its edge
- [ ] Jump to a shape by searching its text
