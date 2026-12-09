# Changelog

What changed, newest first. [FEATURES.md](FEATURES.md) has the whole plan.

## Unreleased

### Export to plain text

A drawing, or the shapes that are selected, can be written out as a
picture in plain text: as it looks on screen, or in ASCII.

#### Added

- `E` exports. It asks for the kind of text, `t` for the drawing as it
  looks on screen or `a` for ASCII, and then for the name of the file,
  typed in the status line like the name to save under.
- The picture is the drawing cropped to what is in it: from the first row
  with something in it to the last, starting at the first column with
  something in it, with no spaces at the ends of lines. It is the same
  picture wherever on the canvas the drawing is.
- In ASCII, lines and the sides of boxes of every style are `-` and `|`,
  corners and joins are `+`, arrow heads are `>` `<` `^` `v`, lines that
  cross without joining are `--|--`, and the mark where a label is cut is
  `~`. What was typed is the same in both pictures, and a character two
  cells wide takes two columns in both, so borders stay in line. If
  nothing but ASCII was typed, the file is ASCII and nothing else.
- With shapes selected, `E` exports those and nothing else, drawn as a
  drawing of their own: the picture is as large as they are, and a box
  exported without a line that ends on it has no join there.
- `minidraw -export txt FILE OUT` and `minidraw -export ascii FILE OUT`
  export from the command line, without a screen or a terminal. Without
  OUT, or with `-`, the picture goes to the standard output.
- A file that is not a whole drawing is not exported. minidraw prints
  what is wrong with it and on which line, exits with status 1, and writes
  nothing: what was in OUT is still there.
- An export is written like a save, to a new file that takes the place of
  the old one when it is whole. In the editor, a file that is there
  already is asked about first, unless this drawing was exported to it
  before; the drawing's own file is never exported over, there or from the
  command line. A failed export says `Not exported` and why.
- The name offered for an export is the drawing's with `.txt` at its end
  and, from the second time, the name used last, so exporting again after
  a change is `E`, `t`, `Enter`.
- An export is not a save: it leaves the drawing, its file and the star
  for unsaved changes as they were, and the selection too.

#### Changed

- The reminder of the keys in NORMAL mode lists `E export` from 97
  columns. The fullest reminder, with `p paste` and the note about Shift,
  now needs 125 columns where it needed 115.

### Characters of two cells and of several code points

Labels and text take Chinese, Japanese and Korean, emoji, and accents
typed after their letters. All of these used to be left out as they were
typed and refused in a file.

#### Added

- Characters two cells wide in labels and text: Chinese, Japanese, Korean,
  full-width forms, emoji. A label is centred, broken into rows and cut by
  the cells it takes, so the border of its box stays in line, and a row is
  never broken in the middle of a character.
- Characters made of several code points are one character: a letter with
  an accent typed after it (`e` and a combining accent show as `é`, in one
  cell), Korean written in parts, a flag, an emoji with a skin tone, a
  symbol drawn as an emoji, emoji joined into one. The caret steps over
  such a character whole, and `Backspace` and `Delete` take all of it.
- An accent typed after a letter goes onto that letter. One typed where
  there is nothing for it to go on is left out, and the status line says
  so.
- Half a character is never shown. Where a box hides one of the two cells
  of a character in a label under it, or the screen ends between them, both
  are blank; a text put over one cell of a character takes the character
  away. Either cell of a character picks the text it is in.
- The status line measures in cells what it quotes from a label, so it is
  cut at a whole character and is always as wide as the screen.
- On a terminal that measures an emoji differently from minidraw, which
  older terminals do with emoji made of several code points, that emoji
  may look cut or have a gap beside it, but nothing else moves: the rest
  of the row, the borders and the cursor are where they belong.
- A file keeps labels and text as they were typed, code point for code
  point: `e` with an accent after it is not turned into `é`, or the other
  way round. Quotes, backslashes, line breaks, accents and wide characters
  in a label all come back, and the file saved again is the same to the
  byte.

#### Changed

- `End` stays on its row where the row was broken with no space to break
  at, which every row of Chinese or Japanese is, and so do `Up` and `Down`
  to the end of a shorter row. The caret used to show at the start of the
  next row.
- What is left out as it is typed or pasted is now only what cannot be
  shown: tabs and other control characters, characters that show nothing
  or turn the text round, a mark with no character before it, and marks
  that take a cell of their own, as in the scripts of India. The status
  line says `Left out 2 character(s) that cannot be shown`. A file with
  one of these in a label is refused, with the line and the character.
- A box with one cell to a row has no room for a character two cells
  wide. The label is cut there, with `…` in its place, and nothing after
  it shows.
- minidraw tells the terminal not to run a full row on into the next one
  while it is open, and puts that back when it quits.

### Files

A drawing can be saved to a file, which is plain text, and opened again
exactly as it was. Quitting no longer loses work without asking, and no
longer asks when there is nothing to lose.

#### Added

- `minidraw FILE` opens the drawing in a file. If there is no such file,
  it starts a new drawing that will be saved under that name.
- `w` (or `Ctrl+S`) saves. In a drawing with no file yet it asks for a
  name, typed in the status line; `Enter` saves and `Esc` cancels.
- `W` saves under another name, starting from the name the drawing has
  (`Ctrl+U` clears it). That file is the drawing's from then on.
- `o` (or `Ctrl+O`) opens another drawing by name.
- The file format: text, one line for each shape in the order they were
  drawn, such as `box 1 at 2,1 size 12x5 style double label "api"` and
  `line 4 from 13,3 on box 1 to 24,3 on box 2 arrow`. README.md describes
  it. It keeps every shape with its place and size, border styles, labels
  and texts as they were typed, the route of each line, arrow heads, what
  each line end is attached to, and the size of the canvas.
- A drawing comes back from its file the same: the same picture, lines
  still attached to their boxes and following them, and the same file,
  byte for byte, if it is saved again without a change. The numbers of the
  shapes do not change from save to save, so a change to one shape changes
  one line of the file.
- The status line shows the name of the drawing's file after the position,
  with a `*` while there are changes that are not saved. A change that is
  taken back, such as a move ended with `Esc`, takes the star away again.
- `o` asks first if the drawing has changes that are not saved. At that
  question and at the one before quitting, `y` goes ahead without them, `w`
  saves first and then goes ahead, and any other key stays.
- Saving under the name of a file that is already there, other than the one
  the drawing was opened from, asks before it replaces that file.
- A file that is not a whole drawing is refused, with the line that is
  wrong and what was expected there: a file cut short (every file ends in
  the line `end`, and one that does not was not written out in full), a
  line that makes no sense, a shape that does not fit the canvas, a line
  end on a box that is not there or not where the end is, a file that is
  not a drawing, an empty file, a file from a newer version. From the
  command line minidraw prints the reason and exits with status 1 without
  taking over the screen. With `o` the reason is in the status line and the
  drawing that was open stays as it was, unsaved changes included.
- Saving never leaves half a file: the drawing is written to a new file
  beside the old one, which is then renamed into its place. If that fails
  the status line says `Not saved` and why, the old file is untouched, and
  a quit or an open that the save was part of does not go ahead. The file
  keeps the permissions it had, and a name that is a link saves to the
  file it points to.
- A drawing that is opened is in view, wherever on the canvas it is, with
  the cursor on its top left corner.
- What was copied in one drawing can be pasted into the one opened next.
- `-play` takes a file name too, so a script can be run on a saved drawing
  and can save one: `minidraw -play 'b<Right*5><Down*2><Enter>hi<Esc>w' a.mdr`.

#### Changed

- `q` asks only when there are changes that are not saved. It used to ask
  whenever anything was drawn. The question now offers `w` to save first.
- The reminder of the keys in NORMAL mode lists `w save` and, from 87
  columns, `o open`. At 80 columns it shows what it did and `w save`; on
  narrower screens `w save` takes the place of the reminder that used to
  go next, and `p paste` and the note about Shift need 115 columns where
  they needed 99.
- `-canvas` only sizes a new drawing. With a file that is there, which has
  its own canvas size, it is an error.
- Started without a terminal, minidraw says so before it looks at the file
  it was given.

### Arrows and connectors

Lines can have arrow heads. A line that ends on a box is attached to it and
follows it when the box is moved or resized, round the other boxes and clear
of the other lines. Lines that only cross no longer look joined.

#### Added

- Arrow heads: `>` puts one on the end of a line and `<` on its start, while
  the line is being placed or on the selected lines afterwards. The same key
  takes it off again. With nothing selected the keys take the line under the
  cursor.
- A head is drawn on the last cell of its line. Where the line ends on a
  box that is the cell before the border, which stays whole: `──►│`.
- Connectors: a line that ends on a box is attached to it, on the side it
  meets. It makes no difference whether it was drawn to the edge of the box,
  to the cell before it, or on into the box. The status line says which
  boxes a new line is attached to.
- A line across the inside of a box from edge to edge, such as a divider, is
  attached to that box too.
- Line ends are attached whenever a change leaves them on a box: when a box
  is placed, moved, resized or pasted onto the end of a line as well as when
  the line is drawn.
- Moving or resizing a box takes the lines attached to it along. Each is
  routed again with right-angle corners, as few as it takes, and where there
  is room it goes a cell clear of a box before it runs along it. `Esc` puts
  the lines back with the box.
- A line keeps a route it was given by hand for as long as that route is as
  good as any, and a box that is taken away and brought back in one move has
  its lines exactly as they were.
- A connector stays on the side of its box that it was drawn to while that
  side faces the other end of the line. When its box goes past the box at
  the other end, both ends go to the sides that face each other now,
  between the corners, and where the two sides are level the line is
  straight. An end that finds another line on its cell takes the next one.
  A line with a free end turns to face that end, and a line that was drawn
  to the far side of a box is left there.
- Resizing a box leaves a line on the cell it is on while that cell is still
  on the side, so a straight connector stays straight while a box grows.
- A line with one end on a box and the other free keeps the free end where
  it is, and its arrow pointing the way it did where one more corner allows.
- Connectors go round the boxes in their way. A route counts as better with
  nothing behind a box before it counts for having few corners, so a line
  takes the corners it needs to stay in sight. The way round a box is a
  short one: a line leaves its course just before the box and is back on it
  just after.
- A line that boxes leave no way round passes behind one of them, by the
  way that hides the fewest cells. It stays attached and the move is not
  stopped; the status line says `No way round: a line passes behind a box`.
- A box moved or resized onto a line that it has nothing to do with pushes
  the line aside, and the line is back on its own route if the box moves on
  in the same move. So is a line taken across a box along with its two
  boxes. A new box drawn on a line is gone round as well.
- A box inside a container is joined to one outside across the container's
  border; the other boxes in the container are gone round.
- A line between two boxes that are pushed together until they touch or
  overlap stays between them, out of sight, and is as it was when they are
  apart again. No arrow head is drawn on the border of a box that hides its
  line.
- Connectors keep apart from each other. They may cross, but one does not
  run along another, none turns in the cell where another meets its box and
  has its arrow head, and none crosses another in the cell right behind
  that head, which would leave the head cut off from its line. Lines that
  were drawn to share cells, like two that leave a box together, may go on
  sharing them.
- A connector does not pass through the cell where another line has a free
  end, which would make the two look joined.
- A line comes to its arrow head straight: it turns in the head's own cell
  only where there is no second cell to turn in.
- A junction stays where it is. A connector that another line ends on
  still passes through that cell when it is routed again: only the parts
  between its boxes and the junctions nearest to them change. It leaves a
  junction behind if a box comes to lie on it, if it could only come back
  to it over itself, or if keeping it would take it behind a box.
- `r` on a line slides an attached end along its side. Moved off the side,
  the end comes off the box; put on a box, or one cell short of one, it is
  attached again when the change is finished.
- Shapes copied or duplicated together are attached to each other like the
  originals. Deleting a box leaves its lines where they are, with free ends.

#### Changed

- Where two lines only cross, the one going down is drawn unbroken and the
  one going across has a gap: `──│──` where there used to be `──┼──`. A `┼`
  between lines is now always a junction: two lines that end on a third
  from either side, a line that ends where others cross, two lines that
  turn in one cell. Tees are as they were. A line across the border of a
  box still shows `┼` on the border.
- The cell where lines cross is highlighted with the line going down, which
  is the one that shows there, and `s` picks that line first.
- A line that ends inside a box now ends on the border where it goes in. It
  looked like that before, since the rest was hidden; an arrow head on such
  an end shows where it used to be hidden with the rest.
- Lines with ends on boxes that are moved or resized no longer stay behind.
  A line selected along with a box now stays attached to the box at its
  other end, where it used to be carried off whole.
- Resizing several boxes moves the ends of the lines attached to them, where
  lines used to be left as they were.
- Moving a line by itself takes it off its boxes; it is attached again where
  it is put down, if that is on a box.
- A line end left one cell short of a box by a move, a resize or a paste is
  now brought onto the box, as it already was when a line or box was placed.
- Placing a line that is attached to a box says so in the status line.
- A box with a line on one side stops one cell short of the canvas edge on
  that side, since the line needs the cell.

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

As things stand after all of the above.

- An inner box placed in a container's title row has its top edge overwritten
  by the title; leave that row free.
- Terminals do not agree on how wide every emoji is. minidraw measures as
  current terminals do and cannot ask the terminal it is in; where they
  differ, that emoji is drawn wrong, though nothing around it is.
- Marks that take a cell of their own, which Devanagari, Tamil and other
  scripts of India are written with, are still refused in text and labels.
- Text written from right to left is shown in the order it is kept, which
  a terminal that reorders it will show differently.
- `Esc` ends typing and keeps what was typed, where in the other modes it
  puts things back; there it is `Enter` that keeps. `Ctrl+C` is what puts a
  text or label back.
- Free text does not wrap; only labels do, since only they have a box to fit.
- Moving up or down in a text or label goes by the column the caret is in
  now, so a short row on the way pulls it left.
- A title that gets cut because a box was put, moved or pasted inside its
  container shows the `…` but the status line does not say so until the
  container is selected or edited.
- No undo yet, so a delete is final.
- A connector changes sides only when its side stops facing the other end
  altogether. While the other box is still beyond that side, however far
  up or down, it stays, and the line may take two corners where another
  side would take one. To put an end on a side of your choosing, take it
  off with `r` and put it there.
- With one row or column between two boxes and ends that are not level, an
  arrow head sits on the corner of its line: there is no other cell.
- A box that is pasted or duplicated onto a line does not push the line
  aside until it is moved. A line drawn by hand through a box stays as it
  was drawn until that box or one of its own is moved or resized.
- Lines keep apart only as far as corners allow: two lines whose only way
  is the same row of cells share it. The lines of one move are routed in the
  order they were drawn, so the first has the pick of the ways.
- A line that ends on another is not attached to it. If the other line is
  moved as a whole, by itself or along with both its boxes, or has to leave
  the junction, the end stays where it is.
- It is always the line going across that has the gap where two lines
  cross, also where an arrow head or a corner of that line is right beside
  the crossing and there was no room to cross further on.
- A line across the border of a box, such as one out of a container, shows
  `┼` on the border, like a junction.
- A drawing with some sixty boxes and a dozen lines on the box being moved
  takes about 40 ms a key; many more than that is slow.
- Nothing on the canvas shows whether a line end is attached; the status
  line says so when the line is placed or changed.
- An end that runs along the border of a box instead of meeting it is not
  attached, and neither is an end more than one cell short of a box.
- With one cell between two boxes only one arrow head has room, the one at
  the line's end, and with no cell between them none.
- A new line has no arrow heads until they are asked for.
- Only boxes have a style. Lines are always single, and a new box is single
  until it is given another style.
- Some joins between styles have no character of their own and are drawn in
  the nearest one: a line running into a double corner makes that corner's
  row double, and dashed boxes have solid corners.
- A mark on a selected box covers a line's join if the line meets the box in
  the middle of a side.
- Unsaved work is lost if minidraw is killed, the terminal is closed or the
  machine goes down: there is no recovery file. Save with `w`.
- A file changed by another program while it is open in minidraw is
  replaced by the next save without a question.
- A drawing with no file yet shows nothing in the status line for its
  unsaved changes; the star needs a name to stand after. Quitting still
  asks.
- A file name is used as it is typed: `.mdr` is not added, and `Tab` does
  not complete it.
- File names typed in the editor take single-width characters only. A file
  whose name has others can be named on the command line; such characters
  show as `?` in the status line.
- An error in a file is one line in the status line, cut to the width of
  the screen; `minidraw FILE` in a shell shows all of it.
- Comments in a file are not allowed, since they would be lost at the next
  save.
- An export in ASCII keeps what was typed, and is meant to: it is only all
  ASCII if the labels and texts are. Box styles all look the same in it.
- From the command line the whole drawing is exported; the selection can
  only be exported in the editor.
- No SVG export yet.
