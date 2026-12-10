# Features

The whole plan, in the order it is meant to be built. Checked items work and
are covered by tests, and are what version 1.0.0 is. Open items are still
meant to be done: each was gone through for 1.0.0, tried on that build
where it can be tried, and kept. What was gone through and decided
against is in the last section, each with the reason.

## 1. Canvas (done)

- [x] Full-screen canvas larger than the window (400x200 cells by default, `-canvas WxH`)
- [x] Arrow keys move the cursor; with Shift, Ctrl or Alt they jump 8 columns or 4 rows
- [x] The view scrolls to follow the cursor, keeping a few cells in sight ahead of it, and stops at the canvas edges
- [x] Shapes can be larger than the window; the view follows the cursor from one corner to the other
- [x] Status line with mode, cursor position, and the keys that apply or a message
- [x] On a narrow screen the status line shortens in steps: long reminders first, `q quit` kept to 22 columns, the mode kept to the last
- [x] Terminal resize handled down to a single cell: the cursor stays on screen, and growing the window again brings back the same view
- [x] The whole screen is painted again whenever the window changes size, also when it is back at the size it had before the editor has looked (it used to paint nothing then, and what the terminal had cut off in between stayed missing)
- [x] Clean quit: `q` or Ctrl-C, asking first when there are changes that are not saved; the terminal is restored on quit, on a kill signal and on a crash
- [x] Shapes kept as objects with stable IDs, never as painted characters

## 2. Drawing

- [x] Box: `b` marks one corner, move, `Enter` or `b` marks the other
- [x] Box label: typed straight after placing the box, centred; `Enter` starts a new line and `Esc` is done
- [x] A label too long for one row is broken at the spaces to fit the box, every row centred; a word wider than the box is broken where the row is full
- [x] A label with more rows than its box has is cut: the rows that fit show, the last ends in `…`, nothing crosses the border, and the label is kept in full
- [x] Labels and text take characters two cells wide (Chinese, Japanese, Korean, emoji) and characters of several code points (a letter and its accent, joined emoji, flags); labels are centred, broken and cut by the cells they take
- [x] Half a character is never shown: not where a box hides one of its cells, not at the edge of the screen, not under a text put over one cell
- [x] On a terminal that measures an emoji differently, only that emoji is drawn wrong; the rest of the row stays in place
- [x] Container title: a box with boxes inside shows its label top left, just under its top edge, instead of centred
- [x] The title takes that place by itself, whichever was drawn first: a container drawn around boxes, or a box put inside a labelled one
- [x] The title is still the box's label: `e` on the container edits it
- [x] Inner boxes never cover the title; one that sits in the title row has its top edge overwritten by the title
- [x] Line: `l`, move, `Enter` or `l`; straight across or down
- [x] Bent line with one corner when the end is off to the side; `Tab` picks which way it bends
- [x] Corners, tees and crosses wherever lines and box edges share a cell
- [x] Lines that only cross are not joined: the one going down is unbroken and the one going across has a gap (`──│──`); `┼` is kept for real junctions, where a line ends or turns
- [x] Boxes are opaque: a line passing through one is hidden inside it and joins its edges, and a later box covers an earlier one
- [x] Lines that stay inside a box (dividers, lines inside a container) and boxes inside a box still show
- [x] Snapping: a line end one cell short of a box edge moves onto it and joins with `├ ┤ ┬ ┴`, when the line is placed and when a box is placed next to it
- [x] Ends two or more cells away, running alongside an edge, or already on one are left where they are
- [x] Free text anywhere: `t`, type, `Esc`; `Enter` starts a new line
- [x] `e` (or `Enter`) on a box or text types into it again; `Ctrl+C` puts back what was there
- [x] The shape being placed is previewed, highlighted, exactly as placing will leave it
- [x] Pasted text is typed into a text or label and never run as commands

## 3. Testing without a keyboard

- [x] Key scripts (`b<Right*12><Enter>`), run through the same decoding as real keys
- [x] Terminal emulator that rebuilds the screen from the program's output, read back as text
- [x] `minidraw -play SCRIPT -size WxH` prints the final screen and exits; `-cursor` marks the cursor's cell
- [x] `minidraw -play SCRIPT FILE` starts the script on the drawing in a file, and `w` in the script saves it
- [x] End-to-end test on a real pseudo-terminal: raw mode, resize, signals, restore
- [x] Tests that make up random cases from a seed: tidying, keys with groups, with tidying and with the grid, landing on the grid, a step taken back. Each runs with one seed by default, `MINIDRAW_SEED=N` gives it another, and `MINIDRAW_SEED=list` runs it with every seed in `internal/seeds/seeds.txt`, each as a test of its own
- [x] The list holds the seeds those tests have been run with (1 to 14 and 23), and every one of the tests passes with every one of them; a seed that is tried is added
- [x] The tests of random keys make the groups they are about themselves: a group inside a group at the start of every round in the one with groups, a group of two in the ones with tidying and with the grid, and another when none is left
- [x] The whole suite passes with the race detector on (`go test -race ./...`)
- [x] A message of the shell that is longer than the screen is found on a real terminal wherever the terminal breaks it (the test of a file cut short used to fail when the name of its folder moved the break)
- [ ] The random clicks and drags run from the list of seeds like the other tests of random cases (now: `TestRandomClicks` and `TestRandomMouseDrags` have one seed each, and so have the random tests of keys, snapshots, connecting, drags, scaling, wide content, boxes put against each other, descriptions and text)
- [ ] Room under the race detector: the editor's tests take about eight and a half of the 10 minutes `go test` gives a package on a machine with four processors (now: more random rounds there, or a slower machine, would need `-timeout`)
- [ ] A measurement of a key held down on a box with dozens of connectors that can be run again: the cells shown, how long after its press each is on screen, and how long after the last press the box stops (now: the numbers in the changelog are from a script that fed the editor keys at a set rate through a pipe and was not kept; `BenchmarkDrawingOfALargeDescription` measures the opening only, and the tests check that the box ends up where the keys say, not how soon)
- [ ] Every count that such a test checks made by the test itself (now: some still depend on the seed. On the worst seed of the list the test with groups undoes 150 changes where it wants 100, the test of a step taken back sees 4 steps go further than asked where it wants 2, and random tidying keeps 40 straight lines straight by sliding where it wants 25)
- [ ] The list of seeds run from one short command or as part of `go test ./...` (now: a long `go test -run` pattern from the README, about 8 minutes, with `-timeout 30m`)

## 4. Editing shapes

- [x] Select the shape under the cursor (`s`); selected shapes are highlighted and carry `◆` marks, which show in a plain text screen and leave the box's style in view
- [x] Where shapes overlap, the one showing in the cell is picked first: text, then a box if the cursor is on its border, then a line, then the box the cursor is inside; `s` again steps to the ones underneath
- [x] Add shapes to the selection one at a time, or take them out (`a`)
- [x] Select several shapes by marking an area (`v`): every shape wholly inside is added
- [x] Delete the selection (`d` or the Delete key)
- [x] Move the selection with the arrow keys (`m`); it stops at the canvas edge as one; `Esc` puts it back
- [x] Resize a box by any corner (`r`, `Tab` for the next corner); several selected boxes change by the same amount
- [x] Move the end or a corner of a line (`r`, `Tab` for the next point); the rest of the line follows and stays straight
- [x] Undo (`u`, `Ctrl+Z`) and redo (`U`, `Ctrl+Y`, `Ctrl+R`) for every change to the drawing: drawing, moving, resizing, deleting, cutting, pasting, duplicating, editing a label or text, styles, arrow heads, moving a line end on or off a box, opening another drawing
- [x] A change is one step however many keys it took; one that was given up or came to nothing is none; a box and its label are two
- [x] A shape that comes back is the same shape: a deleted box comes back with the lines that were attached to it attached again, on the same sides and cells
- [x] Undo and redo put the cursor, the view and the selection back where they were when the change was made, and the status line names the change
- [x] Undo back past a save leaves the drawing with changes to save, and redo forward to it with none; undoing an open brings back the drawing that was open, in its file, with what was not saved
- [x] Move the caret inside a text or label while typing: arrow keys, `Home` and `End`; characters go in at the caret, `Backspace` and `Delete` take them out there
- [x] Resizing a box breaks its label into rows again for the new size
- [x] The status line says which part of a label is cut: while it is typed, while its box is resized, and when the box is selected
- [x] A label with more rows than its box shows scrolls with the caret while it is edited
- [x] A title is broken into rows too, and keeps to the rows above the boxes inside
- [ ] Up and Down keep the column the caret set out from, across shorter rows (now: the column it is in, so a short row pulls it left)
- [x] `End` on a row that was broken where it was full, with no space, keeps the caret on that row; so do `Up` and `Down` to the end of a shorter one
- [x] The caret, `Backspace` and `Delete` go by whole characters: a letter with its accent, an emoji made of several parts
- [x] Copy (`c`), cut (`x`) and paste (`p`) the selection; the pasted shapes land with their top left corner at the cursor and are selected
- [x] Duplicate the selection (`+`): a copy a step down and right, selected
- [x] Box styles: single, double, rounded, heavy and dashed, set on the selected boxes with `1` to `5`
- [x] The style stays with the box when it is moved, resized, duplicated, copied or cut and pasted
- [x] Lines join boxes of every style, in the nearest character there is where the exact join does not exist
- [x] Shapes copied together stay together: a line copied with its boxes ends on the copies
- [x] A paste never lands exactly on a shape just like it (it steps aside) or off the canvas, and pasting with nothing copied only says so
- [x] Group the selection (`g`): one `s` on any shape of a group picks all of it, `a` adds or takes out all of it, an area takes all of it or none
- [x] A group is moved, deleted, cut, copied, pasted, duplicated and styled as one; copies of a group are a group of their own; a line to a box outside the group stays attached
- [x] Groups inside groups: a group grouped with other shapes or groups is inside the new group
- [x] Ungroup (`G`) one level at a time: the outermost group goes, what was in it stays selected, and the groups inside it are still groups
- [x] Resize a group as one (`r`): a corner of the area it takes up moves, and every shape keeps its place in it in proportion, lines routed again
- [x] Lock the selection (`k`): a locked shape cannot be selected, moved, resized, edited, copied or deleted; `K` on it unlocks it. A group is locked as a whole
- [x] Groups and locks are kept in the file, and grouping, ungrouping, locking and unlocking are undone and redone like any other change
- [x] A line that is in a group stays attached to a box outside the group when the group is moved or resized; its other end goes along if it is free
- [x] Align the selected shapes (`T`, then `l`, `r`, `t`, `b`): left, right, top or bottom edges in line with the one furthest out
- [x] Centre them on one column (`T` `c`) or one row (`T` `m`)
- [x] Spread them evenly across (`T` `a`) or down (`T` `d`): the two at the ends stay, the gaps between the others are the same
- [x] Make boxes and groups the same width, height or size (`T`, then `w`, `h`, `s`): that of the largest, from the top left corner
- [x] Tidying takes a group as one shape, leaves what is locked where it is, and has the connectors follow; a connector that was straight stays straight where it can
- [x] Each way of tidying is one change for undo and redo
- [x] A grid that is turned on and off (`#` `g`), with a spacing that can be set (`#` `s`, columns x rows; 4x2 to start with): while it is on, a box and a line are drawn from grid line to grid line, a move stops with the top left corner of the selection on the grid, and a resize takes the corner, or the point of a line, to the next line
- [x] A line begun on a box or beside one starts there and is attached, grid or not, and an attached end slides along its side from cell to cell
- [x] Guides on a column or a row (`#` `c`, `#` `r` at the cursor; the same key there removes one): corners and line ends stop at them, and a selection that is moved stops with either edge on one
- [x] Rulers along the top and the left edge (`#` `u`), with the guides marked on them and the cursor's column and row picked out
- [x] The grid, its spacing, the rulers and the guides are saved with the drawing, and each change to them is one change for undo and redo
- [x] A step on the grid goes all the way to the next line or is not taken, and the status line says why
- [x] A group that is nothing but lines held by a box outside it is moved on the grid by their free ends, which are all that moves
- [ ] Put the shapes that are there onto the grid in one go (now: each lands when it is next moved or resized)
- [ ] Texts and pasted shapes start on the grid (now: where the cursor is; they land when moved)
- [ ] Select one shape inside a group without ungrouping it (now: ungroup first; `e` edits a label or text in a group where it is)
- [ ] A mark on the canvas for what is locked, and a way to unlock everything at once (now: the status line says a shape is locked when a key would have picked it, and `K` unlocks one at a time)
- [ ] Bring to front, send to back
- [ ] Lines with more than one corner, drawn point by point
- [x] Snap again when a box is moved or resized next to a line end: when the move or resize is finished

## 5. Arrows and connectors

- [x] Arrowheads on either end of a line or on both: `>` for the end and `<` for the start, while the line is placed or on the selected lines afterwards
- [x] A head sits on the last cell of a free end, and on the cell before the border where the line ends on a box, which leaves the border whole
- [x] Connector: a line whose ends are attached to boxes. An end is attached to the box whose side it meets, from outside or, like a divider, from inside
- [x] A line drawn into a box, or begun inside one, is attached where it crosses the border
- [x] Line ends are attached whenever a change leaves them on a box: a line or box placed, a move or resize finished, shapes pasted
- [x] Connectors stay attached and re-route when a box is moved or resized, with right-angle corners and as few of them as will do
- [x] A connector keeps its own route while that is as good as any, and a box moved away and back in one go leaves it as it was; `Esc` puts connectors back with their boxes
- [x] Resizing a box leaves a connector on the cell it is on while that is still on the side; a divider stays a divider
- [x] An attached end slides along its side (`r` on the line); moved off the side it comes off the box, and put on a box it is attached again
- [x] Shapes copied together are attached to each other like the originals; deleting a box leaves its lines where they are, with free ends
- [x] A connector changes sides by itself when its box goes past the box at its other end: it is on the sides that face each other, never on a corner, and straight where the boxes are level
- [x] An arrow head has the line coming straight to it, not round a corner in its own cell, wherever there is a second cell to turn in
- [x] Connectors go round the boxes in their way and pass behind one only where there is no way round, which the status line says
- [x] A box moved, resized or drawn onto a connector between two others pushes it aside, for as long as it is there
- [x] A connector whose way out of its box is covered by a box put right against it leaves through the nearest free cell of that side, or through another side, and goes round
- [x] Connectors keep apart: one may cross another but does not run along it or turn where its arrow head is; lines drawn to share cells may go on sharing them
- [x] A connector between two boxes that touch or overlap stays between them, out of sight, and does not go all the way round
- [x] A connector does not cross another right behind its arrow head, or pass through the cell where another line has a free end
- [x] A junction stays: a connector that another line ends on still passes through that cell when it is routed again
- [x] A box with dozens of connectors on it keeps up with the arrow keys: the places it is likely to be taken to next are worked out on every processor before the key comes, a place it has been in is not worked out again, and when a key held down comes faster than the places can be worked out, the box is shown in fewer of them and stops when the key is let go
- [ ] The same for a box with dozens of connectors that is resized, moved on the grid or dragged by the mouse (now: every step routes all of them again when it is asked for, about a tenth of a second for forty connectors in a crowded drawing; reports of the mouse that pile up meanwhile are one step)
- [ ] A step with dozens of connectors that takes less work, so that a machine with one or two processors shows every cell of the way under a key held down, and one with four does for a keyboard that repeats faster than thirty times a second (now: with one processor the box is shown in two cells of five and stops a quarter of a second after the key, with two in two of three; with four, a keyboard at forty presses a second has it shown in four of five, up to six cells apart)
- [ ] Presses of an arrow key that are taken together stop where they would have stopped one at a time (now: the presses a box with dozens of connectors owes a key held down are one step, which goes as far as it can, as a jump does; where a cell on the way would have refused the box, for a line that needs the cell beside it, and the cells after it would not, the box goes on past it)
- [ ] A line end attached to a line, so that it follows when that line moves as a whole or has to leave the junction (now: the end stays where it is, like any free end)
- [ ] A box pasted or duplicated onto a connector pushes it aside (now: only once it is moved)
- [ ] A box drawn, pasted or duplicated right against the cell where a connector leaves its box lets it leave through another cell (now: only a box that is moved or resized there does; until then the line passes behind the new box)
- [ ] Reported once and not reproduced: one arrow of a box gone after its group was dragged with the mouse and the drag undone, one of the group having been duplicated just before (if it is seen again: save under another name with `W` before anything else, and note the status line after each key)
- [ ] Label on a line or connector

## 6. Files

- [x] Save to and load from a file given on the command line: `minidraw FILE` opens it, or starts a new drawing under that name if there is no such file; `w` saves
- [x] File format that is readable and diffs well in version control: text, one shape to a line, IDs that stay the same from save to save
- [x] The file keeps everything: shapes in drawing order, places and sizes, border styles, labels and texts as typed, line routes, arrow heads, attachments, groups, locks, canvas size, the grid and the guides
- [x] A drawing with groups or locks is format 2; one with neither is still written as format 1, unchanged, and opens in an older minidraw
- [x] A drawing with a grid that is on or has another spacing, with rulers or with guides is format 3; one without is still written as format 1 or 2
- [x] A file that was saved, opened and saved again without a change is the same file, byte for byte
- [x] Labels and text come back as they were typed, code point for code point: quotes, backslashes, line breaks, accents apart from their letters, wide characters
- [x] Save from inside the editor (`w`, `Ctrl+S`), with the name typed in the status line if the drawing has none
- [x] A command line in the status line, opened with `:` as in vim: `:w` and `Enter` save as `w` does, and the `Enter` is not left over for the shape under the cursor; `Esc`, or `Backspace` with nothing typed, leaves it
- [x] `:q` and `Enter` quit as `q` does: at once when everything is saved, and with the same question when there are changes that are not (`y` quits, `w` saves first, any other key stays)
- [x] `:wq` and `Enter` save and then quit; if the save does not go through (it fails, or is backed out of at the name or at the question about writing over a file) the editor stays open and says why
- [x] `:q!` and `Enter` quit without asking: changes that are not saved are lost, and the file is as it was
- [x] `:w NAME` and `Enter` save under that name, as `W` does with the name typed: the file is the drawing's file from then on, and a file that is there already and is not this drawing's is asked about first
- [x] The commands of the `:` line run from the shell on a drawing or a description, with no screen: `minidraw -run COMMANDS FILE`, where COMMANDS is a text file with one command to a line (`-` for the standard input), with or without the colon; lines that begin with `#` are remarks. What each command did is printed, and the first that cannot be carried out stops the run with its line, the reason and exit status 1
- [x] A command in such a file that would ask something is not carried out, since nobody is there to answer: `w` in a drawing with no file, `export` with no name, and any command that would write over a file that is there, unless `-overwrite` is given
- [ ] The `:` line among the reminders of the status line (now: they name `w save` and `q quit`, and the commands are in the README and in `minidraw -h`)
- [ ] More commands for the command line, such as `:x`, `:wq NAME` and `:e NAME` (now: `:w`, `:w NAME`, `:q`, `:q!`, `:wq`, `:export [txt|ascii] NAME` and `:find TEXT`; anything else is named in the status line and does nothing)
- [x] Open another drawing from inside the editor (`o`, `Ctrl+O`)
- [x] Unsaved-changes marker in the status line (`*` after the file's name); quit asks only when there are changes
- [x] Opening another drawing asks first when there are changes; at both questions `w` saves and goes on
- [x] Save under another name (`W`); saving over a file the drawing did not come from asks first
- [x] A file that is cut short, damaged or not a drawing is refused with the line and the reason, on the command line and in the editor; it is never opened as an empty or smaller drawing, and the drawing on screen stays
- [x] No half-written files: a save writes a new file beside the old one and renames it into place, and a failed save leaves the old file as it was
- [x] An opened drawing is in view, with the cursor on its top left corner
- [ ] Autosave and recovery: unsaved work kept in a file beside the drawing as it is made, and offered back after a crash, a kill signal or a closed terminal (now: it is lost)
- [ ] Notice that the file was changed on disk by something else while the drawing is still open here, and ask before saving over it (now: the next save replaces it without a question)
- [ ] File names with double-width characters typed in the editor (now: such a file can only be named on the command line or in a file of commands for `-run`, and shows as `?`, in what `-run` prints as well)

## 7. Export

- [x] Plain text, cropped to the drawing: the picture as it looks on the canvas (`E`, then `t`)
- [x] Plain text with ASCII only for what the drawing is made of (`+`, `-`, `|`, and `>` `<` `^` `v` for arrow heads), for places that cannot show box-drawing characters (`E`, then `a`); what was typed is kept, and wide characters stay in line
- [x] Export the selection only, drawn as a drawing of its own
- [x] `:export NAME` in the editor's `:` line writes what `E`, `t` and the name write: the picture as it looks on the canvas, of the selection if there is one, with the same question before a file is replaced; `:export` alone asks for the name
- [x] `:export ascii NAME` writes what `E`, `a` and the name write, the picture in ASCII; `:export txt NAME` is `:export NAME`, the kinds being the ones `-export` takes in the shell
- [x] Export from the command line without opening the editor: `minidraw -export txt|ascii FILE [OUT]`, to a file or the standard output; a file that is not a whole drawing is refused with the line and the reason
- [x] An export never replaces a file without asking, except one this drawing was exported to before, and never the drawing's own file
- [ ] SVG export, from the editor and from the command line (`-export svg`)

## 8. Mouse

- [x] A click with the left button on a shape selects it, the same as `s` with the cursor there: the cursor goes to the cell, what shows in it is picked first, a group is picked whole and what is locked is passed over
- [x] A second click on the same cell steps to the shape underneath; `s` goes on from a click and a click from `s`
- [x] A click on empty canvas moves the cursor and leaves the selection as it is
- [x] A click leaves the view where it is, also on a cell nearer its edge than the cursor gets with the keys; from there the view follows the cursor a cell at a time
- [x] The terminal is asked to report the mouse while the editor runs, and told to stop on quit, on a kill signal and on a crash; a terminal that reports in the older form only is read as well
- [x] Clicks and drags in key scripts (`<Click 12,5>`, `<Press 12,5><Drag 13,5><Release 13,5>`), sent and decoded as a terminal reports them
- [x] Drag a shape to move it, as `m` and the arrow keys do: press the button on it, move the mouse, let go; lines on it follow, `Esc` puts it back, and the move is one step for undo
- [x] A drag takes everything that is selected if the shape under the mouse is, and a shape reached by a second click, under another, is the one it moves
- [x] What is dragged stays under the mouse: it goes as far as the mouse is from where the button went down, whichever cells the terminal leaves out or reports twice, and the view stays where it is
- [x] A drag stops at the edge of the canvas and where a line needs its cell beside a box, says so, and comes away when the mouse comes back
- [x] With the grid on, what is dragged lands on the grid line or guide nearest to the mouse, and back where it began when the mouse is
- [x] A key pressed during a drag takes over from the mouse: `Esc` puts everything back, `Enter` finishes, an arrow key goes on from where the mouse left it
- [x] Drag a box by one of its corners to resize it, as `r` and the arrow keys do: the corner goes with the mouse and the opposite corner stays, lines on the box follow, `Esc` puts it back, and the resize is one step for undo
- [x] With several boxes selected the same corner of each goes by as much, and a group is resized as one by a corner of the area it takes up
- [x] The corner stops where the box is 2 by 2 and at the edge of the canvas, and with the grid on it lands on the grid line or guide nearest to the mouse
- [ ] Scroll the view when a drag reaches the edge of the window (now: a drag ends in the part of the canvas on screen; `m` and the arrow keys go further)
- [ ] Add a shape to the selection, or take it out, with a click (now: `a`; a click with Ctrl, Alt or Shift held does nothing)
- [ ] Clicks while something else is going on: the other corner of a box, the end of a line, the caret in a text (now: the mouse does something in NORMAL mode only, and in a move or a resize it began itself)
- [ ] Drag to draw a box or a line, and to mark an area
- [ ] Drag the end or a corner of a line to move that point, as `r` does on a line (now: a line is dragged whole)
- [ ] Wheel to scroll

## 9. Diagrams as text

- [x] A diagram written as text, a line for each box (`box NAME "LABEL"`), opens as a drawing of those boxes: named on the command line, with `o` in the editor, and for `-play`
- [x] Arrows between boxes, by name, written with spaces around them (`web -> order-service`): each is a connector from the first box to the second, attached to both, with an arrow head on the second
- [x] An arrow may come before its boxes or after them; one that names a box the file does not have, comes back to its own box, or is there twice is refused with its line
- [x] Arrows are routed as connectors are in the editor: straight where the boxes are side by side or one above the other, with as few corners as will do otherwise, round the boxes in the way, and off the cells of a box that other lines are on
- [x] The arrows that can be straight have their places first, and the others follow in the order of the file
- [x] The connectors follow their boxes when those are moved in the editor
- [x] A label is written as in the file of a drawing, with `\n` for a line break; a box with no label shows its name
- [x] Names as services have them, with `-` in them (`order-service`, `auth-gw`): letters, digits, `_` and `-`, beginning with a letter or `_`
- [x] Comments from a `#` to the end of the line, blank lines, and spaces as you like
- [x] A description with a mistake in it is refused with the line and the reason, and never opened in part: a name used twice or that cannot be one, a label without its quotes, an arrow without its spaces, a statement that is not known
- [x] The file says which it is: one whose first word is `minidraw` is a drawing, any other is read as a description, and no part of a drawing can be read as one
- [x] Layout from the arrows: the boxes are in layers from the top down, and a box is below every box that points at it, in the layer right under the lowest of them; a box that nothing points at is in the first layer
- [x] Of the arrows of a circle (`a -> b`, `b -> c`, `c -> a`) the one written last points up, and puts no box under another
- [x] The boxes of a layer are a row in the order they are written in, the layers are four rows apart, and each has its middle where the widest has, so that a box with one box under it is right above it
- [x] A layer is as wide as its boxes, which can be wider than the screen; one wider than the canvas goes on in a second row
- [x] A box is as large as its label and at most as wide as a screen; a label too long for that is broken to fit, and the canvas has as many rows as the layers need
- [x] What opens is a new drawing in no file: minidraw never writes to the description, the first save asks for a name and asks again before writing over the description, and quitting asks nothing until the drawing is changed
- [x] Opening a description is undone and redone like the opening of a drawing
- [x] A picture straight from a description, with no editor: `minidraw -export txt|ascii FILE [OUT]`
- [ ] Fewer lines that cross: the boxes of a layer in the order that suits their arrows (now: the order of the file)
- [ ] A box above the boxes it points at, wherever they are in their layer (now: every layer has its middle where the widest has)
- [ ] Room for as many lines as pass: more rows between two layers and more columns between two boxes where many arrows go through (now: four rows and four columns whatever passes, so with more arrows than boxes, or many on one box, lines share cells, run through the cell of another's arrow head and close along boxes)
- [ ] A place kept in a layer for an arrow that passes it on its way to a layer further down (now: it goes between two boxes of that layer wherever it finds a way, or round the end of the layer)
- [ ] Diagrams that go from left to right
- [ ] More kinds of arrow: a line with no head, a head at both ends, a label, several in a row (`a -> b -> c`), one that comes back to its own box (now: `->` between two different boxes, once)
- [x] A large description opened quickly: an eighth of a second for a hundred boxes and as many arrows, and two thirds of a second for two hundred boxes with three hundred (one second on a machine with one processor), with every arrow where it was before
- [ ] More of what a drawing has, in the language: border styles, boxes inside boxes, free text
- [ ] A name offered for the first save of a drawing made from a description (now: typed in full)
- [ ] A canvas of another size for such a drawing (now: 400 wide, and 200 high or as high as the boxes need; `-canvas` is refused)

## 10. Later

- [ ] Help screen listing the keys (now: `minidraw -h` has the options, the commands of the `:` line and how a script of keys is written; the keys are in the README, and the status line names the ones that apply)
- [x] A way to see which minidraw is running: `minidraw -version` prints `minidraw 1.0.0` and exits, with no terminal needed, and `minidraw -h` begins with the same
- [ ] The build as well as the release in what `-version` prints: the commit it was built from, and whether the code was changed after it (now: every build of 1.0.0 says the same, so an old build in another folder, where two reports in one round came from, is told from a new one only once the number has gone up)
- [ ] Line styles: dashed, double, heavy
- [ ] Grow the canvas when drawing reaches its edge (now: a drawing keeps the canvas it was begun with, what is drawn stops at its edge, and `-canvas` is for a new drawing only; the size of one that is there is changed by hand, in the `canvas` line of its file)
- [x] Jump to a shape by searching its text: `:find gateway` puts the cursor on the first shape with that in its label, or in its text, and brings the shape into view. The first is the one highest up, then furthest left; capitals and small letters are the same, and a line break in a label is a space
- [ ] Go on to the next shape that has it, and back (now: `:find` again goes to the same first one, and the status line says how many there are)
- [ ] Characters two cells wide in the `:` line, so that a label in Japanese or with an emoji can be looked for (now: left out as they are typed, as in a file name, so that `:find 日本` asks `Find what?`; `find` in a file of commands for `-run` takes them)

## 11. Looked at and left

Not planned. Each was an open item above, or was found while something
else was done, and is here with the reason, so that it is not found a
second time. One that turns out to be wanted goes back where it came from.

### Drawing and editing

- A skin tone measured as part of the character before it only where that character can take one (now: after any arrow, box-drawing character or other symbol from U+2190 to U+2BFF it is counted as part of it and given no cells, where a terminal draws an emoji of two). Left: nobody puts a skin tone after an arrow on purpose, and where it happens only that character is drawn wrong and the rest of the row stays in place, as with any emoji a terminal measures differently.
- Undo while a text or label is being typed. Left: the caret, `Backspace` and `Delete` change what is being typed, `Ctrl+C` puts back what was there, and when it is done all of it is one step for `u`.
- Undo history that outlasts the editor (now: the last 1000 changes, kept until it quits). Left: it would have to be in the drawing's file, which is kept short and readable so that version control shows what was changed, and version control is also where the older states of a drawing are.
- The status line saying so when a box put, moved or pasted inside another leaves the outer box's title cut. Left: the `…` at the end of the title shows it on the canvas at that moment, and the status line says which part is cut as soon as the outer box is selected or edited.
- A style for new boxes: the one used last, or one chosen before drawing (now: always single). Left: a style key with nothing selected sets the box under the cursor, so it is one key after the box is drawn, and one key for any number of boxes that are selected.
- Tidying by the shape picked first or last instead of the outermost edge or the largest size, and to a gap or a size that is typed. Left: there are eleven ways to tidy, each with one key and no question; a place of your choosing is what a guide is for, and `r` shows the size as it sets it.
- A group that is nothing but lines held by a box outside it, moved towards that box by a step on the grid that would take a free end into the box (now: the step is not taken). Left: it is one case of one kind of group, the status line says why the step is refused, and with the grid off it is taken.
- Guides that shapes land on while the grid is off. Left: with the grid off every cell can be landed on, and a guide is still drawn, so a shape is put on it by going there. A guide is a line to stop at only where a step is longer than a cell, which is the grid.
- Moving a guide, and removing all guides at once. Left: taking a guide away and putting another down are two keys each, and a drawing has a handful.
- The edges and centres of other shapes as lines to land on. Left: `T` puts shapes in line with each other afterwards, by their edges or their centres, and a guide can be put on any edge.
- Turning the grid off for one move without leaving the move. Left: `Esc`, `#` `g` and `m` do it in four keys, and a move that was given up is no step for undo.
- The title row kept clear: a box placed in a container's title row moved down a row, or refused. Left: what happens there is settled and can be seen, the title is written over the top edge of that box, and moving the box down a row clears it. A box that is not where it was put, or is not there at all, is worse.
- A text that belongs to the box it lies on: moved, resized and deleted with it. Left: that is the label, which `e` on the box types. A second text on a box goes along with it once the two are grouped with `g`.

### Connectors

- A choice of the side and the place where a connector meets its box. Left: an end slides along its side with `r`, and taken off the side and put on another it is attached there; a connector also changes sides by itself when its boxes go past each other.
- A line that crosses the border of a box, as one from a box in a container to a box outside does, drawn as crossing it (now: `┼` on the border, like a junction). Left: there is no character that says it better. A gap, as where two lines cross, would break the border of a box the line has nothing to do with, or the line.
- An end that gave way to a box put against it going back to its cell when that box is taken away later (now: it goes back during the move only). Left: every end would have to keep where it once was, for good; `r` slides it back.
- A turn, or `Enter`, during a move of a box with dozens of connectors waits for the one place that is being worked out when the box is behind a key held down: 38 ms with forty connectors on four processors, and one step at the most, 30 to 150 ms, on one. Left: the step has to be finished for the drawing to be the one the keys asked for, the wait is never more than that one step, and the open item about a step that takes less work is what would shorten it.
- Every processor of the machine is at work while an arrow key is held down on such a box. Left: that is what lets the box keep up, and it is over a moment after the key is let go. `GOMAXPROCS=2 minidraw FILE` keeps minidraw to two processors, at the price of fewer of the cells on the way being shown.

### Files and export

- A way to say for one command of a script that it may write over a file (now: `-overwrite` for all of them). Left: the commands that may write over a file can be in a file of commands of their own, run with `-overwrite`.
- `find` in a script saying where the shape is (now: that it was found, and with more than one, how many shapes have the text). Left: in a script `find` is there to check that a drawing has a box, which the exit status says, and no command of a script can use a place.
- An unsaved-changes marker for a drawing that has no file yet. Left: the star goes with the name of the file. With no file, whatever is drawn is not saved, and quitting and opening another drawing ask.
- File name completion with `Tab`, and a list of the drawings in a folder. Left: the shell has both, and that is where a drawing is named when minidraw is started; in the editor a name is typed the few times a second drawing is opened or one is saved under another name.
- An ASCII export that tells the box styles apart (now: every style is `+`, `-` and `|`). Left: the ASCII picture is for places that show nothing else, and there those three are what a box is made of. The styles are in the `txt` picture.
- Exporting the selection from the command line, or a part of the canvas. Left: there is no selection outside the editor and the shell has no way to name shapes; `E` in the editor exports what is selected.
- `:find` taking a letter and its accent as the same letter however it was typed (now: `é` as one code point and as `e` with the accent after it are two different texts). Left: it needs the tables that say which letter and accent make which character, and the standard library, which is all there is here, has none. A label typed on the keyboard the search is typed on is found.

### Mouse

- A way to move a 2 by 2 box with the mouse (now: it is all corners, so a drag resizes it). Left: a box of 2 by 2 has no inside and shows no label; `m` moves it.
- Resizing a group with the mouse by any corner of the area it takes up (now: only where a box of it has its corner there). Left: that area is outlined only once `r` is pressed, so there is nothing to take hold of before; `r` takes any corner.
- Noticing that the button was let go outside the window (now: the move or resize stays on until `Enter`, `Esc` or the next time the button is let go). Left: a terminal does not report what the mouse does outside its window, so there is nothing to notice it by.
- Reported once in GNOME Terminal and not reproduced: clicks still reported to the shell after `q`. Left: it was not seen again, and on a pseudo-terminal the reports are switched off on every way out, which the tests check. If it is seen again: `printf '\033[?1006l\033[?1002l\033[?1000l'` before `reset`, and the exit code.
- A way to leave the mouse to the terminal, for selecting text on screen. Left: most terminals still select with Shift held while a program has the mouse, and `E` writes the picture as text.

### Diagrams as text

- A way to say which box of a circle is at the top. Left: the order of the arrows says it: the arrow of the circle that is written last points up.
- Boxes named by an arrow alone, with no line of their own (now: an error). Left: on purpose. A name typed wrong would be a new box, and nothing would say so.
- The description opened again without losing what was moved by hand since. Left: it would need a record, kept somewhere, of which box of the drawing is which box of the description and of what was moved. A drawing saved under a name of its own keeps what was changed, and the description is where to begin anew.

### The terminal and what it shows

- Keys typed before the editor has taken over the terminal read as they were typed (now: an `Enter` typed that early arrives as a line feed and does nothing). Left: it is the first instant after the program is started, the terminal has changed the key before minidraw can read it, and the key that is lost does nothing.
- Colour for shapes. Left: a drawing is plain text in its file and in both exports, where there is no colour. The one colour on screen is the editor's own, for what is selected.
- Marks that take a cell of their own, as in Devanagari and Tamil (now: refused in text and labels). Left: terminals do not agree on the cells such a syllable takes, so the border of a box beside one could not be kept in line. Refusing them is what keeps the drawing whole.
- Text written from right to left (now: shown in the order it is kept). Left: some terminals turn such text round themselves and some do not, and minidraw cannot ask which.
- A way to say how the terminal measures emoji. Left: where a terminal differs, only that emoji is drawn wrong and the rest of the row is kept in place, which a setting for each terminal would improve on by little.
