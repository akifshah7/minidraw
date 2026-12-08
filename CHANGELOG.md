# Changelog

What changed, newest first. [FEATURES.md](FEATURES.md) has the whole plan.

## Unreleased

Nothing can be saved or exported yet.

### Selecting, changing and styling shapes; editing labels

What is drawn can now be selected, moved, resized, deleted, copied and given
a border style, and a label can be changed after it is drawn and wraps to fit
its box.

#### Added

- Selecting: `s` selects the shape under the cursor, `a` adds one or takes it
  out, `v` marks an area and adds every shape wholly inside it, `Esc` lets go.
  Selected shapes are highlighted and carry `◆` marks (in the middle of each
  side of a box and each part of a line, and either side of a text), which
  show in a plain text screen and leave the box's style in view. The status
  line counts them.
- Where shapes overlap, `s` picks the one showing in the cell (a text, then
  the box if the cursor is on its border, then a line, then the box the
  cursor is inside) and steps to the ones underneath when pressed again.
- `m` moves the selection with the arrow keys. It stops at the canvas edge as
  one, and `Esc` puts it back.
- `r` resizes: the arrow keys move a corner of the selected box, or an end or
  corner of the selected line with the rest of the line following; `Tab` takes
  the next corner or point, `Esc` puts everything back. Several selected boxes
  change by the same amount.
- `d` or the Delete key deletes the selection.
- `c` copies the selection, `x` cuts it, `p` pastes with the top left corner
  at the cursor, and `+` duplicates the selection a step down and right. What
  is pasted or duplicated is selected, ready to be moved. Shapes keep their
  places relative to each other, so a line copied with the boxes it joins
  joins the copies.
- A paste that would land exactly on a shape just like it steps aside, so
  pasting twice in one place gives a row of copies, not a pile. Pasting with
  nothing copied only says so.
- `m`, `r`, `c`, `+` and the style keys take the shape under the cursor when
  nothing is selected. `x` and `d` never do.
- Box styles: `1` to `5` give the selected boxes a single, double, rounded,
  heavy or dashed border. The style stays with the box when it is moved,
  resized, duplicated, copied or cut and pasted, and lines join every style.
- A caret in texts and labels: the arrow keys, `Home` and `End` (or Ctrl+A
  and Ctrl+E) move it, characters and pasted text go in where it is, and
  `Backspace` and `Delete` take characters out there. `e` opens a label or
  text with the caret at its end.
- Labels wrap: a label too long for one row is broken at the spaces to fit
  its box, every row centred, and broken again when the box is resized. A
  word wider than the box is broken where the row is full.
- A label with more rows than its box has room for is cut, never drawn over
  the border: the rows that fit show and the last ends in `…`. The status
  line says which part is cut while the label is typed, while the box is
  resized, and when the box is selected. The label is kept whole, so a larger
  box shows all of it again. While such a label is edited, the box scrolls to
  the row the caret is on.
- The status line shows the size of a box being resized or an area being
  marked, and how far a move has gone.
- The Delete, Home and End keys are read from the terminal, and `<Del>`,
  `<Home>` and `<End>` can be written in key scripts.

#### Changed

- Typing a text or label ends with `Esc`, which keeps what was typed.
  `Enter` now starts a new line instead of ending the typing, and `Ctrl+C`
  is what puts the old content back, which `Esc` used to do. Alt+Enter and
  Ctrl+J still start a new line.
- A label wider than its box wraps onto the next row instead of being cut at
  the width of the box. It is cut only when it has more rows than the box.
- A container's title wraps too and keeps to the rows above the first box
  inside it. A title of several lines is no longer drawn over the boxes
  inside; what has no room above them is cut.

### First working editor

A canvas to draw on.

#### Added

- Full-screen canvas of 400x200 cells (`-canvas WxH`), larger than the window.
  The view scrolls to follow the cursor and stops at the canvas edges.
- Arrow keys move the cursor; with Shift, Ctrl or Alt they jump 8 columns or
  4 rows.
- Boxes: `b` marks a corner, `Enter` or `b` marks the other, then the label is
  typed. Labels are centred, can have several lines (Alt+Enter), and are cut
  with `…` on screen when they do not fit.
- Lines: `l`, move, `Enter` or `l`. Straight, or with one corner; `Tab` picks
  which way it bends. Corners, tees and crosses are drawn wherever lines and
  box edges share a cell.
- Free text anywhere with `t`.
- `e` or `Enter` on a box or text types into it again; `Esc` puts back what
  was there.
- Opaque boxes: a line passing through a box is hidden inside it and joins
  both edges, and a later box covers an earlier one. Lines and boxes that stay
  inside a box still show, and text is never hidden.
- Snapping: a line end one cell short of a box edge moves onto the edge and
  joins it with `├ ┤ ┬ ┴`, both when the line is placed and when a box is
  placed next to an existing line.
- Container titles: a box with boxes inside shows its label top left, just
  under its top edge, where the inner boxes never cover it. The label takes
  that place by itself whichever was drawn first, and `e` still edits it.
- Status line with the mode, the cursor position and the keys that apply. On a
  narrow window it shortens in steps and keeps the mode to the last.
- Terminal resize handled down to a single cell; growing the window again
  brings back the same view.
- Quit with `q` or Ctrl-C, asking first when there is a drawing to lose. The
  terminal is restored on quit, on a kill signal and on a crash.
- Pasted text is typed into a text or label and never run as commands.
- Shapes are kept as objects with stable IDs, not as painted characters.
- Testing without a keyboard: key scripts such as `b<Right*12><Enter>`, a
  terminal emulator that reads the screen back as text, and
  `minidraw -play SCRIPT -size WxH [-cursor]` to print the final screen.
- DESIGN.md, FEATURES.md and a key table in README.md.

### Known limits

As things stand after both of the above.

- An inner box placed in a container's title row has its top edge overwritten
  by the title; leave that row free.
- Only single-width characters are accepted in text and labels.
- `Esc` ends typing and keeps what was typed, where in the other modes it
  puts things back; there it is `Enter` that keeps. `Ctrl+C` is what puts a
  text or label back.
- Free text does not wrap; only labels do, since only they have a box to fit.
- Moving up or down in a text or label goes by the column the caret is in
  now, so a short row on the way pulls it left.
- `End` on a row that ends in the middle of a word too wide for the box
  shows the caret at the start of the next row.
- A title that gets cut because a box was put, moved or pasted inside its
  container shows the `…` but the status line does not say so until the
  container is selected or edited.
- No undo yet, so a delete is final.
- Lines are not attached to boxes: a line stays where it is when the box it
  touches is moved or resized, and its ends are not snapped again.
- Only boxes have a style. Lines are always single, and a new box is single
  until it is given another style.
- Some joins between styles have no character of their own and are drawn in
  the nearest one: a line running into a double corner makes that corner's
  row double, and dashed boxes have solid corners.
- A mark on a selected box covers a line's join if the line meets the box in
  the middle of a side.
- No arrows, files or export yet.
