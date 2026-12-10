# Design

minidraw keeps a drawing as a list of shape objects and works out the
characters on screen from them every time it paints. Nothing is ever stored as
painted characters, so any shape can be changed, moved or re-routed later.

## Packages

Each layer only knows about the ones above it in this table.

| Package | Job |
| --- | --- |
| `internal/cells` | How text takes up cells: which code points make one character as it is seen (`Next`), whether it is one cell wide or two, and which text can be shown at all (`Check`). |
| `internal/diagram` | The drawing: a `Document` (canvas size, shapes in drawing order) holding `Box`, `Line` and `Text`, the changes that can be made to them (move, resize, which one is at a cell), the groups they are in and what is locked, a `Raster` that turns shapes into character cells, the text a drawing is kept as in a file (`Encode`, `Decode`), the picture of it in plain text (`PlainText`), and a `Snapshot` of it to go back to. |
| `internal/lang` | The text language a diagram can be written in: `Parse` reads a description (its boxes, by name, and the arrows between them), and `Description.Drawing` makes the `Document` it is of, with the boxes in layers that follow the arrows. |
| `internal/file` | Files on disk: reads a drawing from a file, or makes one from the description in it (`Decode` tells which the file is), and writes a drawing, or the text of an export, so that the file is never left half-written. |
| `internal/input` | Keys and what the mouse does: the `Key` type, a `Decoder` from terminal bytes to keys, and the script notation used to drive the editor without a keyboard. |
| `internal/term` | The screen: a `Screen` grid of styled cells, a `Painter` that writes the escape codes to bring a terminal in line with a `Screen`, and raw mode. |
| `internal/vt` | A small terminal emulator. It reads what the painter writes and keeps the resulting screen, so the screen can be read back as text. |
| `internal/editor` | The editor: cursor, scrolling, modes, what each key does, which file the drawing is kept in, the history that undo goes back in. Takes `Key`s, returns a `Screen`. No terminal, no clock; files through an interface (`Files`), which is the disk unless a test says otherwise. |
| `internal/app` | Glue: `Session` (decoder + editor + painter, stepped by the caller), `Run` (the loop on a real terminal), `Headless` (the same on the emulator). |
| `cmd/minidraw` | Flags, the file to open, raw mode, signals, and `-export`, which needs none of the layers between `file` and here. The number of the release is the constant `version` here: `-version` prints it and `-h` begins with it. It is not the number in the first line of a drawing's file, which is that of the format. |

## The drawing

- **Canvas.** A fixed grid of cells, 400 by 200 unless `-canvas` says
  otherwise. Positions are `x,y` from `0,0` in the top left corner; the status
  line shows the same numbers.
- **Shapes.** A `Box` is a rectangle (border included) with a label and a
  border style. A `Line`
  is a path through points, each straight across or straight down from the
  last, so a bent line is one object. Each of its two ends can carry an arrow
  head and can be attached to a box (see Connectors). A `Text` is a position
  and its lines.
- **IDs.** Every shape gets an ID that is never reused, except that undo
  winds the count back along with the drawing (see Undo and redo). A line
  names the boxes its ends are attached to by ID. A file keeps the IDs, and a drawing
  that was opened goes on counting from the highest one in it.
- **Groups and locks.** A shape knows the groups it is in and whether it
  is locked; see Groups and locks.
- **Grid and guides.** The drawing has a grid, which is on or off, and
  guides on columns and rows; see Grid, guides and rulers.
- **Characters.** Text and labels are kept as they were typed, code point
  for code point. A character takes one cell or two, and can be several
  code points; see Characters and cells.

## How lines join

The raster does not draw line characters. Each cell collects which of its four
neighbours a line continues into (north, east, south, west), from every box
edge and line passing through it. The character is looked up from that set at
the end: two opposite directions give `─` or `│`, two adjacent ones a corner,
three a tee, four `┼`. A box is just four such strokes.

### Crossing and joining

Lines that only cross are not joined, and are not drawn joined. A cell also
remembers whether a line passes straight through it, along the row or along
the column, and whether anything else is in it: the end of a line, a corner
of one, the edge of a box. Where one line passes along the row, another
along the column, and nothing else is there, the cell is a crossing
(`Cell.Crossing`). It shows `│`: the line going down is unbroken and the
one going across has a gap, `──│──`.

- It is always the line going across that has the gap. A cell is about twice
  as tall as wide, so a gap of one cell in a line going down is twice as
  long, and takes away a whole row of a line that may only be three rows
  long.
- Everything else that puts four directions in a cell is a real junction and
  shows `┼`: two lines that end on a third from either side, a line that
  ends where two others cross, two lines that turn in one cell. A line that
  ends on another makes a tee, as before.
- So what tells a junction from a crossing is whether something ends or
  turns there. To join two lines, end one on the other; drawn on through, it
  crosses.
- The crossing belongs to the line going down. It is highlighted with that
  line and not with the one going across, and that line is the one picked
  there first.
- A line that crosses the border of a box, as one from a box in a container
  to a box outside does, still shows `┼` there: the border is not a line,
  and has no gap.

### Box styles

A box has a style: single, double, rounded, heavy or dashed. The style is a
field of the box, so it goes wherever the box goes, and into every copy of
it. It changes nothing but the characters: a styled box is still four
strokes, and each cell also remembers how the stroke in each direction is
drawn. The lookup then picks the character for that mix (`glyph.go`).

Not every mix has a character, so joins are drawn in the nearest one there
is:

- Light and heavy can meet in any way, so those joins are exact: `┠` where
  a line ends on a heavy side.
- Double lines only join single ones a whole row or column of the cell at a
  time. A line ending on a double side is exact (`╟`); a line running into
  a double corner makes the row double all the way through (`╦`). A heavy
  line counts as single where it meets a double one.
- There is no dashed corner or tee: a dashed box has dashed sides between
  solid corners, and a line joins it with a solid tee. A solid line lying
  along a dashed side shows solid.
- An arc has no branches: a rounded corner that a line runs into becomes an
  ordinary tee.
- Where two styles lie on the same stretch, heavy shows over double, double
  over single, and single over dashed.

Only boxes have a style so far.

What follows from that:

- Lines and boxes join where they share a cell. A line that ends on a box edge
  becomes a tee in that edge.
- Corners, tees and crosses need no special cases. The one thing that is
  looked at besides the directions is whether lines only cross.
- Text is kept apart from the direction sets and always shows on top.

Only the part of the canvas on screen is rasterised, so the cost of a frame
depends on the window, not on the canvas.

### Arrow heads

An arrow head takes the place of the last cell of its line: `───►`. A cell
remembers which way a head in it points, and shows the head instead of the
line character, also where the line turns or another line crosses.

Where the line ends on the border of a box and meets it straight on, the
last cell is the one before the border. The line is drawn up to there and
the border is left whole, so the head points at the box: `──►│`, not `─►┤`.
The same goes for a line that meets a border from inside the box.

Where the head goes is worked out from what is being drawn, not from what
the line is attached to, so the preview of a line or a box being placed
shows heads exactly where placing will leave them.

- With one cell between two boxes and a head at both ends, the head of the
  line's end is the one that shows. With no cell between them there is no
  head, and none is drawn on the border of a box that hides the line.
- Text shows on top of a head, and a head inside a box that hides its line
  does not show.
- The characters are `► ◄ ▲ ▼`: terminals draw them one cell wide and never
  as emoji, which they do with some of the other triangles.

## Opaque boxes

A box hides what is behind it. The raster works out, for each shape, which
boxes cover it (`cover.go`), and leaves out what falls inside those boxes. The
shapes themselves are not changed: a hidden stretch of line is still part of
the line.

- A line passing through a box is hidden inside it, whichever was drawn first.
  The cells either side of the hidden stretch do not point into it, so the line
  ends in a tee on each edge: `───┤ api ├───`.
- A line that stays within a box is not hidden by it. That covers a divider
  from edge to edge and lines between boxes inside a larger one.
- A line that leaves a box is still shown inside it if it starts or ends on
  the edge of another box in there, so a box inside a container can be
  connected to something outside. Any other line that enters a box stops at
  its edge.
- Of two overlapping boxes the later one hides the earlier, edges and label.
  A box wholly inside another is never hidden by it, so a container can be
  drawn around boxes that already exist. `e` picks the box that shows.
- Text is never hidden, so it can be put on a box.

## Labels

A box keeps its label exactly as it was typed, line breaks included, and
nothing else: no rows, no positions. `Box.LabelLayout` works those out from
the label and the size of the box whenever the box is drawn, which is why a
resize needs no code of its own to wrap the label again.

- **Rows.** Each typed line is broken into rows no wider than the inside of
  the box, at the last space that leaves the row narrow enough. The spaces at
  a break are on neither row. A word wider than the box is broken where the
  row is full. Width is counted in cells, and a row is never broken inside
  a character.
- **Place.** Every row is centred across the box, with the spare cell on the
  right, and the rows as a block are centred between top and bottom.
- **Cut.** If there are more rows than the box has, the first ones show and
  the last of them ends in `…`: after its text if the row has a cell to
  spare, otherwise in place of its last character. Nothing is drawn outside
  the inside of the box. `LabelLayout.Cut` returns the part of the label
  from the `…` on, and the editor puts it in the status line (below). Empty
  rows left over at the end are not counted as cut.
- **Scrolled.** The layout can start at a later row, with a `…` before the
  first row shown as well. The editor uses this while a label is being
  edited, to keep the row with the caret in view; the box is told through
  `Raster.ScrollLabel`. The `…` goes beside the text or over its first
  character, and never shifts it.
- **Cells.** `LabelLayout.Cell` gives the cell of any character of the label,
  which is where the caret is drawn, and `Rows` says which characters are on
  which row, which is what moving the caret up and down goes by.

## Container titles

A box with another box wholly inside it is a container. Its label is shown as
a title: in the top left corner, from the first row under the top edge down,
one cell in from the side. A box with nothing inside has its label centred.

A title is broken into rows like any label, but it has only the rows above
the first box inside (`TitleRows`), and one row even if a box sits right
under the edge. What does not fit there is cut, so a long title never runs
over the boxes it is the title of. It gives up its margin cell when that
saves a row.

Nothing about this is stored. Where a label goes is worked out from the boxes
each time the drawing is rasterised, so it is the same whichever was drawn
first, the label moves the moment a box goes in (already in the preview), and
it is still the box's label: `e` on the container edits it.

The boxes inside never hide the title. If one of them sits in the first row,
the title is drawn over its top edge, so that row is best left free.

Characters are put on in three rounds to keep the right ones readable: centred
labels together with the lines, then titles, then free text on top.

## Characters and cells

A drawing is a grid of cells, and not every character is one cell. Package
`cells` settles what a character is and how wide, and everything else asks
it: the raster, the layout of labels, the caret, the screen, the painter and
the terminal emulator.

- **A character** is one code point with what is drawn in the same place:
  accents and other marks that take no room (so `é` typed as `e` and an
  accent is one character, the same as `é` in one code point), the vowels
  and final consonants of Korean written in parts, the second half of a
  flag, a skin tone, and the emoji joined to it by zero width joiners
  (`cells.Next`). This is a small part of Unicode's rules for grapheme
  clusters, written by hand because the standard library has none.
- **Width** is one cell, or two for Chinese, Japanese and Korean, the
  full-width forms and emoji, and for a symbol followed by the code point
  that asks for it to be drawn as an emoji. The table is in `cells`; the
  standard library has no width table either.
- **Nothing is rewritten.** `e` with an accent after it is not turned into
  `é`, nor the other way round. What was typed or was in the file is what
  is saved, so a file comes back byte for byte.
- **What is refused** (`cells.Check`): control characters, tabs included;
  characters that show nothing or change the direction of the text; a mark
  with no character before it to go on; and marks that take a cell of their
  own, which the scripts of India are written with, because terminals do
  not agree where such a mark goes. In the editor such a character is left
  out as it is typed or pasted and the status line counts what was left
  out. In a file it is an error, with the line and the character.

**In the raster.** A cell holds a whole character: its first code point in
`Ch` and the rest in `Rest`. A character two cells wide is in the left one
(`Half` is `LeftHalf`) and the cell after it is its `RightHalf`, which has
nothing of its own to show. Half a character is never shown:

- A character written over one half takes the other half away, and what is
  under it, a line say, shows there again (`wipe`).
- A box that hides one half of a label's character hides the character.
- A raster is a window on the canvas, and may end in the middle of a
  character. It keeps one column more on either side than it was asked for,
  so that what becomes of the half inside does not depend on where the
  window ends. The half inside is drawn as a blank: at the edge of the
  screen, a character two cells wide appears when there is room for both.

**In a label.** Rows are filled, centred and cut by cells. The `…` that
marks a cut stands in the place of a whole character, in its last cell if
it is the first on the row, so the rest of the row does not move. A box
with one cell to a row has no room for a character two cells wide: the
label is cut there, the `…` stands for it, and nothing after it is drawn.
A title does not give up its margin cell if that would leave such a
character without room.

**The caret** is a position between characters, never inside one. Left,
Right, Backspace and Delete go by whole characters. An accent that is typed
goes onto the character before the caret. Where what is typed joins what
is there into one character, as a joiner between two emoji does, the caret
ends up after that character (`cells.Snap`). Up and Down go to the
character in the caret's column, whichever cell of it that is.

A row that is full and has no space to break at ends where the next one
starts, which is every row of Chinese or Japanese. `End`, and Up or Down
to a shorter row, put the caret at the end of the row there, not at the
start of the next, and the editor remembers that they did (`typing.eol`)
until another key is pressed.

**On the screen.** A `term.Cell` has the same `Ch` and `Rest`, and the
right half of a character two cells wide has a `Ch` of 0. `Screen.Put`
writes text by its cells and leaves a blank for a character that would be
half off the screen; `Screen.Set` and `Put` blank the other half of
anything they write over half of. The status line is laid out and cut in
cells, since it quotes labels.

**Terminals do not agree about emoji.** They agree about accents and about
the writing of China, Japan and Korea (`cells.Certain`). An emoji made of
several code points is one character two cells wide in a current terminal,
and in an older one as many characters as it has parts; a symbol asked to be
drawn as an emoji is two cells in one and one cell in the other. The editor
measures as current terminals do, and the painter makes sure that a
terminal that measures differently gets no more than that one character
wrong:

- Before such a character is written its cells are blanked, so that nothing
  from the last frame shows beside a character drawn narrower.
- After it the cursor is put where the next character belongs, instead of
  being left where the terminal moved it.
- The rest of the row is written again, in case the character was drawn
  wider and ran over it.
- The terminal is told not to go on to the next row at the end of one
  (`ESC [ ? 7 l`, put back on the way out), so a character drawn too wide
  at the end of a row stays in that row.

`TestPainterOnATerminalThatMeasuresDifferently` paints random screens on an
emulated terminal that measures every code point by itself
(`vt.Terminal.PerCodePoint`), and
`TestNastyLabelsOnATerminalThatMeasuresDifferently` runs the editor on one:
every cell that is not part of an emoji shows exactly what was painted.

Not handled: scripts written from right to left are accepted as they
always were and shown in the order they are kept, which a terminal that
reorders them will not agree with; and file names typed in the editor still
take characters of one cell only.

## Snapping

A line end that stops in the cell next to a box edge, with the line heading
straight at the edge, is moved onto it, where it is drawn as a tee. This
happens when the line is placed, and to lines already there when a box is
placed next to them, or put there by a move, a resize or a paste. It changes
the document, so the line really ends on the edge. An end two or more cells
away, one that runs alongside an edge, and one already on an edge are left
alone.

The shape being placed is drawn as part of the whole drawing, as if it had
been placed already, so the preview shows joins, snapped ends and hidden parts
exactly as placing will leave them.

## Connectors

A line end can be attached to a box. The line then follows the box: the end
stays on the side it is on for as long as that side faces the other end of
the line, and the line is routed again from there. A line
with an end attached is what is meant by a connector; it is still a `Line`,
and nothing else tells the two apart.

A connector is drawn, as a line from one box to another. It can also be
made between two boxes with no line drawn (`Document.Connect`), which
finds it its sides and its route; that is what the arrows of a
description are (see Diagrams as text).

### What is attached

The rule is that what looks joined is joined.

- An end on the border of a box is attached to that box if the line meets
  the side straight on: from outside, as a line between two boxes does, or
  from inside, as a divider does. Corners count as part of the side the line
  comes at.
- A line that runs into a box and ends in there is hidden from the border
  on. It is cut back to the cell where it comes in and attached there, so it
  does not matter whether a line was drawn to the edge of a box or to its
  middle. This changes nothing that shows, except that an arrow head comes
  out from behind the box.
- An end that only runs along a border is not attached, and neither is the
  end of a line that stays inside a box without touching its border.

An end keeps the box (by ID), the side, whether it comes from inside, and
how many cells along the side it is (`Attach`).

Attachments are worked out when a change to the drawing is finished
(`Document.AttachLines`, after the snapping above): a line or a box placed,
a move or a resize ended with `Enter`, shapes pasted. Only free ends are
looked at. An end that is attached stays attached to its box until its line
is taken off or the box is deleted, whatever else comes to lie on it in the
meantime, such as a box moved across it.

Nothing on the canvas marks an attached end, so the status line says which
boxes a line is attached to when it is placed or changed, when a finished
move or resize has attached line ends, and when an end comes off its box.

### Following a box

When boxes move, a line with an end on one of them:

- stays attached at both ends and is routed again, if its other end is on a
  box that does not move, whether the line itself is selected or not;
- is routed again with its other end left where it is, if that end is free.
  If the line is selected too it goes along whole instead;
- goes along as it is, route and all, if both ends are on boxes that move.

A line that is moved by itself, with none of its boxes, comes off them. It
is attached again where it is put down, if it is put down on a box. That
is how a line is taken off a box, and it holds for a line that is selected
along with other shapes too.

A line that is in a group is another matter: it moves because its group
does, not because it was picked up. It stays on the boxes outside the
group like any other line (`Drag.Move`). If its other end is free, that
end goes with the group and the line is routed again from the route it
had, taken along; if both ends are on boxes outside the group, the line
stays as it is, and a group of nothing but such lines has nothing to move
(`Drag.Tied`).

When a box is resized, an end stays on the cell it is on for as long as that
cell is on the side, between the corners. A straight line into a box
therefore stays straight while the box grows around it. When a corner comes
past, the end goes along in front of it. An end that is on a corner stays
on the corner, unless the corner moves away from it.

A free end that a box comes over is pushed along in front of the box, so a
line is never shorter than the one cell beside its box.

**Which side.** An end stays on its side of the box for as long as that side
faces the other end of the line: all of the box at the other end, or the
cell of an end that is free, lies beyond it. When it no longer does, because
one box has gone past the other, the end goes to the side that does
(`Drag.face`). Past each other left to right, a line that ran from the right
side of one box to the left side of the other runs from the left side to the
right side; one box above the other, from the bottom to the top.

- Of two sides that face the other end, as when it lies up and to the left,
  the end takes the one with more room in front of it, a row counting for
  two columns.
- A side that did not face the other end when the move began is left alone:
  the line was drawn to go round. So is an end attached from inside, and
  both ends while the two boxes overlap, when no side faces the other box.
- On its new side the end is never on a corner. Two ends of a line that turn
  to face each other go where the line between them is straight, if the two
  sides have a row or column in common. An end that turns alone is level
  with the other end if that is between the corners of its side, and in the
  middle of the side otherwise.
- A cell that another line is attached to is not taken: the end goes to the
  next one, on the side of that line where it does not have to cross it.
- Like the routes, the sides are worked out at every step from where the
  ends were when the move began, so a box taken past another and brought
  back has its line on the sides it was drawn to, on the same cells.

**A way out.** An attached end leaves its box through the cell next to it.
When a box in the line's way lies on that cell, as it does when the two
boxes are put right against each other with no row or column between them,
the line would have nowhere to go from there but through that box, however
much room there is round the two. So the end gives way (`Document.giveWay`):

- It goes to the nearest cell of its side that the line can leave through,
  and, of two that are as near, to the one towards the other end of the
  line.
- If its side has none, because the other box lies along all of it, it goes
  to another side, as near to the middle of that as it can be: the side
  next to its own that is nearer the other end of the line, then the other
  one next to it, then the far side.
- It is never put on a corner or on a cell that another line is attached
  to. An end whose box has no cell with a way out stays where it is, and
  the line passes behind the box (see No way round). So does an end that
  only the box at the other end of the line lies on (see Boxes that
  touch).
- It holds for the lines of the boxes that are moved or resized and for a
  line of a box that stays, when a box is put against that one where the
  line leaves it.
- Like the sides, this is worked out at every step from where the ends were
  when the move began, so the end is back on its cell as soon as the box is
  out of its way. Once the move is finished the end is where it was put,
  like one that has turned to another side: a later move starts from
  there, and `r` slides it back along its side.

Deleting a box frees the ends attached to it and leaves the lines where they
are.

A line with an end on a box that has nothing to do with the boxes being
moved or resized stays as it is, unless one of them lies on it. Then it goes
round that box for as long as the box is in its way, and is back on its own
route if the box goes on in the same move. The same holds for a line that
goes along with two boxes and is taken across a box that stays. Only the
boxes that the move takes across a line count, so a line that was drawn to
pass behind a box is left to, until that box or one of its own is moved.

A new box drawn on a line between two others is gone round in the same way
(`Document.GoRound`). A box that is pasted is not, since it is put down to
be moved on; the line makes way with the first step it is moved by.

**Junctions.** A cell where another line ends on a line, coming from the
side, is a junction. Nothing attaches the one line to the other; the
junction is a place, like a free end, and it stays where it is. So when
the line is routed again it still passes through that cell
(`Document.rerouteVia`): what is routed is the part from each attached end
to the junction nearest to it, and between its first and last junction the
line is left as it is. The line that ends there does not change.

- If a box comes to lie on a junction, or the line could only come back to
  it over itself, as when its box has gone past the junction, the line is
  routed as a whole and leaves the junction behind. It does the same if
  keeping its junctions would take it behind a box that it can go round.
  Since every step starts from where things were when the move began, it is
  back on the junction as soon as a step lets it.
- A line that goes along as it is, with both its boxes, or is moved by
  itself, leaves its junctions behind too: the lines that end on it have
  free ends there, and free ends stay where they are.

### Routing

A line that follows keeps the route it has, with its ends brought to where
they belong: the first and last parts go along with the ends, and the parts
next to them get longer or shorter. It keeps that route as long as it is as
good as any. Otherwise it gets the best route there is (`route.go`).

How good a route is, in this order:

1. It does not pass behind a box: neither one the line is attached to nor
   any other that would hide it.
2. It has few corners. A free end that would point another way than it did
   counts as a corner and a half, so an arrow keeps pointing the way it was
   drawn where one more corner is all that takes.
3. It does not turn in the cell that holds its own arrow head, the one next
   to its box: the head would hide the corner and look stuck on the side of
   the line. That is worth a way right beside a box. It is not worth two
   more corners, or running along another line for more than a few cells.
   Where the cell next to the box is all the room there is, as with one row
   between two boxes whose ends are not level, a head sits on a corner.
4. It does not run along another line, or turn in the cell where another
   line leaves its box, which is where that line's arrow head is. It does
   not pass through the cell where another line has a free end either,
   which would make the two look joined, unless that end is on it already.
   Crossing another line is fair, but not in the cell right behind its
   arrow head, where the crossing would cut the head off from its line
   (`◄│──`); that is worth a few cells of length, so the line crosses a
   cell further on (`◄─│─`).
5. It is short, and it keeps a cell away from the boxes it passes: where
   there is room, a line goes one cell further out before it runs along a
   box, and passes a box in its way a cell off.
6. It stays straight out from its ends for as much of its length as it can,
   which makes the way round a box a short one, and the part in the middle
   goes half way between the two ends.

Each of these is a cost (`costCross` to `costAside`), and the best route is
the one that costs least in all. A cell behind a box costs as much as a
hundred corners, and a corner as much as five hundred cells of length.

**Which boxes are in the way.** Every box that would hide the line where it
ran through (see Opaque boxes). A box with an attached end of the line
inside it does not hide it, so a line from a box in a container to one
outside crosses the container's border and is seen to; the other boxes in
the container are in its way.

**How the route is found.** An attached end always leaves its box through
the cell next to it, straight out from the side. A route between two such
cells never needs to turn anywhere but on a few rows and columns: the ones
the two cells are in and the ones next to them, the ones half way between,
the ones one and two cells outside each box, and the ones beside each other
line and past its ends. Where those cross is where a route can turn.
`TestSearchLooksAlongEnoughRows` checks that looking along every row and
column of the canvas finds nothing cheaper.

**The search** (`search.go`). A place in the search is a crossing together
with the direction it was reached in, since turning costs. The search goes
on, over and over, from the place that could still be on the cheapest way
of all: the one for which what it cost to get there, and the least it can
cost to go on from there to the far end, come to the least (the A*
algorithm). The least it can cost to go on is counted as if nothing were
in the way: the cells between the place and the far end, and the corners
it takes to come to the far end the right way round (`fewestTurns`), since
a line that heads away from where it has to go needs two to come round.

- **What that saves** depends on the drawing. With a clear way the search
  goes on from a few places in a hundred. In a crowded drawing, where
  lines share cells and go round each other and a route costs ten times
  what it would with nothing in its way, the count says little, and
  with it alone the search goes on from about half the places there
  are.
- **Back from the far end first** (`searchBack`). Much of what a route
  costs over its cells and corners it costs near its ends, where the
  other lines on its boxes have to be crossed and gone round. So the
  search is first made the other way for a while, from the far end back,
  taking the places in the order of how much more than their cells and
  corners it costs to go on from them. For the places it gets to, that
  is what going on from there really costs. For every other place it
  says how much more than the count that costs at the least: a way from
  there has to come past the places the search back stopped at. With
  that counted in, the search from the near end leaves alone the places
  that only looked as if they led somewhere. It goes back from one
  place in sixteen, and the two together go on from less than half the
  places the one did.
- **Little for each place.** The places reached are kept in trays by
  what they cost (`reached`), not in a heap that has to be put in order
  again for every one of them, and what a step and a corner cost at a
  crossing is worked out when the search first comes to it, which it
  does to a part of them only.
- **The same route as ever.** Of the ways that cost the same, which one is
  taken does not depend on the order the places are come to in. It is
  said by a rule: a place is come to from the place before it that was
  itself the cheapest to get to, and of two as cheap from the first in the
  grid. That is the route a search finds which goes on from the cheapest
  place reached so far with nothing to guide it (Dijkstra's algorithm),
  as this one did at first. Which places the search goes on from makes
  no difference to it, as long as it has gone on from every place that
  could be on a cheapest way. That search is kept in the tests
  (`searchAlongPlain`), and `TestSearchFindsWhatThePlainOneDoes` checks,
  for thousands of lines among random boxes and in crowded drawings, that
  the two find the same route, cell for cell, at the same cost.

It is made with few boxes and lines first, to be quick: the boxes near the
two ends and no lines. If the route found reaches further, the boxes near
it are taken in; if it passes behind a box, all the boxes there are; if it
runs along another line, the rows and columns beside that line; and if it
passes through a cell kept free for another line, the ones beside that
cell. Then it is made again, until a route needs nothing more. Every search
counts all the boxes and lines for what a route costs. With thirty boxes a
key that moves a box with five lines takes about 10 ms.

**No way round.** Passing behind a box is not ruled out, it only costs more
than anything else. So a line that boxes shut in on every side, or shut off
against the edge of the canvas, or whose box has no cell left to leave
through (see A way out), still has a route: the one with the fewest
cells out of sight, and of those the one with the fewest corners. It stays
attached at both ends, the move is not stopped, and the status line says
`No way round: a line passes behind a box` (`Drag.Behind`). As soon as a
step leaves a way round, the line takes it.

**Boxes that touch.** When the boxes at the two ends of a line touch or
overlap so that an end has no free cell to leave through, nothing keeps the
line in sight, and the route that hides least of it can be one all the way
round both boxes. Such a line takes the short way instead, between the
boxes and behind them, where they cost it nothing. It is back as it was when
the boxes are apart again.

**Lines drawn together.** Two lines that have two or more cells in a row in
common when a move begins, such as two that leave a box together and part
further on, were drawn to share them and may go on doing so. Any other two
are kept apart. The lines of one move are routed one after the other in the
order they were drawn, each keeping apart from the ones before it.

### In steps

Move and resize change the document at every key (`Document.Drag`). The
lines that follow are routed from the route they had when the drag began,
not from the one the last key left them with. So only where the boxes are
matters, not how they got there: a box taken away and brought back has its
lines exactly as they were, and `Esc` has nothing to put right that going
back by hand would not. That holds for the lines that make way for a box as
well, and for which lines keep apart from which: every step starts from the
routes the lines had when the drag began, routes them in the same order, and
shows each of them only the ones routed before it.

A step that would leave an attached end without its cell beside the box,
which is at the edge of the canvas, is cut down like a step that would take
a shape off the canvas. A box with a line on its right side stops one cell
short of the right edge.

### A box with many lines

Every step routes again every line that follows, one after the other,
each keeping apart from the ones before it. For a box with a few lines
that is hardly felt. For a message bus with forty arrows on it, in a
drawing of two hundred boxes where the lines are crowded, it is eighty
searches and more, which take 30 to 150 ms on one processor and 85 on
average where the drawing is most crowded. A key held down asks for
thirty steps a second. None of the work can be left out without the
lines coming out otherwise, so what is done is about who does it, when,
and how often.

**A place is worked out once.** What a step leaves depends on where it
ends and on nothing else (see In steps): not on where it began, nor on
the steps before it. So a drag that many lines follow keeps what a step
to each place came to, by how far the place is from where the drag
began: the lines that were routed again, with their ends, or that the
step cannot be made (`ahead.go`). A step to a place that is known is
made by putting those lines where they were, and takes no time. The box
is back where it has been at once, which is what turning back is.
`TestAPlaceIsTheSameHoweverItIsComeTo` checks what this rests on, with a
box taken to the same places by different ways.

**Places are worked out before they are asked for** (`Drag.Ahead`). The
editor says after every step where the arrow keys are likely to take the
box next (`stepsAfter`): the same step again, one to either side, the
step back, and then up to eight steps on the same way, since a key that
has been pressed may be held. Once it has come three times in a row it is
taken to be held, and the steps on come before the ones to the sides.
Those places are worked out in that order by as many hands as the
machine has processors, each on a copy of the drawing that it takes from
place to place.

- A place worked out ahead is worked out by the code that makes any
  step, on a copy that has everything a step goes by, so it is what
  `Move` would have left. `TestAStepWorkedOutAheadIsTheStepMoveMakes`
  moves two drawings alike, one of them with places worked out early,
  guessed rightly and wrongly, waited for and not.
- What is no longer wanted is given up at the next line it comes to,
  and a hand gives way after every line to whatever else is waiting, so
  the keys and the screen are not held up on a machine where the hands
  have every processor.
- All that is kept is dropped if anything but the drag changes the
  drawing, which is checked at every step, and when the drag resizes or
  arranges instead of moving. Nothing is kept for a drag that fewer than
  eight lines follow, for a move on the grid, where a step is as long as
  the way to the next line, or for a drag by the mouse.

**A key is not kept waiting** (`Editor.stepBy`). A press of an arrow key
is a step if the step is known. If it is not, the box goes at once to
the furthest place on the way that is known, if there is one, and the
presses that would take it further are owed: the place they ask for is
put first of what the hands work out, and the editor goes back to the
keys and the screen. When a hand has done with a place it says so
(`Drag.Progress`), and the program, which waits for that as it waits for
keys, lets the editor catch up and paints (`app.Run`,
`Editor.CatchUp`). So when the keys come faster than the places can be
worked out, the box is shown in fewer places than the keys asked for,
several cells apart, and is never further behind than the one place
that is being worked out. When the key is let go, there is that one
place to wait for and no more.

- A key of another kind, or an arrow that points another way, comes
  after the presses that are owed, which are waited for then
  (`Editor.Settle`). `Esc` takes the move back and waits for nothing.
- A script is keys without times, so nothing is owed after any of its
  keys: `Headless.Paint` settles first. `TestAKeyHeldDownIsCaughtUpWith`
  and `TestRunCatchesUpWithAKeyHeldDown` give the editor keys faster
  than it can follow and check that it ends where the keys would have
  taken it one by one, and `TestTheViewFollowsAStepWhenItIsTaken` that
  the view is where it would have been.

**Keys that pile up** (`Editor.HandleKeys`). A terminal goes on taking
keys while the editor is busy, and gives them over together. The same
arrow key several times over, while a selection is being moved, is a
step for each press as long as the steps are known. Where nothing is
worked out ahead, they are one step that many times as long, taken like
a jump: as far that way as the selection can go. Where nothing stops
it, that is where the keys would have taken it one by one; where a step
in between would have been refused, the long step is cut short or
refused as a whole, as a jump is. Of the cells the mouse was dragged
through, only the last is looked at: a drag goes to where the mouse is
from where it began, so the reports in between change nothing
(`TestDragsThatPileUpEndWhereTheMouseIs`).

With forty arrows on the box that is moved, on a machine with four
processors:

- A key held down that repeats thirty times a second has the box on
  screen 15 ms after each press, in every cell of the way, and the box
  stops with the key. Turned round, it is back in the cell before in
  10 ms, and so on all the way back.
- Keys tapped 80 ms apart, with a turn at every other one, are each on
  screen in 10 to 40 ms; 50 ms apart, in 15 to 70.
- Four hands work out 38 places a second where the drawing is most
  crowded. A keyboard that repeats forty or fifty times a second is
  faster than that: the box is then shown in three places of five to
  four of five, up to six cells apart, a tenth to a quarter of a second
  behind the key, and stops a sixth of a second after it.

With two processors a key at thirty a second has the box shown in two
places of three, 150 ms behind, and with one in two of five, 200 ms
behind and up to six cells apart; it stops 150 and 275 ms after the key.
Keys tapped 140 ms apart are on screen in 12 ms on either, and going
back is as quick as with four. With every step worked out when its key
came, as it was at first, a step took half a second and more, and a key
held for two seconds went on moving the box for most of a minute.

### Moving the end of a line

In `r`, an attached end moved along its side slides along it, as far as the
cell before the corner, and the line is routed again. Moved any other way it
comes off and is free. So does an end that the move of another point takes
off its side; while it stays on the side, it stays attached. When the change
is finished, a free end that is on a box, or one cell short of it, is joined
to it like any other. That is how an end is put on another side or another
box.

## Selecting

The selection is a set of shape IDs kept by the editor; the document knows
nothing about it.

Selected shapes carry `◆` marks as well as the highlight colour, so the
selection can be seen without colour and in a screen read back as text. The
marks are put on top of the finished drawing; they are not part of it.

- A box has one in the middle of each side, and a line one in the middle of
  each straight part (`Document.Midpoints`). That leaves corners, ends and
  most of every side as they are, so the style of a selected box can still be
  seen. Drawing the border of a selected box differently is not an option,
  since how the border is drawn is the box's style. Where the middle is
  hidden behind a box, the mark goes on the nearest part that shows.
- A text has nothing to carry a mark without covering a letter, so it gets
  one in the cell before and the cell after each of its lines, on top of
  whatever is there.

A mark in the middle of a side often sits where a line joins the box, and
covers that join while the box is selected.

### Which shape is picked

Several shapes can be in the cell under the cursor. `Document.Pick` puts them
in order, and `s` takes the first. The rule is that what shows in the cell
comes before what is hidden there:

1. A text with a character in the cell. Text is always drawn on top. Of two
   texts, the later one, whose character is the one showing.
2. A box whose border shows in the cell. On a border it is the box that is
   meant, also where a line joins the border or runs along it. Where two
   boxes share a border cell, the one on top first.
3. A line that shows in the cell, the later one first where lines share
   it. Where lines only cross, the one going down is the one that shows, so
   it comes before the one going across. So a line is picked on its own
   cells, off the borders: between boxes, and inside a box if it shows
   there, like a divider.
4. Boxes the cell is inside of, top down in the order they hide each other: a
   box inside another before the one around it, otherwise the later before
   the earlier. Anywhere inside a box counts, since boxes are opaque.
5. Lines passing through the cell hidden behind a box, the later one first.

Pressing `s` again in the same cell takes the next shape in that order, and
after the last the first again, so everything under the cursor can be reached,
hidden shapes included. The status line says which one it is and how many
there are. `a` always acts on the first.

An area takes the shapes that lie wholly inside it, not the ones it only
touches. That way the contents of a container can be marked without the
container, and a shape is never taken by an area that cuts through it.

### Clicking

A click with the left mouse button is `s` with the cursor on the cell that
was clicked: the cursor goes there and `selectUnderCursor` does the rest
(`Editor.press`). So nothing about picking is written twice. What shows
in the cell comes first, a group is picked whole, what is locked is passed
over with the same words in the status line, and a second click on the
cell takes the next shape under it. `s` goes on from a click and a click
from `s`, since both leave the cell in `pickedAt`.

- **On nothing.** A click on a cell with no shape in it moves the cursor
  and leaves the selection as it is, which is what `s` does there. It
  says nothing: `s` says to put the cursor on a shape, and here the
  cursor is where it was put.
- **Which cell.** `Editor.cellAt` turns the column and row of the screen
  into a cell of the canvas, by the view and the room the rulers take. The
  status line, the rulers and what the screen shows beyond the edge of the
  canvas are no cell.
- **When it picks.** A click is the button going down and let go in the
  same cell. The button going down picks, so that what it picks can be
  dragged at once, unless something in the cell is selected already. Then
  nothing changes until the button is let go: if the mouse has not left
  the cell, that is the click, and it picks as `s` would have, which in a
  cell that `s` or a click has just picked in is the next shape under it.
  If the mouse has left the cell it is a drag, and a drag takes what is
  selected (see Dragging). Either way a click leaves what `s` leaves
  there.
- **Modifiers.** A click with Ctrl, Alt or Shift held does nothing. They
  are left for what is to come, such as adding to the selection.
- **Only in NORMAL mode, so far.** Everywhere else the button going down
  is passed over like a key that has no meaning: it does not answer a
  question, place a corner or end the typing, and the message that is up
  stays. The same goes for a click that is on no cell, and for what else
  a mouse reports, which the decoder gives as `Unknown`: the other
  buttons, the wheel.
- **The view stays.** See Scrolling.

`TestClickSelectsWhatSSelects` runs two editors on one drawing, clicks in
the one and moves the cursor and presses `s` in the other, and compares
the whole screen after each. `TestRandomClicks` mixes clicks with keys.

### Dragging

Pressing the button on a shape and moving the mouse moves the selection,
as `m` and the arrow keys do. The first report of the mouse in another
cell than the button went down in begins the move (`Editor.dragTo`): the
editor is in MOVE mode from there, with the same `grab` and the same
`Drag` as a move with the keys, and letting the button go finishes it as
`Enter` does (`Editor.drop`), with line ends joined and attached and one
step for undo. `Esc` puts everything back. Nothing about moving is written
twice either: lines follow their boxes, a group moves whole, a line moved
by itself comes off its boxes.

- **What is dragged** is the selection, which the button going down has
  just made the shape under it, or left alone if that shape was selected
  already. So several selected shapes are dragged by any one of them, and
  a shape that was reached by a second click, under another, is the one
  that moves.
- **How far.** As far as the mouse is from the cell the button went down
  in (`held.at`). That is worked out from where the mouse is at each
  report, and the selection is moved there from where it began
  (`held.home`, a `Drag.Mark`), not on from where the last report left
  it. A terminal reports the mouse a cell at a time, leaves cells out
  when the mouse is fast and sends some twice; none of that shows, and
  the mouse back on a cell gives the drawing it gave before. Moving on
  from the last place would not: a step that is cut short is cut along
  the way it was taken, so where the selection stopped would depend on
  where it came from.
- **Where it stops.** At the edge of the canvas, and where a line needs
  its cell beside a box, on the straight way from where it began to the
  mouse (`Drag.Move`). The status line says so, and the selection comes
  away again when the mouse comes back.
- **On the grid** (`dragToLine`) the selection lands where the keys would
  take it: on the places `Document.BeyondSpan` gives one after the other.
  It goes to the one nearest to where the mouse would have it, and to the
  one further right or down from half way between two. With the mouse in
  the column or row it set out from, the selection is in its own, on a
  line or not, so a drag there and back changes nothing. It goes there in
  one move from where it began; if there is no room for that, it goes
  from line to line that way for as far as there is room, each step all
  the way or not at all, like the keys (see All the way or not at all).
- **The cursor** is on the cell under the mouse, or the nearest cell of
  the canvas in view when the mouse is on the status line, the rulers or
  beyond the canvas (`Editor.cellNear`), also when the selection has
  stopped short of it. The view does not move (see Scrolling), so a drag
  ends in the part of the canvas that is on screen. Further than that is
  for `m` and the keys.
- **Keys during a drag.** A key takes over from the mouse (`Editor.held`
  is let go of): `Esc` and `Enter` end the move as they always do, an
  arrow key moves the selection on, and what the mouse reports after
  that, until its button goes down again, is passed over.
- **By a corner** of a box the drag resizes (see Dragging a corner).
- **A button that is never let go.** A terminal does not always say that
  the button was let go, as when that happens outside its window. The
  move is then still on, as the status line shows. `Enter` or `Esc` ends
  it, and so does the next time the button is let go.
- **What is passed over** changes nothing, the message that is up
  included: a drag that did not begin on a shape that can be picked, or
  began with a modifier held or in another mode, and the mouse reported
  again on the cell where the button went down, which is still a click.

`TestDragDoesWhatMDoes` runs two editors on one drawing, drags in the one
and presses `s`, `m`, the arrow keys and `Enter` in the other, and
compares the drawing and the screen, with the mouse reported for every
cell, for the last one only, and not at all before the button is let go.
`TestRandomMouseDrags` drags at random among random keys and checks at
every report of the mouse what the comment on it says.

### Dragging a corner

A drag that begins on a corner of a box resizes instead of moving, as `r`
and the arrow keys do. It is the same drag in everything but what it
changes. `dragTo` decides at the first report of the mouse in another
cell (`grabCorner`): the editor is then in RESIZE mode, with the `grab`
that `r` would have made with the cursor on that corner. Each report
takes the corner from where it began (`held.home`) to where the mouse
would have it (`cornerTo`), with `Drag.Resize` or `Drag.Scale` as the
keys use them, so lines follow and their ends are pushed along the same
way. Letting the button go finishes as `Enter` does, `Esc` puts
everything back, and a key takes over as in a move: an arrow key moves
the corner on, and `Tab` goes to the next one.

- **Which cells.** The four corner cells of a box that is selected. The
  button going down selects first, as for any drag, so one press and one
  movement on a corner of a box that is not selected resize it. What it
  selects is what `s` selects: on a corner with a text on it that is the
  text, which is then moved, and the box is reached by a second click.
  Every other cell of a box moves it, the ones next to a corner
  included. No cell near the corner counts as the corner: a border of
  three cells would have none left to move the box by.
- **Several boxes.** With more than one box selected, that corner of
  each of them goes by as much, as with `r`, and the box under the mouse
  is the one whose size the status line shows (`grab.lead`). Where two
  selected boxes have a corner in the cell, it is the corner of the one
  that `s` would pick first.
- **A group.** A selection with a group in it is resized as one, by the
  corners of the area it takes up (see Resizing a group). Those are the
  corners for the mouse too: the button must be on a corner of a box
  that is also that corner of the area. A drag by any other corner of
  its boxes moves the selection. Resizing that one box would be what
  resizing a group is there to prevent, and taking hold of a corner of
  the area that is somewhere else would make the area jump.
- **Where it stops.** Where the keys stop it. A box stays 2 by 2 at the
  least and on the canvas, so the mouse going past the opposite corner
  leaves the box as small as it gets and does not turn it over. The
  status line says why the corner is not under the mouse, and it comes
  away when the mouse comes back. Shapes that are resized as one may
  take the corner on past the mouse instead, to the next size they can
  have (`Drag.stretch`).
- **On the grid** the corner lands where the keys would take it
  (`cornerToLine`): on the grid line or guide nearest to where the mouse
  would have it, counted from where it began, half way between two on
  the one further right or down, and in its own column or row when the
  mouse is in the one it set out from. It goes there in one step from
  where it began. If there is no room for that, it goes from line to
  line that way for as far as there is room, each step all the way or
  not at all.
- **The cursor** is under the mouse, as in any drag, and not on the
  corner, where `r` keeps it: the two differ when the corner has stopped
  short or has landed on a line beside the mouse. The view must not move
  while the mouse says where things go (see Scrolling), and a corner can
  land where the view would have to. A key that takes over puts the
  cursor on the corner.
- **A box that is all corners.** A box of 2 by 2 has no other cells, so
  the mouse resizes it and never moves it; `m` does.
- **Not the end of a line.** `r` on a line moves one of its points. The
  mouse does not: a line is dragged whole from any of its cells, the
  ends included. A short line is little but ends, and taking it off a
  box by dragging it is what a drag of a line is for.

`TestDragACornerDoesWhatRDoes` is `TestDragDoesWhatMDoes` for the corners,
against `s`, `r`, the arrow keys and `Enter`. `TestDragBesideACornerMoves`
goes through the cells that are not corners, and `TestRandomMouseDrags`
puts the button on a corner in one drag out of five.

### Moving and resizing

Both change the shapes in the document as the keys come in, the same way
typing goes straight into a label, so the drawing on screen is always the real
one, joins and hidden parts included. `diagram.Remember` keeps what is needed
to put the shapes back, which is what `Esc` does.

- **Move.** The selection moves as one. At the canvas edge it stops as one
  too: a step is cut down to what the shape nearest the edge can take, so the
  shapes keep their places relative to each other. Lines attached to boxes
  that move follow them (see Connectors).
- **Resize, boxes.** The arrow keys move one corner and the opposite corner
  stays. It starts with the corner nearest the cursor, and `Tab` goes round
  clockwise. With several boxes selected the same corner of each moves by the
  same amount, as far as the one with the least room allows: no box gets
  smaller than 2 by 2 or leaves the canvas. Texts selected along with boxes
  are left as they are, and so are lines, apart from the ends that are
  attached to a box that changes.
- **Resize, a group.** With a group in the selection, the arrow keys move
  one corner of the area that the selected shapes take up together, and
  the shapes keep their places in it in proportion (see Resizing a
  group).
- **Resize, a line.** The arrow keys move one point of the line, an end or a
  corner, and the rest follows so that every part stays straight
  (`Document.MoveLinePoint`). A part the point moves along gets longer or
  shorter. A part it moves across is carried along, which moves the point at
  its other end too: moving a corner sideways takes the upright part with it.
  The end of a straight line moved off its row or column gives the line a
  corner, as when it was drawn. A part shrunk to nothing goes, so a bent line
  whose end is brought level with its start is one straight line again. Only
  one line at a time, since each has its own points.

When either is finished with `Enter`, line ends are snapped and attached as
they are when a shape is placed. A line end that is neither on a box nor
attached to one stays where it is when a box moves.

### Copying

The clipboard belongs to the editor and holds copies of the shapes as they
were when `c` or `x` was pressed; what happens to the originals afterwards
does not change it, and pasting does not empty it. It is not the system
clipboard: text pasted into the terminal is still typed into a text.

`Document.Paste` adds copies of shapes as new shapes with new IDs, drawn on
top of everything else. They keep their order and their places relative to
each other, and no line is routed again. That is what keeps a line joined to
boxes copied with it: its ends are on the same cells of the copies as they
were on the originals, and where it was attached to a box it is attached to
the copy of that box. A line copied without its boxes is a line with free
ends. The editor then joins what the paste has put on a box, as after any
other change.

The copies go where the top left corner of the area they take up is on the
cursor, with two exceptions:

- Where they would not all be on the canvas, they go as near as they can.
- Where one of them would lie exactly on a shape just like it, they all go one
  step down and right (two columns and a row), and on until none does; at the
  canvas's far corner the steps go up and left. Without this, pasting twice
  in one place, or pasting with the cursor where it was when copying, would
  put a shape under its double where nobody can see it. A box counts as lying
  on any box of the same place and size, since it would hide it.

Both say so in the status line. The pasted shapes become the selection, so
`m` moves them straight away.

Duplicate is the same paste, made where the selection is. The copies
therefore step off the originals by themselves, and off earlier duplicates.
It does not touch the clipboard.

`c` and `+` do no harm, so with nothing selected they take the shape under
the cursor, as `m` and `r` do. `x` and `d` only ever take what was selected.

### Setting a style

`1` to `5` give every selected box the style single, double, rounded, heavy
or dashed, and the status line then lists which key is which. Lines and
texts selected along with boxes are passed over. With nothing selected the
keys take the box under the cursor. A new box is single.

### Setting arrow heads

`>` puts an arrow head on the end of every selected line, the end it was
drawn to, and `<` on its start. With several lines selected a key puts the
head on all of them, or takes it off if they all have it. Boxes and texts
selected along with lines are passed over. With nothing selected the keys
take the line under the cursor. A new line has no heads unless the same keys
were pressed while it was being placed.

## Groups and locks

### What a group is

A group is a set of shapes that are picked, moved, resized, copied and
deleted as one. A group can be in a group, and so on (`group.go`).

Nothing in the document is a group. Each shape has the IDs of the groups
it is in, from the innermost out, and a group is there for as long as
shapes name it; its ID comes from the same count as the IDs of shapes.

- **Why not an object that holds its shapes.** The shapes of a document
  are one list in drawing order, and everything goes by that list: what
  covers what, picking, the raster, the file. A group that held its shapes
  would take them out of it, and grouping two shapes with a third drawn
  between them would have to change what covers what. As it is, grouping
  changes nothing that shows, a group cannot be empty, and the code that
  draws, routes and saves shapes never meets a group.
- **What it gives for nothing.** The groups a shape is in are part of the
  shape, so a `Snapshot` has them, and undo puts groups back without
  knowing that there are groups. A copy has them too (`Clone`), which is
  how the clipboard remembers a group after it was taken apart.
- **What holds.** A group is in one group at most, and has two members or
  more, a member being a shape or a group directly inside it. `Group`,
  `Ungroup` and `Paste` keep it so. When a shape goes, by `Remove`, a
  group left with one member goes too, and that member is in the group
  that the group was in. The tests check it at every step
  (`checkGroups`, `misgrouped`).

**Nesting and ungrouping.** `Group` takes shapes and makes one group of
them and of everything grouped with them: the groups among them stay as
they are, inside the new one. What is picked is always the outermost
group (`Shape.Group`), and `Ungroup` takes away that one alone, so what
was directly in it is on its own again: shapes, and the groups one level
further in. The editor leaves all of it selected, so `G` pressed again
goes on to those.

### Picked as one

The selection is still a set of shape IDs; what makes a group act as one
is that the selection is always whole groups (`Editor.unitsAt`).

- `s` on any shape of a group selects all of it, and where several things
  are under the cursor, a group counts once among them, in the place of
  the first of its shapes there (see Which shape is picked).
- `a` adds a group whole and takes it out whole. An area takes all of a
  group or none of it: a group with a shape that is not wholly inside the
  area is left out, like a shape that the area cuts through.
- `m`, `r`, `c`, `+` and the style and arrow head keys, which take the
  shape under the cursor when nothing is selected, take its group.

So every command that acts on the selection acts on groups without a line
of its own for them: a move takes the group, lines attached to its boxes
follow as they follow any box that moves, `d` and `x` remove all of it,
the style keys go to every box in it.

There is no way to select one shape of a group but to ungroup it. `e` is
not a selection: it edits the label or text under the cursor where it is,
in a group or not.

**Copies.** `Paste` makes groups of the copies as the shapes are grouped,
with new IDs: the copies of a group are a group, and the groups inside it
are groups of the copies. The clipboard holds copies made while the
shapes were in the drawing (cut copies before it removes), since a group
is nothing but what its shapes say.

### Resizing a group

A box is resized by a corner, and several boxes that are selected together
each by the same amount (see Moving and resizing). Neither is what
resizing a group should do: its boxes would grow into each other. A
selection with a group in it is resized as one thing instead (`scale.go`):
the corner that moves is a corner of the frame, the area the shapes take
up together, and every shape keeps its place in the frame in proportion.

- A box has its four sides where they belong in the new frame, so it
  moves and changes size, and boxes that were in line still are. Each
  side goes to the nearest whole cell, so two boxes of one size can come
  out a cell apart in size.
- A text starts where it belongs, or as near to that as leaves it inside
  the frame, and stays as long as it is. A line that is attached to none
  of the boxes has its points where they belong.
- A line attached to one of the boxes follows, as when a box is moved: its
  ends are as far along their sides as they were, in proportion
  (`Drag.spread`), and it is routed again. If it is one of the shapes, it
  is routed from the route it had as that route would be in the new frame
  (`Drag.hints`), so its bends keep their places in the frame, and a free
  end goes where it belongs. A line from one of the boxes to a box
  outside is routed from the route it had, and stays on both.
- A line that is in a group and on a box outside the shapes stays on it,
  as it does when the group is moved. A free end of it goes where it
  belongs in the new frame, and the line is routed again from its route
  as that would be in the frame; with both ends on boxes outside it
  stays as it is. If such a line would be left with no length, the frame
  cannot have that size.
- A line that is in no group and on boxes outside the shapes comes off
  those, as it does when it is moved without them.

A step is worked out from the shapes as they were when the resize began
and the frame as it is to be, not from what the last step left
(see In steps). Rounding therefore does not add up: a frame made smaller
and brought back has every shape where it was, and `Esc` puts back the
rest.

The step is cut down to what every shape can take. No box gets smaller
than 2 by 2, no line loses its length, nothing leaves the canvas, and a
line still has its cell beside the box. Made as small as it goes, a group
is rows and columns shared between shapes that had their own.

Which sizes the shapes can take is found by trying, since rounding makes
it irregular: a box can have its two rows in frames of 4 and of 6 rows and
only one in a frame of 5. A key that would stop at such a size goes on to
the next one the shapes can take, so the corner is never stuck one cell
short of a size that works (`Drag.stretch`).

The frame is outlined in dots while it is resized, on the cells that are
blank, like the area of `v`. It is not kept anywhere: it is what the
shapes take up when `r` is pressed.

### Locks

A locked shape is one that the editor does not pick. `k` locks what is
selected, which is then no longer selected; `K` unlocks the locked shape
under the cursor and selects it.

- **One rule.** Whatever picks shapes passes over what is locked: `s`,
  `a`, an area, and the commands that take the shape under the cursor.
  Since everything that moves, changes, copies or deletes shapes goes by
  the selection, none of it can reach a locked shape, and no command
  checks for locks itself. `e`, which goes by the cursor and not by the
  selection, is the one that has to ask (`editUnderCursor`).
- **With its group.** A shape counts as locked if any shape grouped with
  it is (`Document.Locked`), and `Lock` locks and unlocks whole groups.
  So a group is either locked or not, also one from a file written by
  hand with `locked` on a single shape of it.
- **What a lock does not stop.** The document refuses nothing on account
  of a lock; it only keeps it. A line attached to a locked box follows
  the box at its other end, a locked line follows its boxes and goes
  round a box put on it, and a line drawn to a locked box is attached to
  it. A lock is against picking a shape up by mistake, and a line that
  stayed behind when its box moved would be a drawing torn apart.
- **Copies are not locked.** A copy is made to be put somewhere.
- Nothing on the canvas shows a lock. The status line says that a shape
  is locked when a key would have picked it.

`TestRandomKeysWithGroups` presses the keys that select, group, lock,
move, resize, copy, delete and undo at random in a drawing with
connectors, and checks at every key that the groups are groups, that the
selection is whole groups with nothing locked in it, that locked boxes
and texts are as they were, and that every line is on its boxes. Random
keys seldom have two things selected when `g` comes, so the test makes
the groups it is about itself: every round begins with a group inside a
group, of three things chosen at random, and another is made when none
is left. The group stays selected, so the keys that follow are for it.

The tests that make their own cases from a seed get it from
`internal/seeds`: the one they run with by default, the one in
`MINIDRAW_SEED`, or, with `MINIDRAW_SEED=list`, every seed of
`seeds.txt` in turn, each as a subtest. The list is of the seeds the
tests have been run with, so that the same ones are run again.

## Tidying

`T` and a second key put the selected shapes in line, spread them evenly
or make them one size (`diagram/tidy.go`, `editor/tidy.go`).

### What is tidied

A unit: a shape that is in no group, or a group, which counts as one
shape. Where a unit is and how large is the area that its boxes, its
texts and its lines that are on no box take up together.

- **Connectors are not tidied.** A line with an end on a box follows its
  boxes, here as everywhere. Selected by itself it is no unit, and in a
  group it does not count for the group's area. That area must not
  depend on how a line happens to be routed, or tidying twice would not
  give the same as tidying once.
- **Locked shapes are not tidied.** They cannot be selected, so the
  editor never passes one; `Document.Tidy` leaves out what is locked all
  the same, and the others are tidied as if it were not there. It does
  not count for where the outermost edge is, and nothing keeps off it.
- **Sizes are for boxes and groups.** A text is as long as its words and
  a line as long as it was drawn.

### The ways

- Edges go to the edge that is furthest out: the leftmost left edge, the
  lowest bottom edge.
- Centres go to the middle of the area that all the units take up
  together, counted in half cells. A unit whose middle falls between two
  cells cannot share a centre with one whose middle is a cell, so it is
  half a cell to the left of it, or above. The middle itself is nudged by
  half a cell, if need be, to where the widest unit can have its centre:
  then every other unit is inside the widest one afterwards, the area
  they take up is that unit's, and tidying again finds the same middle.
- Spreading takes the units in the order of their centres, leaves the
  first and the last where they are, and shares out the cells that are
  left over between them as gaps. The gap after unit k of n ends at
  k/n of the spare cells, rounded, so the gaps differ by one cell at
  most and the rounding does not add up along the row. Where the units
  have less room than they need, the spare cells are fewer than none and
  they overlap evenly.
- Sizes go to the widest and the tallest, since a box that is made
  smaller cuts its label. A unit grows by its bottom right corner: a box
  as `r` resizes it (`Drag.Resize`), a group as `r` resizes a group
  (`Drag.Scale`), by the area of its body.

Tidying goes by the outermost edge and the largest size, not by a shape
that was picked first: the selection is a set, with no first.

### All at once

Units that are put in line or spread each go their own distance, and a
line between two of them has both its boxes moved. `Drag.Arrange` moves
all of them in one step and routes the lines once, from the routes they
had, for where the boxes are afterwards: what `Move` does for shapes that
all go the same way. Moving them one after the other would route such a
line twice, the second time from a route made for a place its other box
never stays in, and an end could change sides on the way.

A line goes along as it is when the boxes at its ends go the same way,
is routed again when they do not, and stays when neither moves. A line
of a group that is on a box outside it is treated as when the group is
moved (see Following a box).

A unit that cannot go all the way goes as far as it can. `Arrange` tries
the whole step, and if a shape leaves the canvas or a line has no cell
left beside its box, the units that line or shape belongs to are taken
one cell less far and it is tried again. The status line says how many
stopped short.

### Straight lines

When a box moves, an end stays on the cell of its side that it was put
on (see Following a box). For tidying that is not good enough: boxes in a
ragged row have lines between them that are straight because each end is
on the row the other is on, and with the tops in line those rows are
different rows, so every line would get a step.

So a line that ran straight from one box to another when the change
began is made straight again, if the two sides still face each other and
have a row in common, or a column for boxes one above the other
(`Drag.straighten`). Its ends slide along their sides to the row they
have to slide least for, and of several such rows to the one nearest the
middle of what the sides have in common. A cell that another line is
attached to is left to it. A line that had a bend was drawn to have one,
and its ends stay.

This is done in `Arrange`, and in `Scale` only when a group is resized
by tidying (`Drag.neat`). `m` and `r` are as they were: there the user
is moving things by hand and puts them where the lines should be.

### In the editor

`T` enters TIDY mode if there are two units selected, and the next key
tidies and goes back to NORMAL, so each way of tidying is finished in
the key that asks for it and is one step for undo (see What is a step).
A key that is not one of the eleven goes back without doing what it does
in NORMAL mode. The selection and the cursor stay, so the next `T`
follows at once.

Afterwards line ends that a shape has come to lie on are joined to it,
as after a move.

`TestRandomTidying` tidies random drawings in random ways and checks that
every shape is on the canvas, every line is on the boxes it was on,
groups have moved as one, what was locked or not given has stayed, the
shapes are in line, evenly spread or one size wherever nothing stopped
short, and tidying the same way again changes nothing.
`TestRandomKeysWithTidying` does it with keys, with undo and redo among
them.

## Grid, guides and rulers

### What they are

The grid is a line on every X-th column and every Y-th row of the canvas,
counted from the top left corner, which is on both. A guide is one more
line, on a column or on a row. Both are part of the drawing, with the
switch that turns the grid on and the one that shows the rulers: they are
in `Document`, in every `Snapshot` and in the file. That is what makes
them undo like everything else and come back with the drawing, with no
code for either: the history compares snapshots, and a snapshot that has
another grid or another guide is another drawing (see What is a step).

`diagram` only says where the lines are. `Beyond` is the first grid line
or guide at or past a place; `BeyondSpan` is the same for something with
two edges; `Nearest` is the line nearest to a place. Whether shapes land
on them is the editor's business, since a document is also changed by
tidying, pasting and reading a file, none of which have anything to do
with a grid.

A new drawing has a grid of 4 by 2, off. A cell is about twice as tall as
it is wide, so that is about square on screen, and it is the smallest
grid on which a box with a label of one row, three rows high, has both
its top and its bottom on a line.

### Landing

While the grid is on, an arrow key in a mode that changes the drawing
takes what it moves to the next line the way it points, instead of to the
next cell:

- **Placing a box or a line**: the other corner, or the end. Only the way
  the key points is changed, so the end of a line begun in the middle of
  a box's side stays on that row until it is turned. `b` first puts the
  cursor on the nearest grid point, so the first corner is on the grid as
  well; `l` does too unless the cursor is on a box or beside one, where a
  line is begun in order to be attached, which matters more.
- **Move**: the selection goes until its left edge, or its top, is on a
  grid line, or either of its edges is on a guide. The grid is for one
  edge only, so that a box which is not a whole number of grid cells wide
  still takes steps of one grid cell and always has its top left corner
  on the grid. A guide is for both, because the point of a guide is to
  bring things up to it, from either side. The edges are those of
  `Document.Body`: the boxes, the texts and the lines that are moved for
  their own sake. A line on a box that moves is not counted, even where
  it reaches further out than the boxes: it is the boxes that are put on
  the grid, and such a line may be routed round a box in its way at one
  step and not at the next, which would make the edge jump. Where the
  selection is nothing but lines of a group that boxes outside it hold,
  only their free ends move, so the edges are those of the area the free
  ends are in. A free end that would go into the box holding its line is
  pushed back out of it, which leaves the edge short of the line, so
  that step is not made, like any other that is cut short.
- **Resize**: the corner of the box the cursor is on, the other boxes
  changing by as much; the corner of the frame of shapes resized as one;
  the point of a line. An end that slides along the side of its box goes
  from cell to cell: it is on the box, not on the grid, and a side seldom
  has a grid line between its corners.

A jump goes to the first line that is as far as a jump or further.

The cursor in NORMAL mode goes from cell to cell as always. If it went
from line to line, most shapes could no longer be reached to be picked.

A text is typed where the cursor is. Texts are notes beside other shapes
and inside them, and a grid that boxes are drawn on has few rows a text
could go: the rows of the borders. Moved, a text lands like anything else.

### All the way or not at all

A step that Move, Resize or Scale cannot take in full is cut down to the
longest they can take (see Following a box). Off the grid that is what is
wanted; on it, a step cut short ends between two lines. So the editor
takes a mark first (`Drag.Mark`), asks for the step to the next line, and
goes back to the mark if the step went any other distance. The status
line says that there is no room.

Going back cannot be done by taking the same step the other way. That
brings the shapes back, but the lines that follow them are routed again
for the place, and where the shapes started is as the user drew it, which
is not always what routing gives. `TestMarkTakesAStepBack` counts how
often the reverse step would have left another drawing.

### On screen

The points of the grid are `·` and a guide is a line of `┊` or `┈`, with
`┼` where two cross. They are drawn in cells where the drawing has nothing
and no box is in front, so they are behind the shapes and never in a
label. A grid of 1 by 1 has a point in every cell and shows none.

The rulers take the first row of the screen and as many columns on the
left as the number of the last row has digits, and one more, which keeps
the numbers off the canvas and is where a guide on a row is marked.
`viewSize` is what is left, and scrolling, the cursor and the frame all
go by that. Along the top every tenth column has its number, written
from that column on, so a number that is half out of view shows the half
that is in it; a guide is marked with `▼` in place of the number it
falls on. On a screen with less than 16 columns or 4 rows left for the
canvas the rulers are left out, as the status line is on a screen of one
row.

Neither is in an export, which draws the shapes and nothing else.

### In the editor

`#` enters GRID mode and the next key does one thing and goes back to
NORMAL, as in TIDY: `g` the grid on or off, `c` and `r` a guide on the
column or the row of the cursor, or away with the one that is there, `u`
the rulers, and `s` the spacing, which is typed in the status line like
a file name. Each is a step for undo.

`TestRandomKeysWithGrid` presses random keys with the grid on, guides
coming and going and the screen changing size, and checks at every step
that what an arrow key moved is on a line, that a step which says it had
no room changed nothing, and that the drawing is the one the history has
and opens again as it is.

## Files

### The format

A drawing is a text file with a line for each shape, in the order the shapes
are drawn:

    minidraw 1
    canvas 400x200

    box 1 at 2,1 size 12x5 style double label "api"
    box 2 at 24,1 size 10x5 style rounded label "db"
    line 4 from 13,3 on box 1 via 18,3 18,2 to 24,2 on box 2 arrow
    text 6 at 2,12 "flow: api reads db,\nthen fills the cache"
    end

    grid  COLUMNSxROWS on|off
    ruler on|off
    guide column X
    guide row Y
    box   ID at X,Y size WxH [style NAME] [label "..."] [locked]
    line  ID from X,Y [on box ID] [arrow] [via X,Y ...] to X,Y [on box ID] [arrow] [locked]
    text  ID at X,Y "..." [locked]
    group ID of ID ID ...

It is made to be read, and to change little when the drawing changes
little, so that a file under version control shows what was done:

- **One shape, one line.** Moving a box changes the line of the box and of
  the lines attached to it, and nothing else. A label of several lines is
  still on one line, with `\n` for the breaks; `\"` and `\\` are the only
  other things a backslash is used for. Everything else in a label or a
  text is written as it is, in UTF-8, with no code point changed for
  another, so the file can be read and what was typed is what comes back.
- **IDs are kept**, not counted up again at every save, or deleting the
  first shape would change every line after it.
- **Only what is not plain is written.** A single border, an empty label, an
  end with no arrow and no box are what a shape has when its line says
  nothing about them.
- **One way to write a drawing.** The parts of a line come in one order and
  `Encode` puts nothing in that depends on anything but the drawing, so the
  same drawing is always the same bytes. That is also what makes a file
  that was saved here, opened and saved again, come out unchanged.
- **The first line** names the format and its version. A file with a higher
  number is refused by name, as written by a newer minidraw.
- **A group is one line**, after the shapes, with what is in it by ID:
  shapes, and groups, which have lines of their own. Grouping adds a line
  and ungrouping takes one away, and the lines of the shapes do not
  change. The lines come in the order of the groups' IDs and name their
  members in the order of theirs. A lock is the word `locked` at the end
  of the line of each shape that is locked.
- **Format 2 only where it is needed.** Groups and locks are format 2. A
  drawing with neither is written as format 1, exactly as it was before
  there were groups, so its file does not change and an older minidraw
  still opens it. An older minidraw refuses a format 2 file by name rather
  than open it without its groups.
- **Format 3 likewise.** The grid, the rulers and the guides are format
  3, on lines of their own after the canvas. A grid that is off and 4 by
  2, with no rulers, is what a drawing has when its file says nothing,
  and such a drawing with no guides is written as format 1 or 2.
- **The last line is `end`.** A file that was being written when the machine
  went down ends somewhere else, and is refused. Without that line a file
  cut between two shapes would open as a smaller drawing with nothing to
  show that half of it is missing.

**What is attached** is written as the box alone: `on box 2`. The side the
end is on, whether it meets that side from outside or from inside, and how
far along it is all follow from where the end is and which way the line
leaves it (`attachOn`), because an attached end is always on the border of
its box, in the place its attachment gives, with the line leaving straight
(`checkAttached` in the tests). Writing the side and the offset as well
would only let a file say two things at once. An end that is on a side the
line leaves straight away from is attached from outside; one on a side the
line leaves across the box, from inside, like a divider.

The cursor, the view, the selection and the clipboard are not part of the
drawing and are not in the file.

### Reading

`Decode` gives back the drawing or an error, never part of a drawing. The
error (`FormatError`) has the line it is about and says what was expected
there and what was found. It checks, in this order:

1. that the file is a minidraw drawing at all, and of a version this
   program reads, so that some other file is not called a broken drawing;
2. that it is whole, which is the `end` line;
3. each line: its words, and that the shape could be a shape of this canvas
   (a box at least 2 by 2, the parts of a line straight, everything on the
   canvas, characters that fit a cell, each ID used once);
4. the attachments, when every shape has been read, since a line may come
   before its box: the box is there, is a box, and the end is on its border
   with the line meeting it;
5. the groups, likewise: each has two members or more, which are shapes
   and groups of the file, none of them in two groups, and no group is
   inside itself.

Anything it does not know is an error: a word, a style, a kind of shape, a
comment. To pass over it would be to lose it at the next save without a
word. Blank lines, spaces and tabs between words or at the end of a line,
Windows line ends and a byte order mark are let through, since editors put
them there and they say nothing.

`TestDecodeRefusesEveryCutFile` cuts a file at every byte, and
`TestDecodeSurvivesDamage` changes, drops and swaps bytes and lines
thousands of times: each result is refused, or is a valid drawing that
saves and reads back the same. `FuzzDecode` checks the same of whatever
`go test -fuzz` comes up with. In the other direction, the random drags of
`TestRandomDrags` and the random keys of `TestRandomKeys` check at every
step that the drawing they have made comes back from its file unchanged.

### Writing

`file.Disk.Write` writes the drawing to a new file in the same folder,
makes sure it is on disk, and then renames it over the old file. The old
file is whole until the moment the new one is, and a failure at any point
leaves it as it was and takes the new file away again. The new file gets
the permissions the old one had, or those of any new file. A name that is a
link is followed, so the link stays a link.

Before anything is written, what is about to be written is read back with
`Decode` and compared. That can only fail through a mistake in the program,
and then it is better to say `Not saved` over a good file than to replace
it with one that will not open.

### In the editor

The editor knows the name of the drawing's file (`File`), and keeps the
drawing as it was last saved or opened, in the form it has in a file.
Whether there are changes to lose (`Modified`) is whether the drawing would
be written differently now. Nothing counts changes, so no command has to
remember to, and a change that is taken back, by `Esc` or by hand, leaves
the drawing unmodified again. Encoding a drawing of sixty boxes and the
lines between them takes about 0.1 ms, which is spent once a frame while
the file's name is in the status line.

- `w` saves to the drawing's file, and asks for a name if it has none. `W`
  asks for a name starting from the one it has.
- `:w` and Enter, typed in the command line (the mode COMMAND below), is
  the same save as `w`, with the same questions, `:w NAME` the same as
  `W` and the name, `:q` and Enter the same
  quit as `q`, and `:wq` and `:q!` the same as `w` and `y` at the question
  `q` asks.
- A name is typed in the status line (the modes SAVE and OPEN below), with
  a caret that the arrow keys, Home and End move. It is used as it is
  typed; nothing is added to it.
- Saving over a file asks first, unless that file is the one this drawing
  was read from or last written to (`onDisk`). So a new drawing named on
  the command line asks too if a file has turned up under its name.
- `q` and `o` ask first while the drawing is modified. `w` at either
  question saves and then goes on, to quit or to the name of the file to
  open; if the save fails, or is backed out of at the name or at the
  overwrite question, nothing more happens.
- Opening replaces the drawing only once the file has been read. A file
  that is refused, or `Esc` at the name, leaves everything as it was, the
  unsaved changes included.
- A file that holds a description opens as a new drawing made from it,
  which has no file; see Diagrams as text.
- Opening lets go of the selection and puts the cursor on the top left
  corner of the drawing. The view starts at the corner of the canvas if the
  whole drawing shows from there, as it did when the drawing was begun, and
  at the drawing otherwise: a screen of blank canvas would look like an
  empty file. The clipboard is kept, so shapes can be copied from one
  drawing to another.

A file named on the command line is opened before the screen is taken over,
so a file that is refused leaves the reason in the shell and exit status 1.
If there is no such file, the name is the one a new drawing will be saved
under, and nothing is written until it is. `-canvas` sizes a new drawing; a
file has its own canvas, and giving both is an error.

## Diagrams as text

A diagram can be written as text and opened as a drawing. The text is a
*description*: it says what is in the diagram, which is boxes, each with
a name and a label, and arrows from one box to another. Where the boxes
go is worked out from the arrows: in layers from the top down, each box
below the boxes that point at it.

    # the shop
    box web  "Web shop"
    box api  "API\nserver"
    box db

    web -> api
    api -> db

    box NAME ["LABEL"]
    NAME -> NAME

### Two kinds of file

A description is not another way of writing a drawing. A drawing says
where everything is and is written by minidraw, every time it is saved; a
description says where nothing is and is written by hand. So they are two
kinds of file, read by two readers (`diagram.Decode`, `lang.Parse`), and
a description is only ever read.

- **Which is which** is said by the file, not by its name: a file whose
  first word is `minidraw` is a drawing, and any other file is read as a
  description (`file.Decode`). A drawing has that word on its first line
  whatever its format, so no option, ending or first line is asked of a
  file written by hand. A name is used as it is typed everywhere else,
  and an ending would be one more thing to get wrong.
- **A name begins with a letter or `_`**, not with a digit. The lines of
  a drawing begin with `box` too, with the number of the box after it,
  so no line of a drawing can be read as a statement. A drawing that has
  lost its first line is refused, not opened as a new drawing of the
  boxes left in it; `TestDecodeTellsADrawingFromADescription` cuts a
  drawing at every byte and reads both halves.
- **Read whole or not at all**, like a drawing, with the same kind of
  error (`FormatError`: the line, what was expected, what was found). A
  word it does not know, a name used twice, a label without its quotes
  and a second label are errors, not something passed over. The first
  statement is looked at before anything else: if it is neither a box
  nor an arrow, some other file is said to be neither a drawing nor a
  description, and not a description with a mistake in it.
- **Comments are allowed** here, from a `#` to the end of the line, where
  a drawing has none. A comment in a drawing would be gone at the next
  save; a description is never saved.
- **A label is written as in a drawing**, by the same code
  (`diagram.Unquote`), and may hold what any label may (`CheckContent`).
  With no label the box shows its name; `""` is a box that shows
  nothing.
- **Words are broken at spaces and nowhere else.** A line is its words
  and quoted strings, with spaces or tabs between them, and no
  character ends a word by itself. That is what lets a name have a `-`
  in it, as the names of services do (`order-service`, `auth-gw`). An
  arrow is a word of its own between two names, `web -> order-service`;
  `web->order-service` is one word, which is neither a name nor an
  arrow, and the error says that the spaces are missing.
- **Names** are letters, in any script, digits, `_` and `-`, and begin
  with a letter or `_`. So nothing that begins with `-` is a name, and
  `->` and its like stay free to be words of the language; `.` and `>`
  are in no name, and `box` is not one. Allowing more later breaks no
  file; taking it back would. A name is also something a box can show,
  since it is the label where none is given.

- **An arrow names boxes that are there.** `web -> api` is a line from
  the box `web` to the box `api`, and both have a line of their own
  somewhere in the file, before the arrow or after it. A name that no
  box has is an error and not a new box: the commonest mistake in such
  a file is a name typed wrong, and it would otherwise show as one box
  too many, somewhere in the drawing. The boxes are looked up when the
  whole file has been read, as the boxes of a drawing's lines are.
- **An arrow is as little as it can be**: one head, on the second box,
  between two different boxes, once. `a -> a`, the same arrow twice,
  `a -> b -> c`, `<-`, `--` and a label after an arrow are all errors,
  which leaves every one of them free to mean something later.
  `a -> b` and `b -> a` are two arrows and two lines.

`Parse` gives a `Description`: the boxes in the order of the file, each
with its name, its label and its line, and the arrows in theirs, each
with the names of its two boxes. It knows nothing of cells or canvases.
A name is in the description only. The drawing has no use for it, and
its file no word for it: an arrow becomes a line that is attached to
two boxes by their numbers, like any other, so a drawing made from a
description is format 1.

### Where the boxes go

`Description.Drawing` makes the drawing, through the same `AddBox` the
editor draws with. Nothing in a description says where a box is, so it
is worked out from the arrows (`layout.go`): the boxes are in *layers*,
rows across the drawing that follow each other down, and a box is below
every box that points at it.

- **The layer of a box** is 0 if no arrow points at it, and otherwise
  one more than the lowest of the boxes that point at it
  (`Description.layers`). That is the longest way of arrows down to the
  box, so every arrow points down, whatever it has to pass, and no box
  is further down than its arrows put it: it has a box that points at
  it in the layer right above.
- **A circle** of arrows, `a -> b`, `b -> c`, `c -> a`, cannot have
  every arrow point down. The one that points up is the arrow that
  closes the circle: the arrows are taken in the order of the file, and
  one counts unless the arrows that counted before it already lead from
  the box it goes to back to the box it comes from. An arrow that does
  not count puts no box under another, and always points up, since its
  second box is somewhere above its first. So which arrow of a circle
  points up is not found by a search that could have gone another way,
  but said by the file: the one written last. `a -> b` with `b -> a`
  is the smallest circle, and the second of them points up.
- **A box with no arrows** is in layer 0, since nothing points at it,
  and a description with no arrows is one layer.
- **In a layer** the boxes are a row from left to right, in the order
  of the file, with four columns between two of them. Nothing is done
  about lines that cross: that is the order of the boxes in a layer,
  and is still to come.
- **Down the drawing** the first layer begins on row 1 and each of the
  others four rows under the tallest box of the one before. Four rows
  are what lines between two layers need: the row beside each layer is
  where the arrows that end on its boxes have their heads, and the two
  in between are for two lines to run along, each in a row of its own.
- **Across the drawing** the widest layer begins at column 2, and every
  other layer has its middle where that one has. A box with one box
  under it is then right above it, with a straight line down, and a box
  with three is above the second of them. It is the least that makes a
  tree look like one; putting a box above the boxes it points at,
  wherever those are in their layer, belongs with the order in a layer.
- **A layer is as wide as its boxes.** The canvas is 400 columns, and a
  row of boxes may be as long as that, less the margin either side: a
  layer of five boxes is wider than a screen of 80 columns, and the
  view scrolls. A row that was folded at 80 columns, as the rows were
  before there were layers, would put half of a layer under the other
  half, where it reads as the next layer. Only a layer too wide for the
  canvas is folded, and its second row begins where its first does, as
  far under it as the next layer is under that.
- **A box** is its label with a cell to spare either side: the longest
  line and four columns wide, the lines and two rows high. It is at
  most 76 columns wide, what a screen of 80 shows whole. A label with a
  line longer than the inside of that is broken into rows by the box,
  as in any box (see Labels), and the box is as high as the rows that
  makes. The size is asked of `LabelLayout`, so it cannot differ from
  what the box will show.

The canvas is that of a new drawing, 400 by 200, and as many rows more
as the layers need, up to the 10000 a canvas can have. A box that would
be below that is an error on its line: some 1400 boxes in a row, each
pointing at the next, are as many as there is room for.

`check` in the tests of the package says what a drawing made from a
description has to be: the boxes of the description in order, each on
the canvas and showing its whole label; every arrow from a box to one
below it, or up if it closes a circle; the boxes of each layer in a row,
one after the other, the layers one under the other and each in the
middle of the widest; then a line for each arrow, attached to its two
boxes with a head on the second, in a drawing that saves and opens
again. It works the layers out a second way (`layersOf`), by going over
the arrows until no box has to move down. `TestRandomDescriptions`,
`TestParseSurvivesDamage` and `FuzzParse` hold every drawing they make
to that.

### Where the arrows go

The boxes are placed first, and stay there. Then each arrow becomes a
connector between its two boxes (`Document.Connect`): a `Line` attached
at both ends, the same thing that drawing a line from one box to
another in the editor leaves, so that it follows its boxes from then
on, is saved in the file like any line, and is routed by the same code
(see Connectors). `Connect` knows nothing of layers. An arrow from a
box to the one right under it is a straight line down because that is
the best route there is, and one to a box further along the next layer
leaves through a side and comes in from above, with one corner, where
that way is clear.

What a line drawn by hand has and an arrow has not is a place on each
box. `Connect` finds one by trying:

- **Every side with every side**, but for a side that looks straight
  away from the other box. For each pair the two ends are given their
  cells as the ends of a line that changes sides are (`seat`, which
  `Drag.face` uses as well): where the line is straight if the sides
  have a row or column in common, in the middle of the side otherwise,
  and off the cells that are busy.
- **The best route wins**, as `course.score` counts routes. So two
  boxes side by side are joined straight across, two that lie up or
  down and to the side of each other by a line with one corner if the
  way is clear, and a box behind another by a line out through the top
  or the bottom and round, which is two corners where going out
  sideways would be four.
- **A busy cell costs** as much as three corners (`costSeat`): a cell
  of a border that another line is attached to, or one with another
  line running past right outside it, where this line would leave its
  box and have its head. A box three rows high has one cell on its left
  and one on its right, so the second line on that side goes out
  through the top or the bottom instead, and an arrow back, `b -> a`
  after `a -> b`, is a line of its own round the first.
- **Fewest tries.** The pairs are tried in the order of the least each
  could cost, its length and the corners its sides need with nothing in
  the way, and no further than the first that could not beat the best
  route found. Two boxes side by side take one search.
- **Side by side.** The route of one pair does not depend on the route
  of another, so where the machine has more than one processor the pairs
  of an arrow are routed at the same time, four of them on average. The
  arrow then takes the pair it would have taken had they been tried in
  turn: the first in the order above of the ones that cost least. A pair
  is not begun once one before it has a route that it could not beat,
  but one that was begun before that was known is searched for nothing,
  which one processor would not have done.
  `TestConnectIsTheSameOnOneProcessor` checks that the drawing is the
  same either way. The arrows themselves are routed one after the other,
  since each keeps apart from the ones before it.

`Connect` changes no line that is there: the new one keeps apart from
the others, as a line routed during a move does (`Document.apart`).
What an arrow gets therefore depends on the arrows before it, and
`Drawing` puts them in this order:

1. the arrows that are straight lines (`Document.ConnectStraight`), in
   the order of the file. Otherwise an arrow that has to go round could
   take a cell on the side of a box that a straight arrow, written
   after it, needs: a narrow box has two or three on its lower side,
   for the line down to the box under it and the line back up;
2. the others, in the order of the file, so that of two that want the
   same way the one written first has it. It is the rule the editor
   has for the lines of one move.

Nothing here moves a box or makes room, and that is the limit of it.
Two layers have two rows between them for lines to run along, two boxes
of a layer four columns, and a box as many cells on a side as it is
long. An arrow that passes a layer goes between two of its boxes, where
it finds a way, and has no place kept for it there. When more lines
want to pass than there is room for, they share cells, run through the
cell of another's head or close along a box, as the lines of a crowded
drawing do in the editor.

Routing is also what takes time. Twelve boxes and fifteen arrows open
in a hundredth of a second, sixty boxes and eighty arrows in a tenth,
and a hundred boxes with a hundred and twenty arrows in an eighth. Two
hundred boxes with three hundred arrows, which is a drawing so crowded
that the lines share cells, take two thirds of a second on a machine with
four processors and one second on one processor; they took six to seventeen
seconds when every search went on from the cheapest place with nothing
to guide it, and the pairs of sides were tried one after the other. An
arrow still takes seven or eight searches, two for each of its four
pairs of sides, and in a crowded drawing each goes through half its
grid, so the time goes up faster than the number of arrows.
`BenchmarkDrawingOfALargeDescription` measures it. The layers
themselves take no time to speak of: a thousand boxes and their arrows
are put in layers in a few thousandths of a second.

### Opening one

`file.Decode` returns the drawing and whether it was `described`, and
`Files.Read` passes that on. Everything that opens a file goes through
it, so a description is opened from the command line, by `o`, by
`-play` and by `-export`, which makes a picture from it without an
editor.

In the editor a described drawing is a new drawing that happens to have
shapes in it (`Editor.Open`):

- **It has no file.** The file that was named holds the description, and
  a save there would put a drawing in its place and lose it. So `w` asks
  for a name, as in any drawing that has none, and a name that is the
  description's is asked about like any file the drawing did not come
  from.
- **It has nothing to lose.** What it is compared with to see whether it
  has changes (`filing.saved`) is the drawing as it was made, not an
  empty one: quitting asks only once something was changed, since until
  then the description makes the same drawing again.
- **Opening it is a step** for undo like the opening of a drawing, back
  to the drawing that was open, in its file.

Nothing goes back from the drawing to the description. What is changed
in the editor is kept by saving the drawing under a name of its own,
and the description opened again makes the drawing as it was first
made.

## Undo and redo

`u` takes back the last change to the drawing and `U` makes it again
(`Ctrl+Z`, and `Ctrl+Y` or `Ctrl+R`).

### What is kept

The history is a row of whole drawings, the drawing as it was after each
change (`diagram.Snapshot`), and the editor goes back and forth along it
(`history.go`). It is not a list of commands that each know how to take
themselves back.

- **Why whole drawings.** A change reaches further than the shapes it was
  made to: a move routes lines again, a delete frees the ends that were on
  the box, a paste snaps and attaches what it lands on. A command that had
  to take itself back would have to keep all of that, and every new command
  would have to get it right. A snapshot has everything by construction:
  every shape with its ID, in order, and for each line end the box, the
  side, whether it comes from inside and how far along it is. So a deleted
  box comes back under its own ID with its lines attached exactly as they
  were, and nothing is worked out again on the way.
- **Groups and locks** are part of each shape (see Groups and locks), so
  grouping, ungrouping, locking and unlocking are steps like any other,
  and a group that is moved, resized or deleted comes back as the group
  it was, with the lines inside it and out of it attached as they were.
  `TestNestedGroupMovedUngroupedAndUndone` and `TestUndoGroupsAndLocks`
  go through all of these and back.
- **The grid and the guides** are in the snapshot beside the shapes (see
  Grid, guides and rulers), so a guide put down or taken away, the grid
  turned on or off, its spacing and the rulers are steps too. Whatever is
  in the file is in the snapshot, which keeps undo and the star for
  unsaved changes saying the same thing: undo back to the drawing that
  was saved and the star is gone. `TestGuidesAreShownAndUndone` goes
  through them and back.
- **What it costs.** The shapes in a snapshot are copies that are never
  changed, so a snapshot shares with the one before it every shape that is
  the same in both (`Document.Snapshot(prev)`). A step takes room for the
  shapes that changed and for a list of all of them, 16 bytes a shape. The
  last 1000 steps are kept (`maxHistory`), and fewer in a drawing of more
  than 4000 shapes, where the lists are what counts: about 64 MB at the
  most.
- **Going back.** `Document.Restore` makes the document the drawing of a
  snapshot. A shape that is in both stays the same object and is given
  back what it had, so nothing that holds a shape is left holding a stale
  one.
- **IDs.** The count of IDs goes back with the drawing. A shape drawn
  after an undo gets the ID it would have got if what was undone had never
  been drawn, and the file shows nothing of it. An ID is still never used
  for two shapes that exist in the same history: what was undone is gone
  for good when something else is drawn.

### What is a step

Nothing counts changes, as nothing does for the star (see Files). When a
key has been handled and the editor is back in NORMAL mode, the drawing is
compared with the one the history has for now, and if it differs it is the
next step (`Editor.record`). The comparison is by shape and stops at the
first difference; in a drawing of 4000 shapes it takes about 0.1 ms a key.

- Every command that changes the drawing can be undone without knowing
  about undo, and so can the next one that is written. All a command adds
  is a name for the status line (`did`).
- A change made in several keys is one step: a move from `m` to `Enter`,
  a label from `e` to `Esc`.
- A change that is taken back before it is finished, by `Esc` in a move or
  `Ctrl+C` in a label, is no step, and neither is one that comes to
  nothing, like a move there and back.
- Moving the cursor, selecting, copying, saving and exporting do not
  change the drawing and are no steps.
- A new box and the label typed into it are two steps, though the keys
  never pass through NORMAL mode between them: the box is recorded when it
  is placed. Taking back a label that went wrong should not take the box
  with it.
- Opening a drawing is always a step, also when the drawing opened is the
  same as the one that was open: it is in another file.
- A change made after an undo is the end of the history from then on.
  What was undone can no longer be redone.

The keys are commands in NORMAL mode only. While a text or label is typed
`u` is a letter, and what is being typed is not in the history until it is
finished; `Ctrl+C` is what puts it back.

### Where undo leaves the editor

A step keeps where the editor was just before its change began and just
after it was finished: the cursor, the view and the selection (`place`).
Undo goes to the first and redo to the second. So what changes is in
sight, wherever the cursor has gone since, and it is selected if it was:
`d` and then `u` leaves the box selected as it was before `d`.

That is also what makes the screen after an undo the same as the screen
before the change, cell for cell above the status line and with the cursor
in the same place. `TestUndoAllTheWayBackAndRedoAllTheWayForward` makes
every kind of change in turn, then goes all the way back and all the way
forward, and compares the screen and the drawing at every step in both
directions.

### Undo and files

- Whether there are changes to save is still whether the drawing differs
  from the file (see Files), so undo needs no rule of its own. Back past a
  save, the drawing is not the one in the file and the star shows; forward
  again to what was saved, it does not. Undo never writes a file.
- Each step knows which file its drawing belongs to (`filing`: the name,
  the drawing as it was last saved there, the files it was exported to).
  Opening a drawing starts a new one. Undoing the open goes back to the
  drawing that was open, in its file, with the changes that were not saved
  in it, also those that were given up with `y` when the other drawing was
  opened; redo goes to the other drawing in its file, under the name it
  was last saved as.
- A drawing in the history may stop being what its file holds while the
  editor is somewhere else in the history: another drawing is saved under
  its name, or exported over it. Every write looks for such drawings
  (`Editor.wrote`). They have changes to save from then on, and saving
  them there asks first, like saving over any file the drawing did not
  come from.
- A drawing named on the command line is opened before the first key and
  is where the history begins.
- The history is in memory. It is not in the file and is gone when the
  editor quits.

`TestRandomKeys` presses undo and redo among its random keys and keeps a
list of its own of what the drawing was after each step; in NORMAL mode the
drawing is the one that list has for the place the history is at, to the
last attachment.

## Export

`diagram.PlainText` gives a picture of shapes as text. It is the raster
written out, so the picture is what the screen shows by construction: the
same joins, hidden parts, labels, titles and arrow heads. The editor's own
marks are not in it, since they are put on the editor's raster and not on
this one.

- **Cropped.** The picture runs from the first row with something in it to
  the last and starts at the first column with something in it. Lines have
  no spaces at the end, and every line ends in a new line.
- **ASCII.** A cell knows what is in it, not only which character that
  makes: which way its lines go, whether they only cross, which way an
  arrow head points. `Cell.ASCII` reads the same cell as `-`, `|`, `+` or
  `>` `<` `^` `v`, so there is no table from box-drawing characters to
  ASCII to keep up with the styles. Every style is the same three
  characters. A label that is cut is marked `~` in place of `…`; the
  layout is asked for that mark, so a `…` that someone typed is left
  alone.
- **What was typed is kept.** A character in a label or a text is the same
  in both pictures. Changing `é` for `e` or `日` for `??` would be a guess
  at what the reader can show, and a wrong one where the reason for ASCII
  is a font with misaligned box-drawing characters. A character two cells
  wide is one character in the text and two columns in the picture in
  both, so the two pictures line up the same way
  (`TestPlainTextKeepsWideCharactersInLine`).
- **The selection** is exported as a drawing of its own: only those shapes
  are drawn, in the order they are in. So nothing of the others shows, not
  even a join where one of them met a selected box, and a container
  exported without the boxes inside it has its label in the middle. The
  other choice, cutting the selected shapes out of the picture of the
  whole, leaves stubs of everything they touch.
- **In bands.** A canvas can be 10000 by 10000 cells, and a raster of that
  is some gigabytes. The picture is made a band of rows at a time, each as
  wide as the shapes that reach into it, and rows that nothing reaches
  into are not drawn at all. A raster is a window on the canvas that shows
  the same whatever its edges (see Characters and cells), which is what
  makes the bands add up to the whole (`TestPlainTextInBands`).

`minidraw -export FORMAT FILE [OUT]` reads the drawing with `file.Disk`,
makes the picture and writes it, without an editor, a screen or a
terminal. It reads the file the way opening it does, so a file that is not
a whole drawing gives the same error, and nothing is written. OUT is
written the way a drawing is saved: a new file that takes the place of the
old one once it is whole. OUT may not be the drawing itself, by whatever
path it is named.

In the editor `E` asks for the kind of text and then for a name, in the
modes EXPORT below. `:export NAME` in the command line is the same export
with both answers given, `t` and the name (`exportAs`): it goes on from
where the name was entered, so the question about a file that is there,
the refusal of the drawing's own file and the selection are all as after
`E`. With no name it goes on from where the kind was picked, and asks for
one. `:export ascii NAME` gives the answer `a`. The kind is written as
it is after `-export` in the shell, `txt` or `ascii` before the name, and
`txt` is the one meant when neither is there. It is the first word after
`export` if that word is one of the two, in small letters or capitals,
since a kind typed as `ASCII` would otherwise quietly become the start of
a file's name; everything after it is the name. So `ascii.txt` and `notes
ascii.txt` are names, and a file called just `ascii` is `:export txt
ascii`. The export goes through `Files`, like saving, so the
tests export to memory. It differs from a save in three ways. It leaves
the drawing's file, and whether it has changes, alone. A file that is
there is asked about unless this drawing was exported to it before
(`exported`), where a save goes by the file the drawing came from. And the
drawing's own file is refused outright (`Files.Same`), since the drawing
in memory would be the only copy left.

## The editor

Keys mean different things in different modes, shown at the left of the status
line:

| Mode | Entered by | Keys |
| --- | --- | --- |
| NORMAL | | arrows move, a modifier makes them jump; letters are commands; `u` undoes and `U` redoes; a click moves the cursor and selects as `s` does, and a drag begun on a shape moves the selection, or resizes it if it began on a corner of a box |
| BOX, LINE | `b`, `l` | arrows move the far end, Enter or the same letter places, Esc cancels; for a line, Tab bends it the other way and `>` and `<` put an arrow head on its end and its start |
| TEXT, LABEL | `t`, `e`, placing a box | characters are typed, Enter starts a new line, arrows, Home and End move the caret, Esc finishes, Ctrl+C puts back what was there |
| AREA | `v` | arrows move the far corner, Enter or `v` adds what is inside to the selection, Esc cancels |
| MOVE | `m`, or dragging a shape with the mouse | arrows move the selection, Enter or `m` finishes, Esc puts it back; a drag moves it with the mouse and letting the button go finishes |
| RESIZE | `r`, or dragging a corner of a box with the mouse | arrows move a corner or point, Tab takes the next one, Enter or `r` finishes, Esc puts it back; a drag moves the corner with the mouse and letting the button go finishes |
| TIDY | `T` with two or more shapes selected | `l` `r` `t` `b` `c` `m` align, `a` `d` spread, `w` `h` `s` set sizes; any other key cancels |
| GRID | `#` | `g` grid on or off, `c` `r` a guide on the column or row of the cursor, `u` rulers, `s` then the spacing typed as in SAVE; any other key cancels |
| QUIT | `q` with changes that are not saved | `y` quits, `w` saves first, any other key stays |
| SAVE | `w` in a drawing with no file, `W` | characters are typed into the name, Enter saves, Esc cancels; arrows, Home and End move the caret, Ctrl+U clears up to it |
| OPEN | `o` | the same, and Enter opens. With changes that are not saved it asks first: `y` goes on, `w` saves first |
| EXPORT | `E` | `t` or `a` picks the kind of text and any other key cancels; then the name is typed as in SAVE, and Enter exports |
| COMMAND | `:` | characters are typed into the command as into a name in SAVE, Enter runs it, Esc cancels, and so does Backspace with nothing typed. `w` saves as the `w` key does, or under the name that follows it as `W` does, `q` quits as the `q` key does, by way of QUIT if there are changes that are not saved, `q!` quits without asking, `wq` saves and then quits, and `export` and a name export as `E`, `t` and the name do, or as `E`, `a` and the name with `ascii` before the name, and `find` and part of a label put the cursor on the first shape that has it; nothing else is a command yet |

The command line is there for the habit of typing `:w` and Enter. Before
it, the colon was passed over and `w` saved, but the Enter was a key of its
own: on a box or a text it began the typing of the label, and anywhere else
it put `Nothing to edit here` where the message of the save had been, so
the save looked as if it had not happened. Now the Enter belongs to the
command. Nothing is done
until it is pressed, and what is not a command is named in the status line
and changes nothing, so that `:x` or `:e` typed by the same habit neither
quits nor is run letter by letter as the keys of its name (`runCommand`).
Colons and spaces in front of the command are passed over, as in vim.

A command does what its key does and nothing of its own: `:w` calls the
save that `w` calls and `:q` the quit that `q` calls (`askToQuit`), so the
question about changes that are not saved is the one question, with the
same answers, whichever way it was reached. The Enter that ran `:q` is
used up by then; a second Enter at the question is any other key, and
stays.

`:wq` is `w` at that question without the question: a save with a quit to
follow (`after`). The quit happens in one place, where the file has been
written (`write`). Every way a save can end without that puts the quit off
with it: an error from the disk, `Esc` at the name of a drawing that has
none, anything but `y` at the question about writing over a file. The
editor is then in NORMAL mode with the drawing and its changes, the status
line says `Not saved` and why, and a save that goes through later is only
a save.

`:w` with a name after it is `W` with that name typed (`saveUnder`). The
name is all that follows the `w`, as it is typed, with the spaces around it
taken off and the ones inside it kept, like a name typed in SAVE. A file of
that name that is there already is asked about in the same words, unless
it is the file this drawing was read from or last written to, and the file
is the drawing's file from then on. In vim the buffer keeps its name and
the file named gets a copy; here there is one way of saving under a name,
and a drawing that went on in the old file after `Saved staging.mdr` would
have to show a `*` for changes that the status line had just called saved.

`:find` and some text put the cursor on the first shape that has the text
in what was typed into it (`find`). That is the label of a box and the
content of a text: a text lying on a box is easily taken for its label,
and someone looking for a word does not know which of the two it is in.
Lines have nothing typed into them, and what a shape is, its number or
its place is not looked in.

- **The first** is the one highest up and, of those that begin in one
  row, the one furthest left, by the top left corner of each. That is the
  order they are read in on screen. The order they were drawn in, which
  is the order of the file, is nothing the canvas shows, and it changes
  when a shape is cut and pasted.
- **What matches.** Capitals and small letters are the same. A line break
  in a label is a space, since nothing on screen tells a row that was
  begun with Enter from one the label was broken into to fit its box, so
  `auth gateway` finds a box that shows `Auth` above `gateway` either
  way. Nothing else is evened out: two spaces are not one, and a letter
  typed with its accent as a second code point is not the letter that has
  it built in.
- **Where the cursor goes.** To the top left corner of the shape, as
  after opening a drawing: on a box that is its border, where `s` takes
  the box before anything inside it and `e` types into its label.
  Nothing is selected, and what was selected stays so.
- **The view** moves just far enough to show the whole shape with the
  usual room beyond it (`bringIntoView`), and not at all if it is in view
  already. A view that only followed the cursor would stop with the
  corner at the edge of the screen and the label, which is what was
  looked for, out of sight. Of a shape larger than the screen the part
  the cursor is in shows. Where it ends up is the view the window comes
  back to after it has been small (`home`).
- **Nothing changes.** It is not a step for undo, and the drawing has no
  more to save than it had.

With several shapes that have the text the status line says how many,
`Found "gateway": the first of 3, from the top`; with none it says so and
the cursor stays. There is no way yet to go on to the second.

`:q!` is `y` at that question without the question: it quits, and the
changes that were not saved are gone. Nothing is written, so the file is
as it was last saved, and a drawing that had no file has none. It is the
one way to lose work that asks nothing, which is what the `!` is typed
for; `q!` is taken as it stands and nothing near it is (`:q !`, `:q!!`).

While typing, characters go straight into the shape, so it is drawn exactly as
it will look; cancelling restores the old content.

Enter is a new line while typing, since a label is often more than one line,
so it cannot also mean done as it does in the other modes. Esc is done, as
leaving a mode, and keeps what was typed: finishing is what nearly every
label ends with, and since what is typed is not in the history until it is
finished, a key that throws the typing away must not be the one pressed by
habit. Putting the old content back is Ctrl+C.

The caret is a position in the typed characters. The arrow keys, Home and End
(Ctrl+A and Ctrl+E where a keyboard has no such keys) move it; characters,
new lines and pasted text go in where it is, Backspace takes out the
character before it and Delete the one on it. A character is what is seen
as one, whatever it is made of (see Characters and cells). Up and Down go to the row above
or below, in the same column as far as that row reaches; from the first row
Up goes to the start and from the last Down goes to the end. In a label the
rows are the ones the label is broken into, so the caret moves through what
is on screen. `e` puts the caret at the end.

A label with more rows than its box shows the rows around the caret while it
is edited, scrolling a row at a time as the caret leaves the ones in view,
and goes back to its first rows when the typing is done.

Taking out a new line in a text joins two lines. If the joined line would
leave the canvas it is refused, the same as typing past the edge.

The selection is not a mode. In NORMAL mode `s`, a click, `a` and `Esc` change it, `d`
deletes it, `c`, `x` and `+` copy, cut and duplicate it, `1` to `5` set the
style of its boxes, `>` and `<` put an arrow head on the end and the start
of its lines or take it off, `g` groups it and `G` ungroups it by one
level, `k` locks it, and `p` pastes and selects what it pasted. `K`
unlocks the locked shape under the cursor.
`u` and `U` undo and redo whatever of this changed the drawing, and put
the selection back as it was.
While there is a selection the status line counts it and lists the keys
that act on it instead of the drawing keys. Starting a new shape lets go of
it.

### Scrolling

The view moves just enough to keep the cursor on screen with four columns and
two rows in sight beyond it (less on a screen too small for that), and never
past the canvas edge unless the screen is larger than the canvas. While a
label or text is typed, the view follows the place where the next character
goes instead, so a box larger than the screen scrolls to its middle for its
label and back to the cursor afterwards.

A change of screen size can force the view to move, to keep the cursor in
sight. The editor remembers the view the user last scrolled to and returns as
near to it as it can at every later size, so making a window tiny and large
again ends on the same picture. Scrolling by moving the cursor replaces the
remembered view.

A click does not move the view, though it can put the cursor in the first
column of the screen, where the keys would have had four more columns come
into sight. The cell is in view already, and a view that moved would take
the shape from under the mouse: a second click in the same place, which is
how the shape underneath is reached, would be on another cell. A drag does
not move it either, for the same reason: the mouse says where the shape is
to go by the cell it is on, and that must be the same cell from one report
to the next.

So what is kept in sight beyond the cursor is a number for each side
(`Editor.keep`), which a click and every step of a drag cut down to what
is there. With less than
the margin on a side, the view keeps still for as long as the cursor is in
it, and goes a cell at a time when the cursor leaves it on that side. Once
the cursor has the whole margin in sight on that side again, the margin is
back (`regain`). Without a click the numbers are always the margins, and
the view moves as it did before there were clicks.

The numbers are part of where the editor is (`place`), with the cursor and
the view, so undo shows the screen as it was before the change also where a
click had put the cursor (`TestUndoGoesBackToWhereAClickWas`). A move or a
resize keeps them too and `Esc` puts them back with the cursor.

### Status line

The last row shows the mode, the position, and a reminder of the keys. After
the position comes the size while a box is being placed or resized or an area
marked, the distance while moving, and the number of shapes selected. After
that comes the name of the drawing's file, if it has one, without its
folder, and a `*` while the drawing has changes that are not in the file.

When a label does not fit its box the line says so, with the part that is
cut: `Label does not fit the box. Cut: "east region"`. It does at each key
while the label is typed (there it reads `Will be cut`) and while the box is
resized, when either is finished, and when the box is selected with `s`. A
line break in the cut part is shown as `↵`. With several boxes resized at
once, one cut label is quoted and more are counted.
 On a
narrow screen the line gives up what matters least first. Each mode has its
reminder in several wordings, longest first, and the line uses the first that
fits; then the reminder goes, then the position is squeezed and dropped, and
the mode stays to the last. For example, in NORMAL mode `q quit` is still
there at 22 columns. The file's name is worth more than a longer reminder
and less than the last one, so it goes just before `q quit` would. A message
or a question is worth more than the position, so there the name, the
position and then the mode make way and the wording is cut last.

While a file name is typed, the line is the name with the terminal's cursor
in it. What stands before it (the mode, `Enter save  Esc cancel`, `Save
as:`) goes as the screen narrows or the name grows, and a name wider than
the screen shows the part the caret is in. In names and messages a file name
longer than 40 characters shows its end, and a character that does not take
exactly one cell shows as `?`.

A command is typed in the same way, after its colon: ` COMMAND │ Enter run
Esc cancel │ :w`. The reminders and then the mode go as the screen narrows,
and the colon stays in front of the command until there is no room for
both.

A screen of one row has no status line: the row shows the canvas, so the
cursor can still be seen. Only while a file name or a command is typed does
the row show that instead.

## Terminal

- The editor draws on the alternate screen, so the shell's contents come back
  on exit. Raw mode, the alternate screen and the cursor are put back on quit,
  on SIGTERM/SIGHUP/SIGINT and on a panic.
- Painting compares the new `Screen` with the last one and writes only the
  changed part of each row, in a single write. A change of size clears and
  repaints everything. A row with an emoji in the changed part is written
  to its end (see Characters and cells).
- Every time the terminal says its size has changed, the painter is told
  to forget what it painted last (`Painter.Forget`, from
  `Session.Resize`), so the next paint clears the screen and writes all of
  it. The size is not asked first. A window that is narrower for a moment
  and back at its old size before the editor has looked reports the size
  the screen was painted for, and has still cut off what did not fit in
  between, or moved it, or kept it: terminals differ, and none of them says
  which.
- The Esc key is the same byte that starts every arrow key. A lone Esc is held
  for 50 ms; if nothing follows, it was the key.
- Pasted text is marked by the terminal (bracketed paste) and arrives as one
  key, so it is typed into a text or ignored, never run as commands.
- The terminal is asked to report the mouse: a button going down or let
  go (`ESC [ ? 1000 h`), the mouse moving to another cell while a button
  is held (`ESC [ ? 1002 h`), and all of it with the cell written out in
  digits (`ESC [ ? 1006 h`). A drag of three cells arrives as

      ESC [ < 0 ; 31 ; 9 M      the left button down on column 31, row 9
      ESC [ < 32 ; 32 ; 9 M     moved, with that button held
      ESC [ < 32 ; 32 ; 9 M     some terminals report a cell twice
      ESC [ < 32 ; 33 ; 9 M
      ESC [ < 32 ; 34 ; 9 M
      ESC [ < 0 ; 34 ; 9 m      let go, in the cell it was last seen in

  which the decoder gives as `Press`, `Drag` and `Release`, each with its
  cell counted from 0. Movement with no button held is not asked for. The
  older form of report puts the column in one byte and ends at column
  223; a terminal that knows no other sends it all the same, so the
  decoder reads it too, or its three bytes would be taken for three keys.
  All three requests are taken back on the way out, with the rest.
- While the mouse is reported to the editor, the terminal's own way of
  selecting text with it is off. Most terminals still select with Shift
  held.

## Driving it without a keyboard

`app.Headless` runs the whole program on the emulated terminal. Keys are
written in a script: ordinary characters are typed, anything else goes in
angle brackets.

    <Up> <Down> <Left> <Right> <Enter> <Esc> <BS> <Tab> <Del> <Space> <lt> <gt>
    <Home> <End>
    <S-Right> <C-Up> <A-Enter> <C-c>     Shift, Ctrl, Alt
    <Right*12>                           repeat
    <Click 12,5>                         the left mouse button, on column 12
                                         and row 5 of the screen
    <Press 12,5> <Drag 13,5>             the button going down, the mouse
    <Release 13,5>                       moved with it held, the button let go
    <Resize 100x30>                      the window changes size

In a test:

    hl, _ := app.NewHeadless(editor.New(diagram.New(400, 200), 80, 24))
    hl.Play("b<Right*11><Down*4><Enter>API<Esc>")
    hl.Screen()  // the 24 rows as text, status line last
    hl.Check()   // nil if the terminal shows exactly what the editor drew

From the shell, the same thing prints the final screen and exits. Plain text
cannot show the cursor, so `-cursor` marks its cell with `█`:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Esc>'
    ./bin/minidraw -size 40x8 -cursor -play '<Right*50><Down*9>'

With a file name after the options the script starts on that drawing, and
`w` in it saves, so a file can be made and looked at without a terminal.
Editor tests that save and open use a `Files` that keeps the drawings in
memory (`shelf`); the tests of `internal/file` and of the program itself
use real files in a folder of their own.

### Commands from the shell

`minidraw -run COMMANDS FILE` carries out the commands of the command line
on a drawing with no screen, no emulated terminal and no keys. The file is
opened as the editor opens it, a description included, and each line of
COMMANDS is given to `Editor.Command`, which does what typing the line
after a colon and pressing Enter does (`runCommand`) and returns what the
status line says then. `app.Commands` reads the lines, and `runCommands`
in `main` opens the files and prints.

- **One meaning.** The commands are not a second language beside the
  editor's: a command added to the command line is there in a script, and
  what it says there is what it says on screen. The lines do not go
  through the prompt of the command line, so a script can name what the
  prompt cannot take yet, a label in Japanese for `find`.
- **Carried out or not.** The status line is a sentence for a person, and
  a script has to know whether to go on. The messages that a command can
  end in when it has not done what was asked are set with `refuse`
  (`Not saved`, `Not exported`, `Not found`, `Not a command`, `Nothing to
  export`), and `Command` returns those as errors. Nothing is read out of
  the wording. The first such command ends the run with exit status 1,
  the number of its line and the message; the commands before it have
  been carried out, and that is not undone.
- **Nobody to ask.** A command that leaves the editor in another mode
  than NORMAL has asked something: the name for a drawing that has no
  file, the name to export to, whether to write over a file, whether to
  quit with changes. In a script it is taken back (`leaveFiles`) and is a
  command that was not carried out, with a message that says what to
  write instead (`unanswered`). A run can therefore not hang, and cannot
  do what the editor would have asked about first.
- **Writing over files.** That makes a script that writes a picture stop
  the second time it is run, where `-export`, which names its one output
  on the command line, writes over it. The other way round, a script
  that wrote over whatever its lines name, a `w` with the wrong name in
  it would replace another drawing without a word, where the same
  command typed in the editor asks. So the safe answer is the one given
  when nothing is said, and `-overwrite` says yes beforehand, to that
  question alone and for all the lines. The drawing's own file is not
  exported over with it either, and `w` alone needs no leave: the editor
  does not ask about the file the drawing was read from.
- **The file has to be there.** In the editor a name with no file begins
  a new drawing. With `-run` it is an error: there is nothing in such a
  drawing to run a command on, and the name is more likely mistyped.
- **Remarks.** A line that begins with `#` is passed over, as in a
  description. A `#` further on is part of the line, since it may be
  part of a name or of what `find` looks for.

A click is on a cell of the screen, counted from `0,0` in the top left
corner like the cells of the canvas, which are the same cells until the
view has moved or the rulers are showing. It takes `C-`, `A-` and `S-`
like a key.

Nothing is bypassed on the way. Each scripted key is encoded as the bytes a
terminal sends and decoded again, a click as its two reports, the button
down and the button let go, a drag as the reports it is written as, and
the screen that is read back was rebuilt
by the emulator from the escape codes the painter wrote. The editor tests call
`Check` after every key, which is how stale characters left behind by a
repaint get caught.

The emulator measures characters with the same package `cells` as the
editor, so it shows that the editor, the painter and the emulator agree
with each other, not that a given terminal program agrees with them. What
a terminal that disagrees does is tried with `PerCodePoint`.

The parts that need a real terminal (raw mode, window size, the resize signal,
restoring on exit) are tested in `cmd/minidraw/pty_linux_test.go`, which
starts the program on a pseudo-terminal.
