# minidraw

A diagram editor that runs in the terminal: boxes, lines, arrows and text on a canvas you move around in, saved to files and exported as plain text or SVG.

So far it is a canvas to draw on: boxes with labels, lines that join where they meet, and free text. Nothing can be saved yet. [FEATURES.md](FEATURES.md) lists what is done and what is planned; [DESIGN.md](DESIGN.md) explains how it is built; [CHANGELOG.md](CHANGELOG.md) records what changed.

    go build -o bin/minidraw ./cmd/minidraw
    ./bin/minidraw

## Keys

| Key | What it does |
| --- | --- |
| Arrow keys | Move the cursor. With Shift, Ctrl or Alt: jump 8 columns or 4 rows. |
| `b` | Box: marks one corner. Move to the opposite corner and press `Enter` (or `b`), then type a label and press `Enter`. |
| `l` | Line: marks the start. Move to the end and press `Enter` (or `l`). If the end is not level with the start the line gets one corner; `Tab` bends it the other way. |
| `t` | Text: type, then `Enter`. |
| `e` or `Enter` | Type into the box or text under the cursor again. |
| `Alt+Enter` or `Ctrl+J` | New line while typing a text or label. |
| `Esc` | Cancel the shape being placed, or put back the text as it was. |
| `q` or `Ctrl+C` | Quit. Asks first if there is a drawing, since it cannot be saved yet. |

Lines join boxes and other lines where they meet: end a line on a box's edge, or in the cell next to it, and the edge gets a tee. Boxes are opaque, so a line drawn across one is hidden inside it and joins both edges. Lines that stay inside a box, such as a divider or the lines inside a container box, still show.

A box with other boxes inside it, such as a VPC around services, shows its label as a title in its top left corner instead of the centre. Leave the first row inside it free for the title.

The status line at the bottom shows the mode, the cursor position as `column,row` counted from `0,0` in the top left corner, and the keys that apply.

## Without a terminal

`-play` feeds the editor a script of keys, prints the final screen as text and exits. It is how the tests drive it, and it is handy for trying something out:

    ./bin/minidraw -size 40x8 -play 'b<Right*11><Down*4><Enter>API<Enter>'

Add `-cursor` to mark the cell the cursor is on with `█`.

Ordinary characters are typed; other keys are named in angle brackets, such as `<Up>`, `<S-Right>`, `<Enter>`, `<Esc>`, `<Right*12>` and `<Resize 100x30>`. DESIGN.md has the full list.

## Tests

    go test ./...
