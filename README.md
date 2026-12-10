# minidraw

A diagram editor that runs in the terminal: boxes, lines, arrows and text on a canvas you move around in, saved to files and exported as plain text (SVG is planned).

This is version 1.0.0, and `minidraw -version` says which one you have. It is a canvas to draw on: boxes with labels, lines and arrows that join where they meet and stay attached to the boxes they connect, and free text, all of which can be selected, moved, resized, edited and deleted afterwards, with the keys or with the mouse, grouped so that several act as one, and locked against changes, and every change can be undone and redone. A drawing is saved to a file that is plain text and opened again exactly as it was, and exported as a picture in plain text, with box-drawing characters or in ASCII. A diagram can also be written down as text, a line for each box and for each arrow between two boxes, and opened as a drawing: the boxes are put in layers, each below the boxes that point at it, and the arrows are routed between them. There is no SVG export yet. [FEATURES.md](FEATURES.md) lists what is done, what is planned and what was decided against; [DESIGN.md](DESIGN.md) explains how it is built; [CHANGELOG.md](CHANGELOG.md) records what changed.

    go build -o bin/minidraw ./cmd/minidraw
    ./bin/minidraw                 # a new drawing
    ./bin/minidraw network.mdr     # open that drawing, or start it if there is no such file yet
    ./bin/minidraw shop.txt        # open a diagram written as text, as a new drawing
    ./bin/minidraw -export txt network.mdr network.txt   # write it out as text, with no screen
    ./bin/minidraw -run pictures.txt network.mdr         # run a file of : commands on it, with no screen
    ./bin/minidraw -version        # prints  minidraw 1.0.0
    ./bin/minidraw -h              # the options, and what goes with what

## Keys

| Key | What it does |
| --- | --- |
| Arrow keys | Move the cursor. With Shift, Ctrl or Alt: jump 8 columns or 4 rows. |
| `b` | Box: marks one corner. Move to the opposite corner and press `Enter` (or `b`), then type a label and press `Esc`. |
| `l` | Line: marks the start. Move to the end and press `Enter` (or `l`). If the end is not level with the start the line gets one corner; `Tab` bends it the other way. `>` puts an arrow head on the end and `<` on the start. A line that starts or ends on a box is attached to it. |
| `t` | Text: type, then `Esc`. |
| `e` or `Enter` | Edit the label of the box under the cursor, or the text under it. |
| While typing | `Enter` starts a new line and `Esc` is done. The arrow keys, `Home` and `End` move in the text, and `Backspace` and `Delete` take characters out, a whole character at a time. `Ctrl+C` puts back what was there before. |
| `s` | Select the shape under the cursor. Where shapes are on top of each other it takes the one that shows; press `s` again to step to the next one underneath. |
| Click | The left mouse button on a shape does what `s` does with the cursor there: the cursor goes to the cell that was clicked and the shape that shows in it is selected. Click again in the same place to step to the next one underneath. A click on empty canvas only moves the cursor. |
| Drag | Press the left mouse button on a shape and move the mouse: the shape goes along, as with `m` and the arrow keys, and stays where the button is let go. If the shape is one of several that are selected, they all go. `Esc` before the button is let go puts everything back. |
| Drag a corner | Press the left mouse button on a corner of a box and move the mouse: the corner goes along and the opposite corner stays, as with `r` and the arrow keys. `Esc` before the button is let go puts the box back. |
| `a` | Add the shape under the cursor to the selection, or take it out if it is selected already. |
| `v` | Mark an area: move to its opposite corner and press `Enter` (or `v`). Every shape that lies wholly inside is added to the selection. |
| `m` | Move the selection with the arrow keys, by a jump with Shift, Ctrl or Alt. Lines attached to a box that moves follow it. `Enter` (or `m`) when done; `Esc` puts it back. |
| `r` | Resize: the arrow keys move one corner of the selected box, or one end or corner of the selected line, or one corner of the area a selected group takes up. `Tab` goes to the next corner or point. `Enter` (or `r`) when done; `Esc` puts it back. |
| `>` `<` | Put an arrow head on the end of the selected lines (`>`) or on their start (`<`), or take it off again. |
| `d` or `Delete` | Delete the selection. |
| `c`, `x` | Copy or cut the selection. |
| `p` | Paste what was copied or cut, with its top left corner at the cursor. It is selected, so `m` moves it straight away, and it can be pasted again. |
| `+` | Duplicate the selection: a copy one step down and right of it, selected. |
| `g` | Group the selection: from then on `s` on any of its shapes picks all of them, and they are moved, resized, copied and deleted as one. A group can be grouped with other shapes and groups. |
| `G` | Ungroup: take the selected group apart, one level. Groups that were inside it are still groups, and `G` again takes those apart. |
| `k` | Lock the selection. What is locked cannot be selected, and so not moved, changed or deleted. |
| `K` | Unlock the locked shape under the cursor, and its group, and select it. |
| `T` | Tidy the selection. The next key says how: `l`, `r`, `t` or `b` puts the shapes in line by their left, right, top or bottom edges, `c` by their centres in one column and `m` in one row; `a` spreads them evenly across and `d` down; `w`, `h` or `s` makes them the same width, height or size. Any other key leaves them as they are. |
| `#` | The grid. The next key says what to do: `g` turns the grid on or off, `s` sets its spacing (type columns x rows, such as `8x4`, then `Enter`), `c` puts a guide on the column the cursor is on and `r` on its row, or takes away the one that is there, and `u` shows or hides the rulers. Any other key leaves everything as it is. |
| `1` `2` `3` `4` `5` | Give the selected boxes a border style: single `┌─┐`, double `╔═╗`, rounded `╭─╮`, heavy `┏━┓` or dashed `┌┄┐`. |
| `u` or `Ctrl+Z` | Undo the last change to the drawing. |
| `U`, `Ctrl+Y` or `Ctrl+R` | Redo the change that was undone last. |
| `Esc` | Cancel the shape being placed, finish typing, or let go of the selection. |
| `w` or `Ctrl+S` | Save the drawing to its file. If it has none yet, type a name and press `Enter`. |
| `W` | Save under another name, which is the drawing's file from then on. The name starts as the one it has; `Ctrl+U` clears it. |
| `:` | A command line at the bottom of the screen, as in vim: type the command and press `Enter`. `:w` saves, as `w` does, and `:w deploy.mdr` saves under that name, as `W` does: it asks before it writes over a file that is there already, and that file is the drawing's file from then on. `:q` quits, as `q` does, asking first if there are changes that are not saved. `:q!` quits without asking, and what was not saved is lost. `:wq` saves and then quits; if the drawing could not be saved, the editor stays open and the status line says why. `:export flow.txt` writes the drawing to that file as text, the picture that `E` and `t` write, and `:export ascii flow.txt` the one in ASCII that `E` and `a` write. `:find gateway` puts the cursor on the first shape that has `gateway` in its label or its text, the one highest up and then furthest left, and scrolls to it; capitals do not matter. Those are the commands so far; anything else is named in the status line and does nothing. `Esc` leaves the command line, and so does `Backspace` when nothing is typed. |
| `o` or `Ctrl+O` | Open another drawing, or a diagram written as text: type its name and press `Enter`. Asks first if this one has changes that are not saved. |
| `E` | Export the drawing as text, or the selection if there is one: `t` for text as it looks on screen or `a` for ASCII, then type the name of the file and press `Enter`. |
| `q`, `Ctrl+C` or `Ctrl+Q` | Quit. Asks first if there are changes that are not saved: `y` quits without them, `w` saves and then quits, any other key stays. |

Lines join boxes and other lines where they meet: end a line on a box's edge, or in the cell next to it, and the edge gets a tee. End a line on another line and that line gets a tee as well. Lines that only cross are not joined: the one going down is drawn unbroken and the one going across has a gap, `──│──`, so a `┼` between lines always means that they are joined. Boxes are opaque, so a line drawn across one is hidden inside it and joins both edges. Lines that stay inside a box, such as a divider or the lines inside a container box, still show.

A line that ends on a box is attached to it, and the status line says so. It makes no difference whether the line was drawn to the edge of the box, to the cell before it, or on into the box: it ends where it meets the edge. From then on the line follows the box. Move or resize either box and the line finds its way from one to the other again, with right-angle corners and as few of them as it takes; `Esc` puts it back along with the box. It stays on the sides it was drawn to while those face each other. When one box goes past the other, the line changes to the sides that face each other now, between the corners and, where the boxes are level, straight across. It goes round the other boxes, not behind them, and keeps clear of the other lines: it may cross one, but it does not run along it, does not cross it right behind its arrow head, and does not pass through the cell where it ends. Where another line ends on it, it still passes through that cell after it has been routed again, so the two stay joined. A box moved or resized onto a line between two others pushes the line aside in the same way, and the line goes back if the box moves on before you press `Enter`. A new box drawn on such a line is gone round too. A box moved right against another, with no row or column between them, can cover the cell where a line leaves one of the two; the end of that line then moves along its side to the nearest cell that is free, or to another side if the whole side is covered, and the line goes round. Only where boxes leave no way round does a line pass behind one, the short way, and the status line says so. A line drawn across the inside of a box from edge to edge, a divider, moves and stretches with its box in the same way. A line with one end on a box and the other in the open keeps the open end where it is.

    ┌─────────┐                         ┌─────────┐
    │         │       ┌─────────┐       │         │
    │   api   ├──────►│   db    │       │   api   ├───┐
    │         │       └─────────┘       │         │   │   ┌─────────┐
    └─────────┘                         └─────────┘   └──►│   db    │
                                                          └─────────┘

A box with dozens of lines on it takes a moment for each step, since every one of them is routed again. So that it keeps up with the keys, minidraw works out the places you are likely to take the box to next on all the processors of the machine while you look at where it is, and remembers every place it has been in, so going back is instant. If you hold an arrow key down faster than the machine can follow, the box is shown in fewer places on its way, several cells apart, and never trails the key by more than the one place it is working out. The lines end up where they would have, and the box stops when you let go.

To change where a line meets its box, select the line and press `r`: an end slides along the side it is on. Moved away from the side it comes off the box, and it is attached again to whichever box it is on, or one cell short of, when you press `Enter`. Moving a line by itself with `m` takes it off its boxes in the same way. Deleting a box leaves its lines where they are. A box moved or resized onto the end of a line takes that line.

An arrow head is drawn on the last cell of its line, which for a line that ends on a box is the cell before the edge.

A label is as long as you like. It is broken into rows at the spaces to fit its box, each row centred, and broken again whenever the box is resized; `Enter` starts a new row where you want one. If the box is too small for all of it, the rows that fit are shown and the last one ends in `…`. Nothing is drawn over the border, the status line says which part is cut, and the label is kept whole, so making the box larger with `r` shows it all again. While a label like that is being typed, the box shows the rows around the place you are typing in.

Labels and text take what a terminal can show: letters with accents, however they are typed, Chinese, Japanese and Korean, and emoji. A character of those scripts and an emoji take two cells, and a box is measured in cells, so a label is centred, broken and cut by the cells it takes and the border stays in line:

    ┌────────────────┐       ┌──────────┐
    │ café 日本語 🚀 ├──────►│ 한글 👍  │
    └────────────────┘       └──────────┘

A letter with its accent is one character whether it was typed as one or as two, and so is an emoji made of several parts: the caret steps over it, and `Backspace` takes all of it. What cannot be shown is left out as it is typed or pasted, and the status line says how many were: tabs and other control characters, characters that show nothing, an accent with nothing before it to go on. Terminals do not agree on the width of every emoji. Where yours draws one wider or narrower than minidraw expects, that emoji may look cut or have a gap beside it, but the rest of the row stays where it belongs.

A box with other boxes inside it, such as a VPC around services, shows its label as a title in its top left corner instead of the centre. The title has the rows above the first box inside, so leave at least one free.

Selected shapes carry `◆` marks and are in the highlight colour: a box has a mark in the middle of each side, a line in the middle of each straight part, and a text one either side of each of its lines. On a box's border `s` takes the box, also where a line joins it; on the rest of a line it takes the line. `m`, `r`, `c`, `+` and the style keys with nothing selected take the shape under the cursor. With several boxes selected, `r` changes them all by the same amount.

Shapes copied together keep their places relative to each other, so a line copied along with the boxes it joins is attached to the copies. A paste that would land exactly on top of the same shapes, such as a second paste in the same place, goes a step down and right instead, so that nothing ends up hidden under its double. The clipboard is the editor's own; text pasted into the terminal still goes into a text.

Select several shapes and press `g`, and they are a group: `s` or `a` on any one of them takes them all, an area takes all of them or none, and `m`, `d`, `c`, `x`, `+`, the style keys and the arrow head keys act on the lot. A line from a box in the group to a box outside it stays attached at both ends and follows. So does a line that is in the group itself and on a box that is not: it stays on that box, and its other end goes with the group if it is free. Groups nest: a group selected together with other shapes or groups and grouped again is inside the new group, and `s` picks the outermost one. `G` takes the outermost group apart and leaves what was in it selected, the groups inside still groups, so pressing `G` again goes one level further in. Grouping changes nothing that shows, and not what covers what. To change one shape of a group by itself, ungroup it first; only `e` reaches inside, to edit a label or a text where it is.

Resizing a group with `r` resizes it as one thing. The arrow keys move a corner of the area the group takes up, which is outlined in dots, and everything in it keeps its place in proportion: boxes get larger or smaller and move apart or together, lines between them are routed again from where they ran, texts move but stay as long as they are. It stops where a box would be less than 2 by 2 or a line would have no length left. Boxes that are selected together without being grouped still change each by the same amount.

`k` locks what is selected, or the shape under the cursor. A locked shape is left alone by everything: `s`, `a` and `v` pass over it, so do `m`, `r`, `c`, `+` and the style keys when they reach for the shape under the cursor, and `e` will not edit it; the status line says that it is locked. That makes it safe to work on top of, a container around other boxes for instance. A group is locked and unlocked as a whole. Lines attached to a locked box still follow the boxes at their other ends, and a locked line still follows its boxes. Nothing on the canvas marks what is locked; put the cursor on it and press `K` to unlock it.

`T` tidies what is selected, and the key after it says how. `l`, `r`, `t` and `b` put the shapes in line: their left edges in the column of the one furthest left, their right edges, tops or bottoms likewise. `c` puts their centres in one column and `m` in one row, the middle of the area they take up together. `a` spreads them evenly across: the first and the last stay where they are, and the ones between get the same gap from each to the next, or gaps a cell apart where the cells do not divide. `d` does that down. `w` makes the boxes as wide as the widest, `h` as tall as the tallest and `s` both, each growing from its top left corner.

                                     ┌───────┐
      ┌───────┐                      │       │
      │  web  │    ┌─────────┐       │ queue │        ┌──────┐
      │       ├───►│         ├──────►│       ├───────►│  db  │
      └───────┘    │   api   │       └───────┘        │      │
                   │         │                        └──────┘
                   └─────────┘

      ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
      │         ├────►│         │     │         ├────►│         │
      │   web   │     │   api   ├────►│  queue  │     │   db    │
      │         │     │         │     │         │     │         │
      └─────────┘     └─────────┘     └─────────┘     └─────────┘

That is the row above after `Tt`, `Ts` and `Ta`. A group counts as one shape: it is put in line by the area all of it takes up, moves whole, and is resized as `r` resizes it. Lines attached to boxes are not tidied themselves; they follow their boxes, and one that ran straight from one box to the next is straight afterwards as well, where the two sides still have a row or a column in common. What is locked cannot be selected and so stays where it is, and the others are tidied without regard to it. A text or a line has no size for `w`, `h` and `s` to set. Each of these is one change: `u` takes back just the last one, with every shape and line where it was.

`#` `g` turns the grid on, and from then on what you draw, move and resize lands on it. The grid has a line on every 4th column and every 2nd row, counted from the top left corner, unless you set another spacing with `#` `s`; where the canvas is empty its points show as dots.

- `b` starts the box on the grid point nearest the cursor, and each arrow key takes the other corner to the next grid line instead of the next cell, so both corners are on the grid.
- `l` does the same for a line, except that a line begun on a box or in the cell beside one starts there, so that it is attached where you put it. Its end goes to the next grid line the way the arrow points and stays level otherwise.
- In `m` each arrow key moves the selection until its left edge, or its top, is on the next grid line.
- In `r` it takes the corner to the next grid line, or the end or corner of a line.

A jump, with Shift, goes as far as a jump does and then on to a line. A step that cannot go all the way to the next line is not taken at all, since part of the way is off the grid, and the status line says why. The cursor itself still goes from cell to cell, so that every shape can be reached, and so does the end of a line that slides along the side of its box. A text is typed where the cursor is, grid or no grid, and what is pasted lands at the cursor; moving them puts them on the grid. Shapes that were there before the grid was turned on stay where they are until they are moved.

A guide is one more line to land on, on a column or a row of your choosing: `#` `c` puts one on the column the cursor is on and `#` `r` on its row, and the same key there takes it away again. It shows as a dotted line across the canvas, behind the shapes. Corners and line ends stop at a guide as they do at a line of the grid, and a selection that is moved stops when either of its edges comes onto one, so shapes can be brought up to a guide from both sides. Guides stay when the grid is turned off, but shapes land on them only while it is on; for guides without a grid, set the spacing to `1x1`.

`#` `u` shows the rulers: the columns along the top, every tenth with its number and every fifth with a tick, and the number of each row down the left. A guide is marked on the ruler it crosses, with `▼` or `▶`, and the column and the row of the cursor are picked out. On a screen too small to spare the room the rulers are left out.

        0    ╷    10   ╷    20   ╷    30   ▼    40   ╷    50   ╷    60
      0 ┌───────┐   ·   ·   ·   ·   ·   ┌───────────┐   ·   ·   ·   ·
      1 │  web  │                       │           │
      2 │       ├─┐ ┌─────────┐ ·   ·   │           │   ┌───────┐   ·
      3 └───────┘ └►│         ├────────►│   queue   ├──►│       │
      4 ·   ·   ·   │   api   │ ·   ·   │           │   │  db   │   ·
      5             │         │         │           │   │       │
      6 ·   ·   ·   └─────────┘ ·   ·   └───────────┘   └───────┘   ·
      7                                    ┊
      8 ·   ·   ·   ·   ·   ·   ·  ┌───────┐·   ·   ·   ·   ·   ·   ·
      9                            │       │
     10 ·   ·   ·   ·   ·   ·   ·  │ cache │·   ·   ·   ·   ·   ·   ·
     11                            │       │
     12 ·   ·   ·   ·   ·   ·   ·  └───────┘·   ·   ·   ·   ·   ·   ·
     13                                    ┊

That is the ragged row from above with the grid on, after each box was moved a step left and a step up, the last two were made a step wider and taller, and a box was drawn and moved right until it met the guide on column 35.

The spacing of the grid, whether it is on, the rulers and the guides belong to the drawing: they are saved with it, they are there when it is opened again, and a change to any of them is a change that `u` takes back.

`u` takes back the last change to the drawing and `U` makes it again, as far back as the drawing you started with and as far forward as the last change you made: drawing, moving, resizing, deleting, pasting, duplicating, editing a label or a text, border styles, arrow heads, moving the end of a line on or off a box, grouping and ungrouping, locking and unlocking, tidying, the grid and its guides, and opening another drawing. A shape that comes back is the shape it was. A deleted box comes back with the lines that were attached to it attached again, on the same sides and in the same places, so they follow it as before. Undo also puts the cursor, the view and the selection back where they were when the change was made, so you see what it did wherever you have gone since, and the status line names the change: `Undid move: U redoes it`.

A change is one step however many keys it took: a move from `m` to `Enter`, a label from `e` to `Esc`. A box and the label typed into it are two, so the label can be taken back without the box. Moving the cursor, selecting, copying, saving and exporting are not changes, and neither is a move or a label that you gave up with `Esc` or `Ctrl+C`. A new change after an undo is where the drawing goes on from, and what was undone can then no longer be redone. The keys work in NORMAL mode: while a text is typed `u` is a letter, and `Ctrl+C` is what puts the text back. The last 1000 changes are kept, for as long as the editor runs.

The mouse selects, moves and resizes, and that is all it does so far. The left button works in NORMAL mode, on the canvas; while a shape is being placed, a text typed or a question asked it does nothing, and neither do the other buttons, the wheel, or the button with Ctrl, Alt or Shift held. A drag that begins on empty canvas does nothing either.

A drag moves what is selected. Pressing the button on a shape that is not selected selects it first, so one press and one movement pick a shape up and move it; pressing it on a shape that is selected keeps the whole selection, so several shapes are dragged by any one of them. While the button is down the status line reads MOVE and shows how far the shapes have gone. They go as far as the mouse has, and stop at the edge of the canvas; with the grid on they land on the grid line or guide nearest to the mouse. Letting the button go finishes the move, which `u` then takes back in one step. Any key takes over from the mouse: `Esc` puts the shapes back, `Enter` leaves them, an arrow key moves them on.

A drag that begins on one of the four corner cells of a box resizes it instead: the status line reads RESIZE and shows the size, the corner goes with the mouse and the opposite corner stays where it is. Everything else is as in a move, and as with `r`: lines on the box follow, with several boxes selected the same corner of each goes by as much, the box stays at least 2 by 2 and on the canvas however far the mouse goes, and with the grid on the corner lands on the grid line or guide nearest to the mouse. A group is resized as one, by the corners of the area it takes up; a drag by any other corner of its boxes moves it. Every other cell of a box moves it, so a box of 2 by 2, which is all corners, is moved with `m`. A line is always dragged whole; `r` moves one of its points.

The mouse never scrolls: the shape stays under it, also at the edge of the window, so a drag ends in the part of the canvas that is on screen. To move something further, use `m` and the arrow keys. While minidraw runs, the terminal passes the mouse on to it and no longer selects text with it by itself; in most terminals holding Shift still does.

The status line at the bottom shows the mode, the cursor position as `column,row` counted from `0,0` in the top left corner, and the keys that apply.

## Files

A drawing is kept in a text file, by convention named `.mdr`, with one line for each shape:

    minidraw 1
    canvas 400x200

    box 1 at 2,1 size 12x5 style double label "api"
    box 2 at 24,1 size 10x5 style rounded label "db"
    box 3 at 24,8 size 10x3 style dashed label "cache"
    line 4 from 13,3 on box 1 to 24,3 on box 2 arrow
    line 5 from 7,5 on box 1 arrow via 7,9 to 24,9 on box 3 arrow
    text 6 at 2,12 "flow: api reads db,\nthen fills the cache"
    end

A shape that is locked has `locked` at the end of its line, and each group has a line of its own after the shapes, with a number of its own and the numbers of what is in it, shapes and other groups:

    minidraw 2
    canvas 400x200

    box 1 at 2,1 size 12x5 label "api"
    box 2 at 24,1 size 10x5 label "db"
    line 3 from 13,3 on box 1 to 24,3 on box 2 arrow
    text 4 at 2,8 "the service"
    box 5 at 0,0 size 40x12 label "vpc" locked
    group 6 of 1 2 3
    group 7 of 4 6
    end

A drawing with a group or a lock in it is format 2, which is what the first line says. A drawing with neither is still written as `minidraw 1`, byte for byte as before, so an older minidraw opens it; given a format 2 file, an older one says that it was written by a newer minidraw.

The grid and the guides come after the canvas, each on a line of its own: the spacing of the grid as COLUMNSxROWS and whether it is on, whether the rulers show, and where each guide is.

    minidraw 3
    canvas 400x200
    grid 8x4 on
    ruler on
    guide column 20
    guide row 12

    box 1 at 8,4 size 13x5 label "api"
    end

A drawing that has any of these is format 3. One whose grid is as it is in a new drawing, off and 4x2 with no rulers, and that has no guides, has none of these lines and is still format 1 or 2.

Positions are `column,row` and sizes `WIDTHxHEIGHT`, the numbers the status line shows. The number after `box`, `line` or `text` is the shape's own, and stays the same from one save to the next, so a change to one shape is a change to one line of the file. The lines are in the order the shapes were drawn, which is the order they cover each other in. A line names the boxes its ends are attached to (`on box 1`), has `arrow` after an end with a head, and lists its corners after `via`. In a label or text, `\n` is a line break, and `\"` and `\\` are a quote and a backslash; everything else is there as it was typed, in UTF-8. A box with a plain border has no `style`, and one without a label no `label`. The last line is always `end`.

Everything the drawing is made of is in the file: every shape with its place and size, the border styles, labels and texts as they were typed, the route of every line, its arrow heads, what its ends are attached to, the groups, and what is locked. Where the cursor was and what was selected are not. A file that minidraw saved, opened and saved again without a change, is the same file byte for byte.

`w` saves. The first time, in a drawing started without a file name, it asks for one in the status line; after that it saves to the same file without asking. `W` saves under another name. A name is taken as a shell takes it: relative to the folder minidraw was started in, with `~` for your home folder. If the name you type belongs to a file that is already there, and it is not the one this drawing was opened from, minidraw asks before it writes over it.

While a drawing has a file, the status line shows the file's name after the position, with a `*` after it for as long as the drawing has changes that are not in the file: ` NORMAL  12,3  network.mdr* `. Quitting, and opening another drawing with `o`, ask first while that star is there (or, in a drawing that has no file yet, while anything is drawn). `y` goes ahead and loses the changes, `w` saves first, and any other key goes back to the drawing. A change that you take back, such as a move ended with `Esc`, leaves nothing to save.

Undo does not touch the file. If you undo back past a save, the drawing is no longer the one in the file, so the star is there and quitting asks; redo forward to what was saved and the star is gone again. Opening another drawing with `o` can be undone like any change: `u` brings back the drawing that was open, under its own file name and with whatever was not saved in it, also if you gave that up with `y` when you opened the other one.

Saving never leaves half a file. The drawing is written to a new file next to the old one, which takes the old one's place only when it is complete; if anything goes wrong on the way, the status line says `Not saved` and why, and the old file is as it was.

A file that is not a whole drawing is not opened. If it was cut short, has a line that makes no sense, names a box that is not there, or is not a drawing at all, minidraw says which line is wrong and what it expected, and nothing else happens: from the command line it exits with that message, and with `o` the message is in the status line and the drawing you had stays on screen.

    $ ./bin/minidraw network.mdr
    minidraw: cannot open network.mdr: line 9: not written out in full: the file stops here, before its last line, "end"

The files can be edited by hand. Blank lines, extra spaces between words or at the ends of lines, and Windows line ends make no difference; the next save writes the file the way minidraw writes it. Anything minidraw does not know is an error, not something it skips, since it would be gone at the next save.

When a drawing is opened the cursor is on its top left corner. The view starts at the corner of the canvas if the whole drawing can be seen from there, and at the drawing otherwise.

## Diagrams written as text

A diagram can be written down instead of drawn: a text file that says what is in it, which minidraw opens as a drawing. It is a small language, with boxes and arrows between them so far. It says what is joined to what, and nothing about where the boxes go: minidraw works that out from the arrows, and puts each box below the boxes that point at it.

    # the shop
    box web  "Web shop"
    box api  "API\nserver"
    box db                  # shows its name
    box order-service

    web -> api
    api -> db
    api -> order-service
    order-service -> web

Saved as `shop.txt`, `./bin/minidraw shop.txt` opens it as

             ┌──────────┐
             │ Web shop │◄────────┐
             └────┬─────┘         │
                  │               │
                  │               │
                  │               │
                  ▼               │
              ┌────────┐          │
              │  API   │          │
         ┌────┤ server │          │
         │    └────┬───┘          │
         │         │              │
         │         │              │
         │         │              │
         ▼         ▼              │
      ┌────┐    ┌───────────────┐ │
      │ db │    │ order-service ├─┘
      └────┘    └───────────────┘

There are two kinds of line: a box, and an arrow.

A **box** is the word `box`, a name, and a label.

- The **name** is what the box is called in the file, and no two boxes have the same. It is made of letters, digits, `_` and `-`, and begins with a letter or `_`: `api`, `order-service`, `auth-gw`, `order_db`, `größe`, `cache2`.
- The **label** is what the box shows. It is written between double quotes as in the file of a drawing: `\n` is a line break, `\"` and `\\` are a quote and a backslash, and everything else is there as it is, in UTF-8. A box with no label shows its name, and `""` is a box that shows nothing.

An **arrow** is the names of two boxes with `->` between them, `web -> order-service`: a connector from the first box to the second, with an arrow head on the second.

- The `->` has a space on either side. A line is broken into its words at spaces and nowhere else, which is what lets a name have a `-` in it; `web->api` is one word, and an error.
- Both names are boxes of the file. An arrow may come before the lines of its boxes or after them, but a name that no box has is an error, so a name typed wrong does not quietly become a new box.
- An arrow goes from one box to another one, once: `a -> a` is an error, and so is the same arrow a second time. `a -> b` and `b -> a` are two arrows.
- That is all an arrow is so far: one head, no label, one arrow to a line.

Everything from a `#` to the end of the line is a **comment**, except inside a label. Blank lines, Windows line ends, and how many spaces or tabs are between two words make no difference.

The boxes are put in **layers**, from the top of the drawing down, and a box is below every box that points at it.

- A box that no arrow points at is in the first layer, at the top. Any other box is in the layer right under the lowest of the boxes that point at it: `db` above is under `api`, which is under `web`. So an arrow points down, however many layers it has to pass, and no box is further down than its arrows put it.
- The boxes of a layer are a row, from left to right in the order they are written in, with four columns between them. The layers are four rows apart, and each has its middle where the widest of them has, so that a box with one box under it is right above it, and a box with three is above the second.
- Arrows that go round in a circle cannot all point down, as `web -> api`, `api -> order-service` and `order-service -> web` above cannot. The one that points up is the arrow that closes the circle: the one of them that is written last. It puts no box under another. So the order of the arrows says which box of a circle is at the top; with `order-service -> web` written first, `order-service` would be.
- A box with no arrow at all is in the first layer too, and a description with no arrows is one row of boxes.
- A layer is as wide as its boxes make it, which can be wider than the screen: the canvas is 400 columns, and the view scrolls. Only a layer wider than the canvas, of some twenty boxes or more, goes on in a second row under its first.
- A box is as large as its label, with a cell to spare on either side, and at most 76 columns wide: a label with a line longer than the 74 cells inside such a box is broken into rows by it, as a label is in any box too narrow for it.

That is all the arranging there is so far. The boxes of a layer are in the order of the file whatever they are joined to, and nothing is done to keep lines from crossing.

The arrows are then drawn between the boxes where those are. Each is a connector as you would draw one in the editor, attached to its two boxes, and it is routed the same way: straight down where the one box is above the other, with as few corners as will do otherwise, round the boxes in its way, and clear of the other lines where there is room. Arrows that can be straight lines are given their places first; the others follow in the order they are written in, so of two that want the same way the one written first has it. Where many arrows leave one box, or pass between the same two layers, the lines run into each other, since there are four rows between two layers however many lines want to pass. Move the boxes where they belong in the editor, and the arrows follow.

A large description opens quickly: two hundred boxes with three hundred arrows between them in two thirds of a second on a machine with four processors, and in a second on one with one.

What opens is a new drawing, not the file. The status line says `New drawing from shop.txt: 8 shapes` and shows no file name, the boxes and lines are shapes like any others, and minidraw never writes to the description:

- `w` asks for a name, as in any drawing that has no file yet, and if the name you type is the description's, it asks before it writes over it.
- Quitting asks nothing until you have changed something: until then there is nothing in the drawing that the description does not have.
- What you change in the editor is in the drawing only. It does not go back into the description, and opening the description again makes the drawing anew, without those changes. Save the drawing under a name of its own (`shop.mdr`) to keep them.

`o` in the editor opens a description the same way, and `-export` makes the picture straight from one, with no editor in between:

    $ ./bin/minidraw -export ascii shop.txt
           +----------+
           | Web shop |<--------+
           +----+-----+         |
                |               |
                |               |
                |               |
                v               |
            +--------+          |
            |  API   |          |
       +----+ server |          |
       |    +----+---+          |
       |         |              |
       |         |              |
       |         |              |
       v         v              |
    +----+    +---------------+ |
    | db |    | order-service +-+
    +----+    +---------------+

minidraw tells the two kinds of file apart by how they begin: a file whose first word is `minidraw` is a drawing, and any other file is read as a description. The name of the file and its ending make no difference. A description is read whole or not at all, like a drawing: anything in it that minidraw does not know is an error, with the line and what was expected there, and nothing is opened.

    $ ./bin/minidraw shop.txt
    minidraw: cannot open shop.txt: line 11: there is a box "web" on line 2 already
    minidraw: cannot open shop.txt: line 11: there is no box "mail": a box that an arrow names has a line of its own, box mail

The drawing has the canvas of a new drawing, 400 by 200, and more rows if the layers need them; `-canvas` does not go with a description.

## Without a terminal

`-play` feeds the editor a script of keys, prints the final screen as text and exits. It is how the tests drive it, and it is handy for trying something out:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Esc>'

Add `-cursor` to mark the cell the cursor is on with `█`.

A file name after the options opens that drawing first, and `w` in the script saves it:

    ./bin/minidraw -play 'b<Right*11><Down*4><Enter>API<Esc>w' api.mdr
    ./bin/minidraw -play '' api.mdr

`-run` carries out the commands of the `:` line on a drawing, with no screen and no keys: the commands are in a text file, one to a line, written as they are typed after the colon.

    $ cat pictures.txt
    # the pictures for the README, and a copy
    find gateway
    export deploy.txt
    export ascii deploy-ascii.txt
    w backup.mdr

    $ ./bin/minidraw -run pictures.txt deploy.mdr
    Found "gateway": the first of 3, from the top
    Exported to deploy.txt: 8 shapes
    Exported to deploy-ascii.txt: 8 shapes, in ASCII
    Saved backup.mdr: 8 shapes

The commands are the ones of the editor: `w`, `w NAME`, `q`, `q!`, `wq`, `export NAME`, `export ascii NAME` and `find TEXT`. The colon may be written or left out, lines with nothing on them are passed over, and a line that begins with `#` is a remark. `-run -` reads the commands from the standard input. The file after the options is the drawing, or a diagram written as text, in which case `w NAME` is how the drawing made from it gets a file. It has to be there: `-run` does not begin a new drawing.

Each command prints what the status line would say. The first one that cannot be carried out ends the run: minidraw says which line it was and why, and exits with status 1, so `find` can be used to check that a drawing has a box. The commands before it have been carried out. `q` and `wq` end the run where they stand, and so does the end of the file; nothing is saved that no command saved.

Nobody is there to answer a question, so a command that would ask one is not carried out: `w` in a drawing that has no file, `export` with no name, and, since the editor asks before it writes over a file, any command that would write over one that is there. A file of commands that is run a second time stops there for that reason. `-overwrite` gives the answer beforehand, for all the commands:

    $ ./bin/minidraw -run pictures.txt deploy.mdr
    Found "gateway": the first of 3, from the top
    minidraw: pictures.txt: line 3: Not exported: deploy.txt is already there, and a script cannot be asked whether to write over it. With -overwrite it is written over

    $ ./bin/minidraw -run pictures.txt -overwrite deploy.mdr

`w` alone, which writes the drawing to the file it was opened from, needs no `-overwrite`, and the drawing's own file is never exported over with or without it.

Ordinary characters are typed; other keys are named in angle brackets, such as `<Up>`, `<S-Right>`, `<Enter>`, `<Esc>`, `<Del>`, `<Home>`, `<Right*12>` and `<Resize 100x30>`. The arrow head keys are written `<gt>` and `<lt>`, as in `l<Right*8><gt><Enter>`. A click of the mouse is `<Click 12,5>`: column 12, row 5 of the screen, counted from `0,0` in the top left corner. A drag is written as the terminal reports it, `<Press 12,5><Drag 13,5><Drag 14,6><Release 14,6>`. DESIGN.md has the full list.

## Export

An export is a picture of the drawing in plain text, to paste into a README, a comment or a mail. It is the drawing as it looks on the canvas, from its first row to its last and from its first column on, with no spaces at the ends of the lines:

    ╔══════════╗          ╭────────╮
    ║          ║          │        │
    ║   api    ╟─────────►│   db   │
    ║          ║          │        │
    ╚══════════╝          ╰────────╯
         ▲
         │
         │                ┌┄┄┄┄┄┄┄┄┐
         └───────────────►┆ cache  ┆
                          └┄┄┄┄┄┄┄┄┘

    flow: api reads db,
    then fills the cache

There are two kinds. `txt` is the picture above. `ascii` is the same picture for places that cannot show box-drawing characters: `-` and `|` for lines and the sides of boxes of every style, `+` where they turn or meet, `>` `<` `^` `v` for arrow heads, and `~` where a label is cut:

    +----------+          +--------+
    |          |          |        |
    |   api    +--------->|   db   |
    |          |          |        |
    +----------+          +--------+
         ^
         |
         |                +--------+
         +--------------->| cache  |
                          +--------+

    flow: api reads db,
    then fills the cache

What you typed is not changed in either: a label in Japanese is still in Japanese in the ASCII picture, and takes the same two columns for each character, so the borders are in line in both. A drawing whose labels and texts are ASCII gives a file that is ASCII and nothing else.

From the command line, with no screen and no terminal needed:

    ./bin/minidraw -export txt network.mdr network.txt
    ./bin/minidraw -export ascii network.mdr network.txt
    ./bin/minidraw -export ascii network.mdr | less

The last name is the file to write, in place of what it held; without it, or with `-`, the picture goes to the standard output. A drawing that cannot be opened is not exported: minidraw says what is wrong with it, as it does when it is asked to open it, exits with status 1, and leaves the file it was to write as it was.

    $ ./bin/minidraw -export txt network.mdr network.txt
    minidraw: cannot open network.mdr: line 9: not written out in full: the file stops here, before its last line, "end"

In the editor, `E` exports, and so does `:export flow.txt`, which is `E`, `t` and that name in one line; `:export ascii flow.txt` is `E`, `a` and the name. The kind comes first, as after `-export` in the shell, and `txt` may be left out. Without a name, `:export` and `:export ascii` ask for one. A file that is itself called `ascii` or `txt` is written with `:export txt ascii`. With shapes selected it exports those, drawn as if they were the whole drawing, so a box exported without the line that ends on it has a plain border there; with nothing selected it exports everything. It asks for the kind, `t` or `a`, then for the name of the file, which starts as the drawing's name with `.txt` or, after the first time, as the name used last. A file that is already there is asked about before it is replaced, unless this drawing was exported to it before, and the drawing's own file is never exported over. The selection marks, the cursor and the highlight colour are the editor's and are not in the picture.

## Tests

    go test ./...
    go test -race ./...

The first takes about a minute and a half and the second, with the race detector, about nine, on a machine with four processors. The editor's tests are eight and a half of those nine, out of the ten minutes that `go test` gives a package.

Some of the tests make up their own cases from a seed: random tidying, and random keys with groups, with tidying and with the grid. Each has one seed that it runs with by default. `internal/seeds/seeds.txt` is the list of the seeds they have been run with, and they pass with every one of them:

    MINIDRAW_SEED=list go test -v -timeout 30m -run 'TestRandomTidying|TestRandomKeysWith|TestRandomLanding|TestMarkTakesAStepBack' ./internal/...

That runs each seed of the list as a test of its own, `TestRandomKeysWithGroups/seed_4` and so on, and takes some minutes. `MINIDRAW_SEED=7` runs the same tests with seed 7 alone. A seed that is tried goes into the list, so that it is tried again the next time.

Each of these tests counts how often it got to the things it is there for and fails, saying they were hardly tried, if that was seldom. That is a failure like any other: the test has to be made to get there, as the one with groups does by making a group inside a group at the start of every round, rather than the seed changed.
