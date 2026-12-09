# Design

minidraw keeps a drawing as a list of shape objects and works out the
characters on screen from them every time it paints. Nothing is ever stored as
painted characters, so any shape can be changed, moved or re-routed later.

## Packages

Each layer only knows about the ones above it in this table.

| Package | Job |
| --- | --- |
| `internal/cells` | How text takes up cells: which code points make one character as it is seen (`Next`), whether it is one cell wide or two, and which text can be shown at all (`Check`). |
| `internal/diagram` | The drawing: a `Document` (canvas size, shapes in drawing order) holding `Box`, `Line` and `Text`, the changes that can be made to them (move, resize, which one is at a cell), a `Raster` that turns shapes into character cells, the text a drawing is kept as in a file (`Encode`, `Decode`), and the picture of it in plain text (`PlainText`). |
| `internal/file` | Files on disk: reads a drawing from a file and writes one, or the text of an export, so that the file is never left half-written. |
| `internal/input` | Keys: the `Key` type, a `Decoder` from terminal bytes to keys, and the script notation used to drive the editor without a keyboard. |
| `internal/term` | The screen: a `Screen` grid of styled cells, a `Painter` that writes the escape codes to bring a terminal in line with a `Screen`, and raw mode. |
| `internal/vt` | A small terminal emulator. It reads what the painter writes and keeps the resulting screen, so the screen can be read back as text. |
| `internal/editor` | The editor: cursor, scrolling, modes, what each key does, which file the drawing is kept in. Takes `Key`s, returns a `Screen`. No terminal, no clock; files through an interface (`Files`), which is the disk unless a test says otherwise. |
| `internal/app` | Glue: `Session` (decoder + editor + painter, stepped by the caller), `Run` (the loop on a real terminal), `Headless` (the same on the emulator). |
| `cmd/minidraw` | Flags, the file to open, raw mode, signals, and `-export`, which needs none of the layers between `file` and here. |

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
- **IDs.** Every shape gets an ID that is never reused. A line names the
  boxes its ends are attached to by ID. A file keeps the IDs, and a drawing
  that was opened goes on counting from the highest one in it.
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
is attached again where it is put down, if it is put down on a box.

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
line and past its ends. Where those cross is where a route can turn. The
search goes on from the cheapest crossing reached so far, over and over,
until the far end is the cheapest (Dijkstra's algorithm, with the direction
a crossing was reached in as part of the place, since turning costs).
`TestSearchLooksAlongEnoughRows` checks that looking along every row and
column of the canvas finds nothing cheaper.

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
against the edge of the canvas, still has a route: the one with the fewest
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

    box   ID at X,Y size WxH [style NAME] [label "..."]
    line  ID from X,Y [on box ID] [arrow] [via X,Y ...] to X,Y [on box ID] [arrow]
    text  ID at X,Y "..."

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
   with the line meeting it.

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
modes EXPORT below. The export goes through `Files`, like saving, so the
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
| NORMAL | | arrows move, a modifier makes them jump; letters are commands |
| BOX, LINE | `b`, `l` | arrows move the far end, Enter or the same letter places, Esc cancels; for a line, Tab bends it the other way and `>` and `<` put an arrow head on its end and its start |
| TEXT, LABEL | `t`, `e`, placing a box | characters are typed, Enter starts a new line, arrows, Home and End move the caret, Esc finishes, Ctrl+C puts back what was there |
| AREA | `v` | arrows move the far corner, Enter or `v` adds what is inside to the selection, Esc cancels |
| MOVE | `m` | arrows move the selection, Enter or `m` finishes, Esc puts it back |
| RESIZE | `r` | arrows move a corner or point, Tab takes the next one, Enter or `r` finishes, Esc puts it back |
| QUIT | `q` with changes that are not saved | `y` quits, `w` saves first, any other key stays |
| SAVE | `w` in a drawing with no file, `W` | characters are typed into the name, Enter saves, Esc cancels; arrows, Home and End move the caret, Ctrl+U clears up to it |
| OPEN | `o` | the same, and Enter opens. With changes that are not saved it asks first: `y` goes on, `w` saves first |
| EXPORT | `E` | `t` or `a` picks the kind of text and any other key cancels; then the name is typed as in SAVE, and Enter exports |

While typing, characters go straight into the shape, so it is drawn exactly as
it will look; cancelling restores the old content.

Enter is a new line while typing, since a label is often more than one line,
so it cannot also mean done as it does in the other modes. Esc is done, as
leaving a mode, and keeps what was typed: finishing is what nearly every
label ends with, and with no undo a key that throws the typing away must not
be the one pressed by habit. Putting the old content back is Ctrl+C.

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

The selection is not a mode. In NORMAL mode `s`, `a` and `Esc` change it, `d`
deletes it, `c`, `x` and `+` copy, cut and duplicate it, `1` to `5` set the
style of its boxes, `>` and `<` put an arrow head on the end and the start
of its lines or take it off, and `p` pastes and selects what it pasted.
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

A screen of one row has no status line: the row shows the canvas, so the
cursor can still be seen. Only while a file name is typed does the row show
that instead.

## Terminal

- The editor draws on the alternate screen, so the shell's contents come back
  on exit. Raw mode, the alternate screen and the cursor are put back on quit,
  on SIGTERM/SIGHUP/SIGINT and on a panic.
- Painting compares the new `Screen` with the last one and writes only the
  changed part of each row, in a single write. A change of size clears and
  repaints everything. A row with an emoji in the changed part is written
  to its end (see Characters and cells).
- The Esc key is the same byte that starts every arrow key. A lone Esc is held
  for 50 ms; if nothing follows, it was the key.
- Pasted text is marked by the terminal (bracketed paste) and arrives as one
  key, so it is typed into a text or ignored, never run as commands.

## Driving it without a keyboard

`app.Headless` runs the whole program on the emulated terminal. Keys are
written in a script: ordinary characters are typed, anything else goes in
angle brackets.

    <Up> <Down> <Left> <Right> <Enter> <Esc> <BS> <Tab> <Del> <Space> <lt> <gt>
    <Home> <End>
    <S-Right> <C-Up> <A-Enter> <C-c>     Shift, Ctrl, Alt
    <Right*12>                           repeat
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

Nothing is bypassed on the way. Each scripted key is encoded as the bytes a
terminal sends and decoded again, and the screen that is read back was rebuilt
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
