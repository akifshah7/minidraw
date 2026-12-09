# Design

minidraw keeps a drawing as a list of shape objects and works out the
characters on screen from them every time it paints. Nothing is ever stored as
painted characters, so any shape can be changed, moved or re-routed later.

## Packages

Each layer only knows about the ones above it in this table.

| Package | Job |
| --- | --- |
| `internal/diagram` | The drawing: a `Document` (canvas size, shapes in drawing order) holding `Box`, `Line` and `Text`, the changes that can be made to them (move, resize, which one is at a cell), and a `Raster` that turns shapes into character cells. |
| `internal/input` | Keys: the `Key` type, a `Decoder` from terminal bytes to keys, and the script notation used to drive the editor without a keyboard. |
| `internal/term` | The screen: a `Screen` grid of styled cells, a `Painter` that writes the escape codes to bring a terminal in line with a `Screen`, and raw mode. |
| `internal/vt` | A small terminal emulator. It reads what the painter writes and keeps the resulting screen, so the screen can be read back as text. |
| `internal/editor` | The editor: cursor, scrolling, modes, what each key does. Takes `Key`s, returns a `Screen`. No terminal, no clock. |
| `internal/app` | Glue: `Session` (decoder + editor + painter, stepped by the caller), `Run` (the loop on a real terminal), `Headless` (the same on the emulator). |
| `cmd/minidraw` | Flags, raw mode, signals. |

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
  boxes its ends are attached to by ID.
- **One character per cell.** Text and labels accept characters that are one
  column wide. Double-width and combining characters are refused for now
  rather than allowed to push the rest of a row out of line.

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
  row is full.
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
| QUIT | `q` with something drawn | `y` quits |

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
character before it and Delete the one on it. Up and Down go to the row above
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
marked, the distance while moving, and the number of shapes selected.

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
there at 22 columns. A message or the quit question is worth more than the
position, so there the position and then the mode make way and the wording is
cut last.

A screen of one row has no status line: the row shows the canvas, so the
cursor can still be seen.

## Terminal

- The editor draws on the alternate screen, so the shell's contents come back
  on exit. Raw mode, the alternate screen and the cursor are put back on quit,
  on SIGTERM/SIGHUP/SIGINT and on a panic.
- Painting compares the new `Screen` with the last one and writes only the
  changed part of each row, in a single write. A change of size clears and
  repaints everything.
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

    hl, _ := app.NewHeadless(diagram.New(400, 200), 80, 24)
    hl.Play("b<Right*11><Down*4><Enter>API<Esc>")
    hl.Screen()  // the 24 rows as text, status line last
    hl.Check()   // nil if the terminal shows exactly what the editor drew

From the shell, the same thing prints the final screen and exits. Plain text
cannot show the cursor, so `-cursor` marks its cell with `█`:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Esc>'
    ./bin/minidraw -size 40x8 -cursor -play '<Right*50><Down*9>'

Nothing is bypassed on the way. Each scripted key is encoded as the bytes a
terminal sends and decoded again, and the screen that is read back was rebuilt
by the emulator from the escape codes the painter wrote. The editor tests call
`Check` after every key, which is how stale characters left behind by a
repaint get caught.

The parts that need a real terminal (raw mode, window size, the resize signal,
restoring on exit) are tested in `cmd/minidraw/pty_linux_test.go`, which
starts the program on a pseudo-terminal.
