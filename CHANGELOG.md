# Changelog

What changed, newest first. [FEATURES.md](FEATURES.md) has the whole plan.

## Unreleased

First working editor: a canvas to draw on. Nothing can be saved or exported yet.

### Added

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

- An inner box placed in a container's title row has its top edge overwritten
  by the title; leave that row free.
- Only single-width characters are accepted in text and labels.
- While typing, characters can be added and deleted at the end only.
- No select, delete, move, undo, arrows, files or export yet.
