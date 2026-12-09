# minidraw

A diagram editor that runs in the terminal: boxes, lines, arrows and text on a canvas you move around in, saved to files and exported as plain text or SVG.

So far it is a canvas to draw on: boxes with labels, lines and arrows that join where they meet and stay attached to the boxes they connect, and free text, all of which can be selected, moved, resized, edited and deleted afterwards. Nothing can be saved yet, and there is no undo. [FEATURES.md](FEATURES.md) lists what is done and what is planned; [DESIGN.md](DESIGN.md) explains how it is built; [CHANGELOG.md](CHANGELOG.md) records what changed.

    go build -o bin/minidraw ./cmd/minidraw
    ./bin/minidraw

## Keys

| Key | What it does |
| --- | --- |
| Arrow keys | Move the cursor. With Shift, Ctrl or Alt: jump 8 columns or 4 rows. |
| `b` | Box: marks one corner. Move to the opposite corner and press `Enter` (or `b`), then type a label and press `Esc`. |
| `l` | Line: marks the start. Move to the end and press `Enter` (or `l`). If the end is not level with the start the line gets one corner; `Tab` bends it the other way. `>` puts an arrow head on the end and `<` on the start. A line that starts or ends on a box is attached to it. |
| `t` | Text: type, then `Esc`. |
| `e` or `Enter` | Edit the label of the box under the cursor, or the text under it. |
| While typing | `Enter` starts a new line and `Esc` is done. The arrow keys, `Home` and `End` move in the text, and `Backspace` and `Delete` take characters out. `Ctrl+C` puts back what was there before. |
| `s` | Select the shape under the cursor. Where shapes are on top of each other it takes the one that shows; press `s` again to step to the next one underneath. |
| `a` | Add the shape under the cursor to the selection, or take it out if it is selected already. |
| `v` | Mark an area: move to its opposite corner and press `Enter` (or `v`). Every shape that lies wholly inside is added to the selection. |
| `m` | Move the selection with the arrow keys, by a jump with Shift, Ctrl or Alt. Lines attached to a box that moves follow it. `Enter` (or `m`) when done; `Esc` puts it back. |
| `r` | Resize: the arrow keys move one corner of the selected box, or one end or corner of the selected line. `Tab` goes to the next corner or point. `Enter` (or `r`) when done; `Esc` puts it back. |
| `>` `<` | Put an arrow head on the end of the selected lines (`>`) or on their start (`<`), or take it off again. |
| `d` or `Delete` | Delete the selection. This cannot be undone yet. |
| `c`, `x` | Copy or cut the selection. |
| `p` | Paste what was copied or cut, with its top left corner at the cursor. It is selected, so `m` moves it straight away, and it can be pasted again. |
| `+` | Duplicate the selection: a copy one step down and right of it, selected. |
| `1` `2` `3` `4` `5` | Give the selected boxes a border style: single `┌─┐`, double `╔═╗`, rounded `╭─╮`, heavy `┏━┓` or dashed `┌┄┐`. |
| `Esc` | Cancel the shape being placed, finish typing, or let go of the selection. |
| `q` or `Ctrl+C` | Quit. Asks first if there is a drawing, since it cannot be saved yet. |

Lines join boxes and other lines where they meet: end a line on a box's edge, or in the cell next to it, and the edge gets a tee. End a line on another line and that line gets a tee as well. Lines that only cross are not joined: the one going down is drawn unbroken and the one going across has a gap, `──│──`, so a `┼` between lines always means that they are joined. Boxes are opaque, so a line drawn across one is hidden inside it and joins both edges. Lines that stay inside a box, such as a divider or the lines inside a container box, still show.

A line that ends on a box is attached to it, and the status line says so. It makes no difference whether the line was drawn to the edge of the box, to the cell before it, or on into the box: it ends where it meets the edge. From then on the line follows the box. Move or resize either box and the line finds its way from one to the other again, with right-angle corners and as few of them as it takes; `Esc` puts it back along with the box. It stays on the sides it was drawn to while those face each other. When one box goes past the other, the line changes to the sides that face each other now, between the corners and, where the boxes are level, straight across. It goes round the other boxes, not behind them, and keeps clear of the other lines: it may cross one, but it does not run along it, does not cross it right behind its arrow head, and does not pass through the cell where it ends. Where another line ends on it, it still passes through that cell after it has been routed again, so the two stay joined. A box moved or resized onto a line between two others pushes the line aside in the same way, and the line goes back if the box moves on before you press `Enter`. A new box drawn on such a line is gone round too. Only where boxes leave no way round does a line pass behind one, the short way, and the status line says so. A line drawn across the inside of a box from edge to edge, a divider, moves and stretches with its box in the same way. A line with one end on a box and the other in the open keeps the open end where it is.

    ┌─────────┐                         ┌─────────┐
    │         │       ┌─────────┐       │         │
    │   api   ├──────►│   db    │       │   api   ├───┐
    │         │       └─────────┘       │         │   │   ┌─────────┐
    └─────────┘                         └─────────┘   └──►│   db    │
                                                          └─────────┘

To change where a line meets its box, select the line and press `r`: an end slides along the side it is on. Moved away from the side it comes off the box, and it is attached again to whichever box it is on, or one cell short of, when you press `Enter`. Moving a line by itself with `m` takes it off its boxes in the same way. Deleting a box leaves its lines where they are. A box moved or resized onto the end of a line takes that line.

An arrow head is drawn on the last cell of its line, which for a line that ends on a box is the cell before the edge.

A label is as long as you like. It is broken into rows at the spaces to fit its box, each row centred, and broken again whenever the box is resized; `Enter` starts a new row where you want one. If the box is too small for all of it, the rows that fit are shown and the last one ends in `…`. Nothing is drawn over the border, the status line says which part is cut, and the label is kept whole, so making the box larger with `r` shows it all again. While a label like that is being typed, the box shows the rows around the place you are typing in.

A box with other boxes inside it, such as a VPC around services, shows its label as a title in its top left corner instead of the centre. The title has the rows above the first box inside, so leave at least one free.

Selected shapes carry `◆` marks and are in the highlight colour: a box has a mark in the middle of each side, a line in the middle of each straight part, and a text one either side of each of its lines. On a box's border `s` takes the box, also where a line joins it; on the rest of a line it takes the line. `m`, `r`, `c`, `+` and the style keys with nothing selected take the shape under the cursor. With several boxes selected, `r` changes them all by the same amount.

Shapes copied together keep their places relative to each other, so a line copied along with the boxes it joins is attached to the copies. A paste that would land exactly on top of the same shapes, such as a second paste in the same place, goes a step down and right instead, so that nothing ends up hidden under its double. The clipboard is the editor's own; text pasted into the terminal still goes into a text.

The status line at the bottom shows the mode, the cursor position as `column,row` counted from `0,0` in the top left corner, and the keys that apply.

## Without a terminal

`-play` feeds the editor a script of keys, prints the final screen as text and exits. It is how the tests drive it, and it is handy for trying something out:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Esc>'

Add `-cursor` to mark the cell the cursor is on with `█`.

Ordinary characters are typed; other keys are named in angle brackets, such as `<Up>`, `<S-Right>`, `<Enter>`, `<Esc>`, `<Del>`, `<Home>`, `<Right*12>` and `<Resize 100x30>`. The arrow head keys are written `<gt>` and `<lt>`, as in `l<Right*8><gt><Enter>`. DESIGN.md has the full list.

## Tests

    go test ./...
