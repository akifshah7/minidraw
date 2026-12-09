# minidraw

A diagram editor that runs in the terminal: boxes, lines, arrows and text on a canvas you move around in, saved to files and exported as plain text (SVG is planned).

So far it is a canvas to draw on: boxes with labels, lines and arrows that join where they meet and stay attached to the boxes they connect, and free text, all of which can be selected, moved, resized, edited and deleted afterwards. A drawing is saved to a file that is plain text and opened again exactly as it was, and exported as a picture in plain text, with box-drawing characters or in ASCII. There is no SVG export yet, and no undo. [FEATURES.md](FEATURES.md) lists what is done and what is planned; [DESIGN.md](DESIGN.md) explains how it is built; [CHANGELOG.md](CHANGELOG.md) records what changed.

    go build -o bin/minidraw ./cmd/minidraw
    ./bin/minidraw                 # a new drawing
    ./bin/minidraw network.mdr     # open that drawing, or start it if there is no such file yet
    ./bin/minidraw -export txt network.mdr network.txt   # write it out as text, with no screen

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
| `w` or `Ctrl+S` | Save the drawing to its file. If it has none yet, type a name and press `Enter`. |
| `W` | Save under another name, which is the drawing's file from then on. The name starts as the one it has; `Ctrl+U` clears it. |
| `o` or `Ctrl+O` | Open another drawing: type its name and press `Enter`. Asks first if this one has changes that are not saved. |
| `E` | Export the drawing as text, or the selection if there is one: `t` for text as it looks on screen or `a` for ASCII, then type the name of the file and press `Enter`. |
| `q` or `Ctrl+C` | Quit. Asks first if there are changes that are not saved: `y` quits without them, `w` saves and then quits, any other key stays. |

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

Labels and text take what a terminal can show: letters with accents, however they are typed, Chinese, Japanese and Korean, and emoji. A character of those scripts and an emoji take two cells, and a box is measured in cells, so a label is centred, broken and cut by the cells it takes and the border stays in line:

    ┌────────────────┐       ┌──────────┐
    │ café 日本語 🚀 ├──────►│ 한글 👍  │
    └────────────────┘       └──────────┘

A letter with its accent is one character whether it was typed as one or as two, and so is an emoji made of several parts: the caret steps over it, and `Backspace` takes all of it. What cannot be shown is left out as it is typed or pasted, and the status line says how many were: tabs and other control characters, characters that show nothing, an accent with nothing before it to go on. Terminals do not agree on the width of every emoji. Where yours draws one wider or narrower than minidraw expects, that emoji may look cut or have a gap beside it, but the rest of the row stays where it belongs.

A box with other boxes inside it, such as a VPC around services, shows its label as a title in its top left corner instead of the centre. The title has the rows above the first box inside, so leave at least one free.

Selected shapes carry `◆` marks and are in the highlight colour: a box has a mark in the middle of each side, a line in the middle of each straight part, and a text one either side of each of its lines. On a box's border `s` takes the box, also where a line joins it; on the rest of a line it takes the line. `m`, `r`, `c`, `+` and the style keys with nothing selected take the shape under the cursor. With several boxes selected, `r` changes them all by the same amount.

Shapes copied together keep their places relative to each other, so a line copied along with the boxes it joins is attached to the copies. A paste that would land exactly on top of the same shapes, such as a second paste in the same place, goes a step down and right instead, so that nothing ends up hidden under its double. The clipboard is the editor's own; text pasted into the terminal still goes into a text.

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

Positions are `column,row` and sizes `WIDTHxHEIGHT`, the numbers the status line shows. The number after `box`, `line` or `text` is the shape's own, and stays the same from one save to the next, so a change to one shape is a change to one line of the file. The lines are in the order the shapes were drawn, which is the order they cover each other in. A line names the boxes its ends are attached to (`on box 1`), has `arrow` after an end with a head, and lists its corners after `via`. In a label or text, `\n` is a line break, and `\"` and `\\` are a quote and a backslash; everything else is there as it was typed, in UTF-8. A box with a plain border has no `style`, and one without a label no `label`. The last line is always `end`.

Everything the drawing is made of is in the file: every shape with its place and size, the border styles, labels and texts as they were typed, the route of every line, its arrow heads, and what its ends are attached to. Where the cursor was and what was selected are not. A file that minidraw saved, opened and saved again without a change, is the same file byte for byte.

`w` saves. The first time, in a drawing started without a file name, it asks for one in the status line; after that it saves to the same file without asking. `W` saves under another name. A name is taken as a shell takes it: relative to the folder minidraw was started in, with `~` for your home folder. If the name you type belongs to a file that is already there, and it is not the one this drawing was opened from, minidraw asks before it writes over it.

While a drawing has a file, the status line shows the file's name after the position, with a `*` after it for as long as the drawing has changes that are not in the file: ` NORMAL  12,3  network.mdr* `. Quitting, and opening another drawing with `o`, ask first while that star is there (or, in a drawing that has no file yet, while anything is drawn). `y` goes ahead and loses the changes, `w` saves first, and any other key goes back to the drawing. A change that you take back, such as a move ended with `Esc`, leaves nothing to save.

Saving never leaves half a file. The drawing is written to a new file next to the old one, which takes the old one's place only when it is complete; if anything goes wrong on the way, the status line says `Not saved` and why, and the old file is as it was.

A file that is not a whole drawing is not opened. If it was cut short, has a line that makes no sense, names a box that is not there, or is not a drawing at all, minidraw says which line is wrong and what it expected, and nothing else happens: from the command line it exits with that message, and with `o` the message is in the status line and the drawing you had stays on screen.

    $ ./bin/minidraw network.mdr
    minidraw: cannot open network.mdr: line 9: not written out in full: the file stops here, before its last line, "end"

The files can be edited by hand. Blank lines, extra spaces between words or at the ends of lines, and Windows line ends make no difference; the next save writes the file the way minidraw writes it. Anything minidraw does not know is an error, not something it skips, since it would be gone at the next save.

When a drawing is opened the cursor is on its top left corner. The view starts at the corner of the canvas if the whole drawing can be seen from there, and at the drawing otherwise.

## Without a terminal

`-play` feeds the editor a script of keys, prints the final screen as text and exits. It is how the tests drive it, and it is handy for trying something out:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Esc>'

Add `-cursor` to mark the cell the cursor is on with `█`.

A file name after the options opens that drawing first, and `w` in the script saves it:

    ./bin/minidraw -play 'b<Right*11><Down*4><Enter>API<Esc>w' api.mdr
    ./bin/minidraw -play '' api.mdr

Ordinary characters are typed; other keys are named in angle brackets, such as `<Up>`, `<S-Right>`, `<Enter>`, `<Esc>`, `<Del>`, `<Home>`, `<Right*12>` and `<Resize 100x30>`. The arrow head keys are written `<gt>` and `<lt>`, as in `l<Right*8><gt><Enter>`. DESIGN.md has the full list.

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

In the editor, `E` exports. With shapes selected it exports those, drawn as if they were the whole drawing, so a box exported without the line that ends on it has a plain border there; with nothing selected it exports everything. It asks for the kind, `t` or `a`, then for the name of the file, which starts as the drawing's name with `.txt` or, after the first time, as the name used last. A file that is already there is asked about before it is replaced, unless this drawing was exported to it before, and the drawing's own file is never exported over. The selection marks, the cursor and the highlight colour are the editor's and are not in the picture.

## Tests

    go test ./...
