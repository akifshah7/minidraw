# Design

minidraw keeps a drawing as a list of shape objects and works out the
characters on screen from them every time it paints. Nothing is ever stored as
painted characters, so any shape can be changed, moved or re-routed later.

## Packages

Each layer only knows about the ones above it in this table.

| Package | Job |
| --- | --- |
| `internal/diagram` | The drawing: a `Document` (canvas size, shapes in drawing order) holding `Box`, `Line` and `Text`, and a `Raster` that turns shapes into character cells. |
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
- **Shapes.** A `Box` is a rectangle (border included) with a label. A `Line`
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

## Container titles

A box with another box wholly inside it is a container. Its label is shown as
a title: in the top left corner, in the first row under the top edge, one cell
in from the side. A box with nothing inside has its label centred.

Nothing about this is stored. Where a label goes is worked out from the boxes
each time the drawing is rasterised, so it is the same whichever was drawn
first, the label moves the moment a box goes in (already in the preview), and
it is still the box's label: `e` on the container edits it.

The boxes inside never hide the title. If one of them sits in the title row,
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

## The editor

Keys mean different things in different modes, shown at the left of the status
line:

| Mode | Entered by | Keys |
| --- | --- | --- |
| NORMAL | | arrows move, a modifier makes them jump; letters are commands |
| BOX, LINE | `b`, `l` | arrows move the far end, Enter or the same letter places, Esc cancels |
| TEXT, LABEL | `t`, `e`, placing a box | characters are typed, Enter finishes, Esc puts back what was there |
| QUIT | `q` with something drawn | `y` quits |

While typing, characters go straight into the shape, so it is drawn exactly as
it will look; cancelling restores the old content.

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

The last row shows the mode, the position (plus the size while a box is being
placed), and a reminder of the keys. On a narrow screen it gives up what
matters least first. Each mode has its reminder in several wordings, longest
first, and the line uses the first that fits; then the reminder goes, then the
position is squeezed and dropped, and the mode stays to the last. For
example, in NORMAL mode `q quit` is still there at 22 columns. A message or
the quit question is worth more than the position, so there the position and
then the mode make way and the wording is cut last.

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

    <Up> <Down> <Left> <Right> <Enter> <Esc> <BS> <Tab> <Space> <lt> <gt>
    <S-Right> <C-Up> <A-Enter> <C-c>     Shift, Ctrl, Alt
    <Right*12>                           repeat
    <Resize 100x30>                      the window changes size

In a test:

    hl, _ := app.NewHeadless(diagram.New(400, 200), 80, 24)
    hl.Play("b<Right*11><Down*4><Enter>API<Enter>")
    hl.Screen()  // the 24 rows as text, status line last
    hl.Check()   // nil if the terminal shows exactly what the editor drew

From the shell, the same thing prints the final screen and exits. Plain text
cannot show the cursor, so `-cursor` marks its cell with `█`:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Enter>'
    ./bin/minidraw -size 40x8 -cursor -play '<Right*50><Down*9>'

Nothing is bypassed on the way. Each scripted key is encoded as the bytes a
terminal sends and decoded again, and the screen that is read back was rebuilt
by the emulator from the escape codes the painter wrote. The editor tests call
`Check` after every key, which is how stale characters left behind by a
repaint get caught.

The parts that need a real terminal (raw mode, window size, the resize signal,
restoring on exit) are tested in `cmd/minidraw/pty_linux_test.go`, which
starts the program on a pseudo-terminal.
