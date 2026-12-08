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
  last, so a bent line is one object. A `Text` is a position and its lines.
- **IDs.** Every shape gets an ID that is never reused. Connectors will refer
  to the boxes they attach to by ID.
- **One character per cell.** Text and labels accept characters that are one
  column wide. Double-width and combining characters are refused for now
  rather than allowed to push the rest of a row out of line.

## How lines join

The raster does not draw line characters. Each cell collects which of its four
neighbours a line continues into (north, east, south, west), from every box
edge and line passing through it. The character is looked up from that set at
the end: two opposite directions give `─` or `│`, two adjacent ones a corner,
three a tee, four `┼`. A box is just four such strokes.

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
- Corners, tees and crosses need no special cases.
- Text is kept apart from the direction sets and always shows on top.

Only the part of the canvas on screen is rasterised, so the cost of a frame
depends on the window, not on the canvas.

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
placed next to them. It changes the document, so the line really ends on the
edge. An end two or more cells away, one that runs alongside an edge, and one
already on an edge are left alone.

The shape being placed is drawn as part of the whole drawing, as if it had
been placed already, so the preview shows joins, snapped ends and hidden parts
exactly as placing will leave them.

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
3. A line that shows in the cell, the later one first where lines cross. So
   a line is picked on its own cells, off the borders: between boxes, and
   inside a box if it shows there, like a divider.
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
  shapes keep their places relative to each other.
- **Resize, boxes.** The arrow keys move one corner and the opposite corner
  stays. It starts with the corner nearest the cursor, and `Tab` goes round
  clockwise. With several boxes selected the same corner of each moves by the
  same amount, as far as the one with the least room allows: no box gets
  smaller than 2 by 2 or leaves the canvas. Lines and texts selected along
  with boxes are left as they are.
- **Resize, a line.** The arrow keys move one point of the line, an end or a
  corner, and the rest follows so that every part stays straight
  (`Document.MoveLinePoint`). A part the point moves along gets longer or
  shorter. A part it moves across is carried along, which moves the point at
  its other end too: moving a corner sideways takes the upright part with it.
  The end of a straight line moved off its row or column gives the line a
  corner, as when it was drawn. A part shrunk to nothing goes, so a bent line
  whose end is brought level with its start is one straight line again. Only
  one line at a time, since each has its own points.

Lines do not know which boxes they touch, so a line stays where it is when a
box next to it is moved or resized; that comes with connectors. Line ends are
not snapped again after a move or resize either, which is still on the list.

### Copying

The clipboard belongs to the editor and holds copies of the shapes as they
were when `c` or `x` was pressed; what happens to the originals afterwards
does not change it, and pasting does not empty it. It is not the system
clipboard: text pasted into the terminal is still typed into a text.

`Document.Paste` adds copies of shapes as new shapes with new IDs, drawn on
top of everything else. They keep their order and their places relative to
each other, and nothing is snapped or re-routed. That is what keeps a line
joined to boxes copied with it: its ends are on the same cells of the copies
as they were on the originals. A line copied without its boxes is simply a
line that ends where it ends.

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

## The editor

Keys mean different things in different modes, shown at the left of the status
line:

| Mode | Entered by | Keys |
| --- | --- | --- |
| NORMAL | | arrows move, a modifier makes them jump; letters are commands |
| BOX, LINE | `b`, `l` | arrows move the far end, Enter or the same letter places, Esc cancels |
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
style of its boxes, and `p` pastes and selects what it pasted. While there is
a selection the status line counts it and lists the keys that act on it
instead of the drawing keys. Starting a new shape lets go of it.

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
