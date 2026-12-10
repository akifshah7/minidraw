# Changelog

What changed, newest first. [FEATURES.md](FEATURES.md) has the whole plan.

## 1.0.0

10 December 2026. The first version with a number: everything below is
in it.

### The open items, each kept or left

FEATURES.md had 83 open items: 6 that this version found, and 77 from
before. The 77 were gone through one by one, and each is now kept, as
something still to be done, or left, with the reason.

#### Changed

- None of the 77 turned out to be done, so none is ticked. About three
  dozen can be tried, and were, on this build, with scripts of keys,
  files of commands and descriptions: what each says the program does
  now is what it does. The others are things it has no key, option or
  word for.
- 41 are kept, which with the 6 makes 47 open items. They are what a
  drawing still cannot have or lose: SVG, a label on a line, line
  styles, a line with more corners, front and back, one shape of a
  group, a mark for what is locked, the rest of the grid, autosave, a
  file changed by something else, more of the `:` line and of `:find`,
  wide characters in a name, the rest of the mouse (a drag that
  scrolls, a click that adds, drawing by dragging, the end of a line,
  the wheel), the layout and the arrows of a description, a help
  screen, a canvas that grows, and the tests.
- 36 are left. They are in a new last section of FEATURES.md, "Looked
  at and left", under the part of the plan they came from, each with
  what it was and why it is left, next to the two that were there
  already. The reasons are of four kinds: there is a way already, in a
  key or two (a style for new boxes, moving a guide, a text that
  belongs to its box, completion of file names); the terminal does not
  say (a button let go outside the window, how emoji are measured,
  text from right to left); it is so on purpose (a box that only an
  arrow names, the title row); or a drawing that is plain text has no
  place for it (colour, an undo history that outlasts the editor).
- Three of the kept items say more than they did. The tests of random
  clicks and drags are not the only ones with one seed: nine more
  have. A drawing keeps the canvas it was begun with, and `-canvas`
  is refused for one that is there, so its size is changed only by
  hand in its file. And `:find 日本` asks `Find what?`, since the wide
  characters are left out as they are typed.
#### Checked

- All the tests once more, on the code as it is released, after the
  last change to it: `gofmt -l` and `go vet ./...` say nothing,
  `go test ./...` passes in 1 min 31 s, `go test -race ./...` in
  8 min 50 s, of which the editor's tests are 8 min 32 s of the ten
  they may take, and the tests of random cases with each of the 15
  seeds of the list in 8 min 6 s. Nothing failed in this run or in the
  one before it, so nothing had to be fixed.

### The number, the help and the README

#### Added

- `minidraw -version` prints `minidraw 1.0.0` on the standard output
  and exits with status 0. It needs no terminal and opens nothing: with
  a file named after it, or with any other option, it is refused as the
  other options are that do not go together, with exit status 2.
- `minidraw -h` begins with the same line, `minidraw 1.0.0, a diagram
  editor for the terminal`, has `minidraw -version` among its usage
  lines, and says how a click and a drag of the mouse are written in a
  `-play` script, which it left out.
- The number is the constant `version` in `cmd/minidraw/main.go`, and
  is in no other place in the code. It is not the number in the first
  line of a drawing's file, which is that of the format and is still 1,
  2 or 3. `TestVersion` checks what is printed and what is refused.

#### Changed

- README: it says which version it is about and how to ask the program;
  `-version` and `-h` are among the commands at the top; `Ctrl+Q` is
  named as a key that quits, which it is; the tests are
  timed as they run now. It no longer says that the boxes of a
  description are put in rows and that where they go is not worked out,
  which has not been so since the layout by layers, and it says how
  long a large description takes to open.
- FEATURES.md: `-version` is ticked, and the plan says that what is
  checked is version 1.0.0. What this version found and left
  open is listed where it belongs: the build in what `-version` prints,
  presses taken together that go past a cell one press would have
  stopped at, a measurement of a key held down that can be run again,
  and how little room the editor's tests have left under the race
  detector. What was found and decided against has a section of its
  own at the end, with the reasons: a turn that waits for the one place
  being worked out, and every processor at work under a key held down.
- DESIGN.md says where the number is kept.

#### Checked

- `go vet ./...` says nothing. `go test ./...` passes in 1 min 24 s and
  `go test -race ./...` in 8 min 45 s, of which the editor's tests are
  8 min 27 s, on a machine with four processors. Nothing failed, so
  nothing was fixed.
- The tests of random cases pass with every seed of the list, 15 seeds,
  in 8 min 23 s (the command is in the README).
- The examples in the README that show what the program prints for a
  description, the drawing and the ASCII export of `shop.txt` and the
  two messages about a description that is wrong, were made again with
  this build and are what it prints.

### Moving a box that has dozens of arrows on it

A message bus with forty arrows, in a drawing of two hundred boxes, took
half a second and more for every step of a move, since all forty are
routed again each time, and a key held down for two seconds went on
moving the box for most of a minute after it was let go. It now keeps up
with a key held down, a cell at a time, on a machine with four
processors, and stops when the key is let go.

#### Changed

- A drag that eight lines or more follow keeps what a step to each place
  came to, so the box is back in a place it has been in at once. What a
  step leaves depends only on where it ends, which is what makes that
  the same drawing.
- The places the arrow keys are likely to take the box to next are
  worked out before the key comes, on copies of the drawing, by a hand
  for every processor (`Drag.Ahead`): the same step again, one to
  either side, the step back, and up to eight steps on the same way,
  which come first once the key is held. A place worked out ahead is
  worked out by the code that makes any step.
- A key is not kept waiting for a place that is not known yet
  (`Editor.stepBy`). The box goes as far as is known, the rest is owed,
  and the editor catches up when a hand says it has done
  (`Editor.Behind`, `CatchUp`, `Session.Progress`, which `app.Run`
  waits on along with the keys). When keys come faster than places can
  be worked out, the box is shown in fewer places, several cells apart,
  and is never further behind than the one place being worked out.
- Arrow keys that pile up are a step each where the steps are known,
  and of the cells the mouse was dragged through while the editor was
  busy only the last is looked at (`Editor.HandleKeys`).
- The search for a route is first made back from the far end for a
  while, which tells the search from the near end what it costs at the
  least to get past the lines there (`searchBack`), and a crossing is
  worked out when the search first comes to it. Together with less
  work in counting what a route costs, a step with forty arrows takes
  30 to 150 ms on one processor where it took 60 to 280.
- Picking up a box in a drawing with three hundred lines takes 35 ms
  where it took 350: which lines run along which is worked out from the
  parts of each line once, not for every pair anew.

#### Measured

With forty arrows on the box, in the most crowded part of the drawing:

- Four processors, a key repeating thirty times a second: every cell
  shown, 15 ms after its press at the median and 28 at the most; the
  box stops 10 to 16 ms after the last press. Turned round: 10 ms. Keys
  tapped 80 ms apart with turns: 10 ms at the median, 39 at the most.
- Four processors, forty and fifty presses a second: three to four
  cells of five shown, up to six apart, 70 to 150 ms behind at the
  median and under 300 at the most; the box stops 110 to 160 ms after
  the last press.
- Two processors, thirty a second: two cells of three shown, 150 ms
  behind, stopping 150 ms after. One processor: two of five, 200 ms
  behind, stopping 275 ms after.

#### Unchanged

- The routes. `TestSearchFindsWhatThePlainOneDoes` checks the search
  against the one it began as, `TestAStepWorkedOutAheadIsTheStepMoveMakes`
  a drag with places worked out ahead against one without, and
  `TestAKeyHeldDownIsCaughtUpWith` an editor that is behind against one
  given its keys one by one.

#### Known limits

- Nothing is kept or worked out ahead on the grid, for a box that is
  resized, or for a drag by the mouse. There a step with forty arrows
  still takes its tenth of a second when it is asked for. Mouse reports
  that pile up meanwhile are one step.
- A machine with one or two processors, or a keyboard that repeats
  faster than about thirty-five times a second, does not get every cell
  of the way shown under a key held down.
- Several presses taken as one step go as far as they can, as a jump
  does: where a step in between would have been refused, the box does
  not stop there if the whole way is free.
- While a key is held down, every processor is at work.

### Large descriptions open in under a second

A description of two hundred boxes with three hundred arrows took six
seconds and more to open, nearly all of it in routing the arrows. It
opens in two thirds of a second, as the same drawing: every arrow is
where it was.

#### Changed

- The search for a route (`search.go`) goes on from the place that
  could still be on the cheapest way, counting the cells and the
  corners it would take from there to the far end with nothing in the
  way, and no longer from the cheapest place reached so far. With a
  clear way it goes on from a few places in a hundred.
- In a crowded drawing that count says little, so the search is first
  made back from the far end for a while (`searchBack`), which says
  what it costs at the least to get past the lines there. The two
  together go on from less than half the places the one did.
- What a step and a corner cost at a crossing is worked out once, when
  the search first comes to it, the places a search has reached are
  kept in trays by what they cost in place of a heap, and what a search
  works on is kept for the next one. A search in a crowded drawing
  takes about a sixth of the time it did.
- `Connect` routes the pairs of sides it tries for an arrow at the same
  time where the machine has more than one processor, and takes the
  pair it would have taken had it tried them in turn.
- On a machine with four processors two hundred boxes with three
  hundred arrows open in 0.6 to 0.7 seconds where they took 6 to 17,
  and a hundred boxes with a hundred and twenty arrows in 0.13 where
  they took 1.2 to 1.8. On one processor the first take 1.0 second.

#### Unchanged

- The routes. Of the ways that cost the same, the one taken is said by
  a rule that does not depend on the order a search goes in, and it is
  the one the search took before. The search as it was is kept in the
  tests, and `TestSearchFindsWhatThePlainOneDoes` checks the new one
  against it on thousands of lines, route for route.
  `TestConnectIsTheSameOnOneProcessor` checks that routing the pairs at
  the same time gives the drawing that routing them in turn gives.
- `BenchmarkDrawingOfALargeDescription` in `internal/lang` measures the
  opening of such a description: `go test -bench Drawing ./internal/lang`.

### The `:` commands from the shell: `-run`

#### Added

- `minidraw -run COMMANDS FILE` carries out the commands of the command
  line on a drawing, or on a diagram written as text, with no screen:
  COMMANDS is a text file with one command to a line, `w`, `w NAME`,
  `q`, `q!`, `wq`, `export [txt|ascii] NAME` or `find TEXT`, with the
  colon or without it. Lines with nothing on them and lines that begin
  with `#` are passed over, and `-run -` reads the commands from the
  standard input.
- Each command prints what the status line would say after it. The
  first that cannot be carried out ends the run with exit status 1, the
  name of the file of commands, the number of the line and the reason:
  `minidraw: pictures.txt: line 3: Not found: no label or text has
  "cache" in it`. `q`, `q!` and `wq` end it where they stand.
- A command that would ask something is not carried out, since nobody
  is there to answer: `w` in a drawing that has no file, `export` with
  no name, and any command that would write over a file that is there.
  `-overwrite` lets the commands of a run write over files. The
  drawing's own file is never exported over.
- FILE has to be there: `-run` does not begin a new drawing.
- `Editor.Command` runs one command with nobody at the keys and says
  whether it was carried out, and `app.Commands` runs a script of them.
- `minidraw -h` lists `-run` and `-overwrite` and says what a file of
  commands holds.
- Tests: `commands_test.go` in `internal/app`, the commands with nobody
  at the keys in `command_test.go`, and `-run` with real files, from a
  file and from the standard input, in the tests of the program.

#### Changed

- Nothing on screen. Inside the editor, the messages that say a command
  was not carried out (`Not saved`, `Not exported`, `Not found`, `Not a
  command`, `Nothing to export`) are marked as such where they are set
  (`refuse`), so that a run of commands stops at them without reading
  their wording.

### A command line, with `:w`, `:w NAME`, `:q`, `:q!`, `:wq`, `:export [txt|ascii] NAME` and `:find TEXT`

#### Added

- `:` opens a command line in the status line, as in vim: ` COMMAND │
  Enter run  Esc cancel │ :`. What is typed after it is run by `Enter`.
  `Esc` or `Ctrl+C` leaves it with nothing done, and so do `Enter` with
  nothing typed and `Backspace` when there is nothing left to take out.
  The caret moves in it as in a file name.
- `:w` saves, exactly as `w` does: to the drawing's file, asking for a
  name if it has none and before writing over a file the drawing did not
  come from.
- `:w NAME` saves under that name, exactly as `W` does with the name
  typed: a file of that name that is there already, and is not the one
  this drawing came from, is asked about first, and the file is the
  drawing's file from then on. The name is everything after the `w`.
- `:q` quits, exactly as `q` does: at once when everything is saved, and
  with `Unsaved changes. Quit anyway?` when there are changes that are
  not, where `y` quits, `w` saves first and any other key stays.
- `:wq` saves and then quits. If the save does not go through, the
  editor stays open with the drawing and its changes: the status line
  says `Not saved` and why when the file could not be written, and `Esc`
  at the name of a drawing that has none, or anything but `y` at the
  question about writing over a file, is neither a save nor a quit.
- `:q!` quits without asking. Changes that are not saved are lost, and
  the file is as it was last saved.
- `:export NAME` writes the picture that `E`, `t` and the name write:
  the drawing as text the way it looks on the canvas, or the selection
  if there is one. A file that is there already is asked about unless
  this drawing was exported to it before, the drawing's own file is
  refused, and a drawing with nothing in it has nothing to export.
  `:export` with no name asks for one, as `E` and `t` do.
- `:export ascii NAME` writes the picture that `E`, `a` and the name
  write, in ASCII, and `:export txt NAME` is `:export NAME`. The kind is
  the first word, as after `-export` in the shell, in small letters or
  capitals, and the name is all that follows it; `:export ascii` with no
  name asks for one.
- `:find TEXT` puts the cursor on the first shape that has the text in
  its label, or in its text if it is one, and brings the shape into
  view. The first is the one highest up and, in one row, the one
  furthest left. Capitals and small letters are the same and a line
  break in a label counts as a space. With several the status line says
  how many there are, `Found "gateway": the first of 3, from the top`,
  and with none it says so and the cursor stays. Nothing is selected or
  changed.
- Those are the commands so far. Anything else (`:x`, `:wq NAME`,
  `:e NAME`) is named in the status line and does nothing.
- Tests: `command_test.go` and `find_test.go` in `internal/editor`,
  every command in a script of keys with a file on disk, one of them a
  file in a folder that is not there, and every command but `:export
  ascii` typed on a real pseudo-terminal.

#### Fixed

- `:w` and `Enter` typed out of habit looked as if nothing had happened.
  The colon was passed over and `w` did save, but the `Enter` was taken
  as a key of its own: with the cursor on a box or a text it began the
  typing of the label or the text, and anywhere else the status line
  said `Nothing to edit here` where it had just said `Saved …`. The
  `Enter` now belongs to the command, and the message stays.

### A round of reports from use

Eight things that went wrong while drawing real diagrams, each tried
here before anything was changed. Two were faults and are fixed; the
rest changed nothing in the program.

#### Fixed

- A line through a box that was put right against the box the line
  leaves: see "Lines of boxes that are put against each other" below.
- A screen left with parts missing after the window changed size and
  came back: see "The screen after the window changes size" below. The
  report was of old status text left on the right after the window was
  snapped to half the screen, which did not happen here; this is the
  fault of that kind that did.

#### Added

- Tests for both: `leave_test.go` in `internal/diagram`, with boxes put
  against each other at random, a drag by mouse and by keys in the
  editor's tests, a painter that is told to forget, a window that is
  another size for a moment in the tests of `internal/app`, and the
  same on a real pseudo-terminal.

#### Looked into and left as it is

- A label that stayed behind when its shape was moved, and rounded
  corners left in an ASCII export: both were texts typed or pasted with
  `t` and not part of a box. A text does not belong to the box it lies
  on, and an export changes what minidraw drew and keeps what was
  typed.
- A saved drawing that would not open, and a label drawn over the
  bottom border of its box: the first came from an old build in another
  folder, and the second very likely did. With this build a group may
  be listed before its shapes, a save is read back before it is
  written, and a label is cut with `…`.
- An arrow gone after a group was dragged and the drag undone, and the
  mouse still reported to the shell after `q`: neither happened here,
  in some tens of thousands of generated runs of the first and on every
  way out that was tried of the second. Both are in FEATURES.md as
  open, with what to note down if they are seen again.

### The screen after the window changes size

#### Fixed

- A window that changed size twice in quick succession and was back at
  the size it had, as it can be while it is snapped or tiled, was not
  painted again: the editor saw the size it had painted for and wrote
  nothing, and what the terminal had cut off in between stayed missing,
  the right half of the status line for one, until something else was
  drawn there. The whole screen is now painted again every time the
  terminal reports a change of size, whatever the size is.

### Lines of boxes that are put against each other

#### Fixed

- A box moved right against another, with no row or column between the
  two, sent a line straight through the other box if that box came to
  lie on the cell where the line left its own. Such a line has to leave
  through the cell next to its end, and with a box on that cell there
  was no way round to find, whatever room there was on the other sides:

      before                         now

            ┌───────────┐                  ┌───────────┐
            │  gateway  │                  │  gateway  │
            └─────┬─────┘                  └┬──────────┘
              ┌───┴─────┐                   │┌─────────┐
              │  cache  │        ┌──────────┘│  cache  │
              └───┬─────┘        │           └─────────┘
       ┌──────────┘              │
       ▼                         ▼

  The end of the line now gives way: it goes along its side to the
  nearest cell that the line can leave through, and to another side if
  the other box lies along the whole of its own. It is the same whichever
  of the two boxes is moved or resized. During the move the end is back
  on its cell as soon as the box is out of its way; once the move is
  finished it stays where it was put, and `r` slides it along its side.
  A box that leaves the line no cell at all still has it pass behind,
  and the status line still says so.

### Diagrams written as text: layout

The boxes of a description are placed by its arrows: in layers from the
top of the drawing down, each box below the boxes that point at it.

    box web "Web shop"
    box api "API\nserver"
    box db
    box order-service

    web -> api
    api -> db
    api -> order-service
    order-service -> web

opens as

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

#### Added

- Layers. A box that no arrow points at is in the first layer, at the
  top of the drawing. Any other box is in the layer right under the
  lowest of the boxes that point at it. So every arrow points down,
  however many layers it passes, and no box is further down than its
  arrows put it.
- Arrows that go round in a circle cannot all point down. The one that
  points up is the arrow that closes the circle, which is the one of
  them written last, and it puts no box under another: with `a -> b`,
  `b -> c` and `c -> a` in that order, `a` is at the top and the third
  arrow goes back up to it. `a -> b` and `b -> a` are the smallest
  circle. So the order of the arrows says which box of a circle is at
  the top.
- The boxes of a layer are a row, from left to right in the order they
  are written in, four columns apart. The layers are four rows apart.
- Every layer has its middle where the widest layer has, so a box with
  one box under it is right above it, joined by a straight line, and a
  box with three under it is above the second of them.
- A box with no arrow at all is in the first layer.

#### Changed

- The boxes of a description are no longer put down in the order of the
  file, in rows as wide as a screen. A description with no arrows is
  one layer now, so one row of boxes, where it was several rows of 80
  columns.
- A row of boxes is as long as its layer and can be wider than the
  screen, up to the 400 columns of the canvas. It is folded only there:
  a layer too wide for the canvas, of some twenty boxes or more, goes
  on in a second row under its first. Folded at 80 columns, half of a
  layer would lie under the other half and read as the next layer.
- The canvas of a drawing made from a description is as high as its
  layers need. Boxes in a row, each pointing at the next, take a layer
  each, seven rows for a box of one line: there is room for some 1400
  of them, and the box after that is refused with its line.
- The arrows are drawn as before, between the boxes where the layers
  put them: straight down from a box to one right under it, and with as
  few corners as will do otherwise.

### Diagrams written as text: arrows

`web -> order-service` in a description draws a connector between the
two boxes. The boxes are still put in rows, in the order of the file.

#### Added

- An arrow in a description: the names of two boxes with `->` between
  them, on a line of its own.

      box web "Web shop"
      box order-service
      web -> order-service

  It is drawn as a connector from the first box to the second, with an
  arrow head on the second: a line attached to both boxes, the same as
  one drawn from box to box in the editor. It follows its boxes when
  they are moved, is selected, changed and deleted like any line, and
  is saved with the drawing.
- The `->` has a space on either side, as a name can have a `-` in it:
  `web->api` is one word, and the error says so.
- An arrow may come before the lines of its boxes or after them, and
  can be the first line of the file.
- Both names of an arrow are boxes of the file. A name that no box has
  is an error on the line of the arrow, `there is no box "mail": a box
  that an arrow names has a line of its own, box mail`, so a name typed
  wrong is found and does not become a box.
- An arrow is between two different boxes, once: `a -> a` and the same
  arrow a second time are errors. `a -> b` and `b -> a` are two arrows,
  and two lines.
- Where an arrow is drawn is worked out as for a connector in the
  editor. Two boxes side by side, or one above the other, are joined
  straight across. Others are joined with as few corners as will do,
  round the boxes in the way and clear of the other lines: with one
  corner where the way is clear, and out through the top or the bottom
  of a box and round where another box is in between.
- Each arrow has a cell of its own on the border of a box where there
  is one left on a side that will do. A second arrow on the one cell at
  the left or right of a box three rows high goes out through the top
  or the bottom instead.
- The arrows that can be straight lines are given their places first,
  whatever the order they are written in, and the others follow in the
  order of the file: of two that want the same way, the one written
  first has it.
- The arrows move no box: the boxes are where they would be without
  them.
- `minidraw -export txt|ascii` draws the arrows of a description like
  the rest of it.
- Inside the program, `Document.Connect` joins two boxes with a
  connector where its route is best, and `Document.ConnectStraight`
  does so only where that is a straight line.

#### Changed

- The rows of boxes made from a description are four rows apart, where
  they were two. Lines between two rows of boxes need the room: the row
  next to each row of boxes is where arrows that end on those boxes
  have their heads, and the two in between are for lines to run along.
  A description with no arrows has the wider rows too.
- A file that is neither a drawing nor a description is told so in
  these words now: `it begins with neither "minidraw 1" nor "box" nor
  an arrow`.
- A line of a description that is no statement is told what a statement
  is: `expected a box (box NAME) or an arrow (NAME -> NAME), found
  "line"`, where it was `expected "box", found "line"`.
- The code that gives a line end its cell on the side of a box it has
  turned to is one function now (`seat`), used for the lines that
  follow a moved box, as before, and for new connectors. What a route
  keeps apart from is found without going through all the shapes for
  every line end, which a drawing with hundreds of lines felt.

### Diagrams written as text: boxes

The first of the text language: a file with a line for each box, a name
and a label, opens as a drawing of those boxes. No arrows yet, and
nothing is worked out about where the boxes go.

#### Added

- A diagram can be written as text, a description, and opened as a
  drawing: `minidraw shop.txt`, or `o` and the name in the editor.

      # the shop
      box web  "Web shop"
      box api  "API\nserver"
      box db

  Each line is a box: the word `box`, its name, and its label between
  double quotes. A box with no label shows its name.
- A name is made of letters, digits, `_` and `-` and begins with a
  letter or `_`: `api`, `order-service`, `auth-gw`. No two boxes have
  the same. Nothing refers to a name yet.
- A line is broken into its words at spaces and tabs and nowhere else,
  which is what leaves `-` free to be part of a name. The arrows to
  come will be written with spaces around them, `web -> order-service`.
- A label is written as in the file of a drawing: `\n` is a line break,
  `\"` and `\\` a quote and a backslash, and the rest is as it is typed,
  in UTF-8, wide characters and emoji included.
- Everything from a `#` to the end of its line is a comment, unless the
  `#` is in a label. Blank lines, spaces and tabs between words, Windows
  line ends and a byte order mark make no difference.
- The boxes are put in rows, from left to right in the order they are
  written in, four columns apart, starting at `2,1`. A row is full when
  the next box would reach past column 77, and the next begins two rows
  under the tallest box of the last. A box is as large as its label
  with a cell to spare either side. A box is at most 76 columns wide: a
  label with a longer line is broken into rows by its box, which is as
  high as that takes.
- The drawing has the canvas of a new drawing, 400 by 200, and more rows
  if the boxes need them, up to 10000.
- What opens is a new drawing, in no file: the status line says `New
  drawing from shop.txt: 3 shapes` and shows no name. minidraw never
  writes to the description. `w` asks for a name, and asks before it
  writes over a file that is there, the description included.
- Such a drawing has no changes to lose until something in it is
  changed, so `q` and `o` ask nothing until then.
- Opening a description from inside the editor is a step for `u` and
  `U`, like the opening of a drawing: `u` goes back to the drawing that
  was open, in its file.
- `minidraw -export txt|ascii FILE [OUT]` takes a description for FILE
  and writes the picture of its boxes, with no editor in between.
- A description that cannot be read is refused with the line and what
  was expected there, in the shell or in the status line, and nothing
  is opened: `line 5: there is a box "web" on line 2 already`, `line 3:
  expected "box", found "web"`, `line 1: "api.server" cannot be the
  name of a box: a name is made of letters, digits, _ and - and begins
  with a letter or _`. So are a label without its quotes or with no
  closing quote, anything after the label, a file with nothing but
  comments, and a box there is no room for on the highest canvas.
- minidraw tells a drawing from a description by its first word: a file
  that begins with `minidraw` is a drawing, and any other file is read
  as a description. No part of the file of a drawing is a description,
  so a drawing that has lost its first lines is refused and does not
  open as a new drawing of some of its boxes.

#### Changed

- A file that is neither is said to be neither: `line 1: not a minidraw
  drawing or a description of one: it begins with neither "minidraw 1"
  nor "box"`, where it was `not a minidraw drawing: its first line is
  not "minidraw 1"`. A file whose first word begins with `minidraw` is
  still told what is wrong with it as a drawing.
- `-canvas` with a description is refused, as with a drawing, in words
  of its own: the canvas is that of the drawing made from it.
- Inside the program, reading a file (`Files.Read`, `file.Disk.Read`)
  also says whether the drawing was made from a description, and
  `file.Decode` is where a file is told to be one or the other. The
  random keys of `TestRandomKeys` open a description among their files.

### Mouse: a click selects, a drag moves or resizes

The first of the mouse: a click on a shape selects it, dragging it moves
it, and dragging a box by a corner resizes it.

#### Added

- Pressing the left button on a corner of a box and moving the mouse
  resizes the box, as `r` and the arrow keys do. The status line reads
  RESIZE and shows the size, the corner goes with the mouse and the
  opposite corner stays, lines attached to the box follow, and letting
  the button go finishes the resize as `Enter` does, as one step for
  `u`. `Esc` while the button is down puts everything back, an arrow
  key moves the corner on and `Tab` goes to the next one.
- The corners are the four corner cells of a box that is selected, or
  that the button going down selects. Every other cell of the box moves
  it, as before. With several boxes selected the same corner of each
  goes by as much. A selection with a group in it is resized as one, by
  a corner of a box that is also a corner of the area the selection
  takes up; a drag by another corner of its boxes moves it.
- The corner stops where `r` stops it: the box stays at least 2 by 2
  and on the canvas, so the mouse going past the opposite corner does
  not turn the box over. The status line says so, and says when the
  label no longer fits. With the grid on, the corner lands on the grid
  line or guide nearest to the mouse, and from half way between two on
  the one further right or down.
- Pressing the left button on a shape and moving the mouse moves the
  shape, as `m` and the arrow keys do. The status line reads MOVE and
  shows how far it has gone, lines attached to it follow, and letting
  the button go finishes the move as `Enter` does: line ends that have
  come to lie on a box are attached, and the move is one step for `u`.
  `Esc` while the button is down puts everything back.
- What is dragged is what is selected. The button going down on a shape
  that is not selected selects it, so it can be dragged at once. On a
  shape that is selected it changes nothing, so several selected shapes
  are dragged by any one of them, and a shape under another, reached by
  a second click, is dragged and not the one on top. If the mouse does
  not leave the cell, it is a click, and picks when the button is let
  go.
- The shape goes as far as the mouse is from where the button went down,
  whatever the terminal reports on the way: cells left out when the
  mouse is fast, or the same cell twice. It stops at the edge of the
  canvas, or where a line attached to a box needs its cell beside it,
  the status line says so, and it comes away when the mouse comes back.
  A drag there and back is no change.
- With the grid on, what is dragged lands where the arrow keys would
  take it, on the grid line or guide nearest to the mouse, and from half
  way between two on the one further right or down. With the mouse back
  in the column or row it set out from, the shape is back in its own.
- A drag does not scroll. The cursor is under the mouse, or on the
  nearest cell of the canvas when the mouse is on the status line, the
  rulers or beyond the canvas.
- A key pressed during a drag takes over from the mouse: `Esc` and
  `Enter` end the move, an arrow key moves the shapes on, and the mouse
  is passed over until its button goes down again.
- In a key script a drag is written as the terminal reports it:
  `<Press 12,5><Drag 13,5><Drag 14,6><Release 14,6>`.

- A click with the left mouse button on a shape selects it, the same as
  `s` with the cursor there. The cursor goes to the cell that was
  clicked. Where shapes are on top of each other the one that shows is
  picked, and a second click in the same place steps to the next one
  underneath, with the same words in the status line: `Box "api": 1 of 2
  here, s again for the next`. `s` goes on from a click and a click from
  `s`. A group is picked whole, and a locked shape is not picked: the
  status line says that it is locked.
- A click on empty canvas moves the cursor there and leaves the
  selection as it is, so the next shape can be begun where the mouse is.
- A click does not scroll. The shape stays under the mouse also where
  the click is in the first or last columns or rows of the window, where
  moving the cursor there with the keys would have had the view go along.
  From such a cell the view follows the cursor a cell at a time, and
  once the cursor has four columns or two rows in sight on that side
  again, it follows as it always does.
- Undo and redo put the view back exactly as it was also where a click
  had left the cursor at the edge of it.
- In a key script a click is `<Click 12,5>`: column 12, row 5 of the
  screen, counted from `0,0` in the top left corner, so
  `minidraw -play` and the tests can click. It is sent as a terminal
  reports a click, the button down and the button let go, and decoded
  like any other input.
- Nothing else the mouse does has a meaning yet, and none of it changes
  anything, the message in the status line included: the button going
  down outside NORMAL mode, on the status line or the rulers, or with
  Ctrl, Alt or Shift held, a drag that begins on no shape, the other
  buttons, the wheel. A terminal that reports the mouse in the older
  form only is understood as well.

#### Changed

- While minidraw runs, the terminal reports the mouse to it, its
  buttons and where it goes while one is held, instead of selecting text
  by itself; in most terminals holding Shift still selects. Reporting is
  turned off again on quit, on a kill signal and on a crash, with the
  rest of what the terminal is given back with.
- `Esc` in a move or a resize with the keys, begun where a click had put
  the cursor at the edge of the view, puts the view back as it was along
  with the cursor.
- The terminal emulator of the tests knows the three requests for mouse
  reports (`Mouse`, `MouseDrag`, `MouseSGR`) and no longer lists them as
  unknown.
- A drag that begins on the corner cell of a box resizes it. Before
  corners were taken hold of, it moved the box like a drag from any
  other cell of it.

#### Fixed

- `TestFilesOnARealTerminal` failed in most runs, with nothing wrong in
  the program. Its last step opens a file that is cut short and looks
  for `line 4: not written out in full` on a screen of 80 columns. The
  message begins with the name of the file, in a folder that has
  another name every run, and with a name of the usual length the
  terminal broke the line between `line 4` and the colon. The test now
  looks for the message, the name of the file included, without its
  spaces and line breaks, so it does not matter where the line is
  broken.

### Tests of random cases on a list of seeds

The tests that make up their own cases are run on the same seeds every
time, and make the cases they are about instead of waiting for them.

#### Added

- `internal/seeds/seeds.txt` is the list of the seeds that the tests of
  random cases have been run with: random tidying, random keys with
  groups, with tidying and with the grid, landing on the grid, and a
  step taken back. `MINIDRAW_SEED=list go test ...` runs each of them
  with every seed in it, each seed as a test of its own, which takes
  some minutes and wants `-timeout 30m`. `MINIDRAW_SEED=N` runs them
  with one seed, and without it each runs with the seed it always has.
  A seed that is tried goes into the list.

#### Changed

- The test of random keys with groups makes a group inside a group at
  the start of every round, and again later when none is left. It used
  to wait for random keys to select two things and group them, which
  they did in a few rounds of forty, so with some seeds it saw too few
  groups, or none inside another, and failed for that.
- The tests of random keys with tidying and with the grid make a group
  of two things the same way, so that there are groups to tidy and to
  resize as one with every seed. The one with tidying also draws its
  boxes in different sizes and picks, half the time, the way of tidying
  that has changed the fewest drawings so far; with one seed, making
  shapes the same height had changed too few.
- A `MINIDRAW_SEED` that is neither a number nor `list` fails the test
  and says so. It used to be passed over, and the test ran with its own
  seed as if nothing had been asked.

#### Fixed

- With the grid on, a group that is nothing but lines held by a box
  outside it was moved by the area the lines take up, their ends on the
  box included, so the free ends, which are all that moves, stopped
  beside the grid lines. They go to the grid line now. The tests with the grid found it once
  they made their own groups.
- A step on the grid that would have taken such a free end into the box
  holding its line was made, with the end pushed back out and left off
  the grid. It is not made now, and the status line says there is no
  room.

### Grid, guides and rulers

A grid that shapes land on, guides to bring them up to, and rulers to see
where they are.

#### Added

- `#` waits for a key that says what to do about the grid, and the status
  line lists the keys and says what the grid is. Any key that is not one
  of them leaves everything as it is.
- `#` `g` turns the grid on or off. It has a line on every 4th column and
  every 2nd row, and `#` `s` sets another spacing: type columns x rows,
  such as `8x4`, or one number for both, each from 1 to 1000. Its points
  show as dots where the canvas is empty.
- With the grid on, what is drawn, moved and resized lands on it. `b`
  starts on the grid point nearest the cursor, and the arrow keys take
  the other corner from one grid line to the next. `l` does the same,
  except that a line begun on a box or beside one starts there and is
  attached as before. In `m` the selection goes until its left edge, or
  its top, is on the next line; of a group that is only lines held by
  boxes outside it, the free ends are what goes there. In `r` the corner goes to the next line:
  the corner of the box the cursor is on, of the area a group takes up,
  or the end or corner of a line. With Shift a key goes as far as a jump
  and on to a line.
- `#` `c` puts a guide on the column the cursor is on and `#` `r` on its
  row; the same key there takes it away. A guide is a dotted line behind
  the shapes. Corners and line ends stop at it as at a grid line, and a
  selection that is moved stops when either of its edges is on it.
- `#` `u` shows rulers: the columns along the top, every tenth with its
  number and every fifth with a tick, and the number of each row down the
  left. Guides are marked on them, and the column and row of the cursor
  are picked out.
- The spacing, whether the grid is on, the rulers and the guides are
  saved with the drawing, on lines of their own after the canvas, and are
  there when it is opened. A drawing that has any of them is format 3
  (`minidraw 3` on its first line).
- Each of these is a change like any other: `u` takes back a guide that
  was put down or taken away, the grid turned on or off, a new spacing
  and the rulers, `U` makes it again, and the status line names it, as in
  `Undid add guide: U redoes it`. They count as changes that have not
  been saved.
- A step on the grid that cannot go all the way to the next line, because
  a shape would leave the canvas, a box would be smaller than 2 by 2, a
  line would have no room or its free end would be pushed back out of
  the box that holds it, is not taken at all, and the status line says
  so. Where there is no line left that way, it says that.

#### Changed

- A drawing whose grid is off and 4x2, with no rulers and no guides, is
  written as format 1 or 2, byte for byte as before.
- The fullest reminder of the keys in NORMAL mode lists `# grid` and
  needs 159 columns; the ones before it are unchanged.
- A file with a line that is none of the kinds there are is refused with
  a message that lists `grid`, `ruler` and `guide` among them.

### Tidy layout

Several shapes are put in line, spread evenly or made one size with two
keys.

#### Added

- `T` with two or more shapes selected waits for a key that says how to
  tidy them, and the status line lists the keys. Any key that is not one
  of them leaves the selection as it is.
- `l`, `r`, `t` and `b` put the left, right, top or bottom edges in line
  with the edge that is furthest out. `c` puts the centres in one column
  and `m` in one row: the middle of the area the shapes take up together.
- `a` spreads the shapes evenly across and `d` down. The first and the
  last stay where they are and the others are put between them with the
  same gap from each to the next. Gaps that cannot be the same differ by
  one cell. It takes three shapes or more.
- `w`, `h` and `s` make boxes and groups as wide as the widest of them,
  as tall as the tallest, or both. Each grows from its top left corner.
  Texts and lines have no size to set and are left as they are.
- A group is one shape for all of these: it is put in line by the area
  that all of it takes up, it moves whole, and it is resized as `r`
  resizes a group.
- What is locked cannot be selected, so it is not tidied: it stays where
  it is, and the others are put in line with each other, not with it.
- Lines attached to boxes are not tidied; they follow their boxes, as
  they do when a box is moved or resized. A line that ran straight from
  one box to another is straight afterwards too, where the two sides
  still face each other and have a row or a column in common: its ends
  slide along their sides. A line that had a bend keeps its ends where
  they were.
- Each way of tidying is one change, however many shapes it moves: `u`
  takes it back by itself and `U` makes it again, and the status line
  names it, as in `Undid align top: U redoes it`. Tidying that finds
  nothing to do is no change.
- A shape that cannot go all the way, because it would leave the canvas
  or a line attached to it would have no cell left to leave it through,
  goes as far as it can, and the status line says how many did.

#### Changed

- A line that is in a group stays attached to a box outside the group
  when the group is moved or resized. It used to come off that box. If
  its other end is free, that end goes with the group and the line is
  routed again; if both its ends are on boxes outside the group, it
  stays as it is. A line that is in no group and is moved by itself
  still comes off its boxes, which is how a line is taken off a box.
- A group that is nothing but lines between boxes outside it has nothing
  to move, and `m` says so instead of saying the canvas has no room.
- The fullest reminder of the keys with something selected lists
  `T tidy` and needs 196 columns; the ones before it are unchanged.

### Groups and locks

Shapes can be grouped, so that several are picked and changed as one, and
locked, so that they are not picked at all.

#### Added

- `g` groups the selection. From then on `s` on any shape of the group
  selects all of it, `a` adds or takes out all of it, an area takes all of
  it or none, and the commands that take the shape under the cursor take
  its group. Grouping changes nothing that shows.
- A group is moved, deleted, cut, copied, pasted and duplicated as one,
  and the style and arrow head keys go to every box and line in it. The
  copies of a group are a group of their own. A line from a box in the
  group to a box outside it stays attached at both ends and follows.
- Groups go inside groups: a group selected with other shapes or groups
  and grouped again is in the new group, and `s` picks the outermost one.
- `G` ungroups one level: the outermost group goes, what was in it stays
  selected, and the groups that were inside it are still groups, which
  `G` again takes apart.
- `r` resizes a group as one. The arrow keys move a corner of the area
  the group takes up, outlined in dots, and every shape keeps its place
  in that area in proportion: boxes change size and move, texts move,
  lines are routed again from where they ran. `Tab` takes the next
  corner, `Esc` puts everything back. It stops where a box would be
  smaller than 2 by 2, a line would have no length, or a shape would
  leave the canvas.
- `k` locks the selection, or the shape under the cursor. A locked shape
  cannot be selected, and so not moved, resized, restyled, copied, cut or
  deleted, and `e` does not edit it; the status line says `Box "db" is
  locked: K unlocks it`. `K` with the cursor on it unlocks it and selects
  it. A group is locked and unlocked as a whole.
- Groups and locks are saved and opened with the drawing. A group is one
  line of the file, `group 7 of 1 2 4`, and a locked shape has `locked`
  at the end of its line. A file that names a shape that is not there, has
  a shape in two groups, a group of one or a group inside itself is
  refused with the line and the reason.
- Grouping, ungrouping, locking and unlocking are undone and redone like
  every other change, and so is whatever is done to a group: it comes
  back as the group it was, with the lines in it and out of it attached
  as they were.

#### Changed

- A drawing with a group or a lock is saved as format 2 (`minidraw 2` on
  its first line), which an older minidraw refuses as written by a newer
  one. A drawing with neither is saved as format 1, byte for byte as
  before.
- The fullest reminder of the keys with something selected lists
  `g group  G ungroup  k lock`, and the fullest one in NORMAL mode lists
  `K unlock` and needs 151 columns; the ones before them are unchanged.
- An area that takes nothing because what is inside is locked or part of
  a group says so.

### Undo and redo

Every change to the drawing can be taken back and made again.

#### Added

- `u` or `Ctrl+Z` undoes the last change and `U`, `Ctrl+Y` or `Ctrl+R`
  redoes it, back to the drawing the editor started with and forward to
  the last change made. That covers everything that changes the drawing:
  drawing a box, a line or a text, moving, resizing, deleting, cutting,
  pasting, duplicating, editing a label or a text, border styles, arrow
  heads, moving the end of a line on or off a box, and opening another
  drawing.
- What comes back is what was there. A deleted box comes back as the same
  box with every line that was attached to it attached again, on the same
  side and cell, so the lines follow it when it is moved. Shapes get the
  numbers they had, and a shape drawn after an undo gets the number it
  would have got anyway, so the file shows nothing of what was undone.
- Undo puts the cursor, the view and the selection back where they were
  when the change was made, and redo where they were when it was done, so
  the change is in sight wherever the cursor has gone since. The status
  line says what it was: `Undid move: U redoes it`.
- A change is one step however many keys it took: a move from `m` to
  `Enter`, a label from `e` to `Esc`. A box and the label typed into it
  are two. A move or a label given up with `Esc` or `Ctrl+C` is none, and
  neither is moving the cursor, selecting, copying, saving or exporting.
- Undo does not write to the file. Back past a save the drawing has
  changes to save again, the star shows and quitting asks; forward to what
  was saved, the star is gone.
- Opening a drawing with `o` can be undone: the drawing that was open
  comes back under its own file name with whatever was not saved in it,
  also if that was given up with `y` on the way. If its file has been
  written over in the meantime, it counts as not saved and saving it
  there asks first.
- The last 1000 changes are kept, until the editor quits.

#### Changed

- The message after a delete says how to get it back: `Deleted box "db":
  u undoes it`.
- The fullest reminder of the keys in NORMAL mode lists `u undo  U redo`
  and needs 141 columns; the one before it is unchanged at 125.

### Export to plain text

A drawing, or the shapes that are selected, can be written out as a
picture in plain text: as it looks on screen, or in ASCII.

#### Added

- `E` exports. It asks for the kind of text, `t` for the drawing as it
  looks on screen or `a` for ASCII, and then for the name of the file,
  typed in the status line like the name to save under.
- The picture is the drawing cropped to what is in it: from the first row
  with something in it to the last, starting at the first column with
  something in it, with no spaces at the ends of lines. It is the same
  picture wherever on the canvas the drawing is.
- In ASCII, lines and the sides of boxes of every style are `-` and `|`,
  corners and joins are `+`, arrow heads are `>` `<` `^` `v`, lines that
  cross without joining are `--|--`, and the mark where a label is cut is
  `~`. What was typed is the same in both pictures, and a character two
  cells wide takes two columns in both, so borders stay in line. If
  nothing but ASCII was typed, the file is ASCII and nothing else.
- With shapes selected, `E` exports those and nothing else, drawn as a
  drawing of their own: the picture is as large as they are, and a box
  exported without a line that ends on it has no join there.
- `minidraw -export txt FILE OUT` and `minidraw -export ascii FILE OUT`
  export from the command line, without a screen or a terminal. Without
  OUT, or with `-`, the picture goes to the standard output.
- A file that is not a whole drawing is not exported. minidraw prints
  what is wrong with it and on which line, exits with status 1, and writes
  nothing: what was in OUT is still there.
- An export is written like a save, to a new file that takes the place of
  the old one when it is whole. In the editor, a file that is there
  already is asked about first, unless this drawing was exported to it
  before; the drawing's own file is never exported over, there or from the
  command line. A failed export says `Not exported` and why.
- The name offered for an export is the drawing's with `.txt` at its end
  and, from the second time, the name used last, so exporting again after
  a change is `E`, `t`, `Enter`.
- An export is not a save: it leaves the drawing, its file and the star
  for unsaved changes as they were, and the selection too.

#### Changed

- The reminder of the keys in NORMAL mode lists `E export` from 97
  columns. The fullest reminder, with `p paste` and the note about Shift,
  now needs 125 columns where it needed 115.

### Characters of two cells and of several code points

Labels and text take Chinese, Japanese and Korean, emoji, and accents
typed after their letters. All of these used to be left out as they were
typed and refused in a file.

#### Added

- Characters two cells wide in labels and text: Chinese, Japanese, Korean,
  full-width forms, emoji. A label is centred, broken into rows and cut by
  the cells it takes, so the border of its box stays in line, and a row is
  never broken in the middle of a character.
- Characters made of several code points are one character: a letter with
  an accent typed after it (`e` and a combining accent show as `é`, in one
  cell), Korean written in parts, a flag, an emoji with a skin tone, a
  symbol drawn as an emoji, emoji joined into one. The caret steps over
  such a character whole, and `Backspace` and `Delete` take all of it.
- An accent typed after a letter goes onto that letter. One typed where
  there is nothing for it to go on is left out, and the status line says
  so.
- Half a character is never shown. Where a box hides one of the two cells
  of a character in a label under it, or the screen ends between them, both
  are blank; a text put over one cell of a character takes the character
  away. Either cell of a character picks the text it is in.
- The status line measures in cells what it quotes from a label, so it is
  cut at a whole character and is always as wide as the screen.
- On a terminal that measures an emoji differently from minidraw, which
  older terminals do with emoji made of several code points, that emoji
  may look cut or have a gap beside it, but nothing else moves: the rest
  of the row, the borders and the cursor are where they belong.
- A file keeps labels and text as they were typed, code point for code
  point: `e` with an accent after it is not turned into `é`, or the other
  way round. Quotes, backslashes, line breaks, accents and wide characters
  in a label all come back, and the file saved again is the same to the
  byte.

#### Changed

- `End` stays on its row where the row was broken with no space to break
  at, which every row of Chinese or Japanese is, and so do `Up` and `Down`
  to the end of a shorter row. The caret used to show at the start of the
  next row.
- What is left out as it is typed or pasted is now only what cannot be
  shown: tabs and other control characters, characters that show nothing
  or turn the text round, a mark with no character before it, and marks
  that take a cell of their own, as in the scripts of India. The status
  line says `Left out 2 character(s) that cannot be shown`. A file with
  one of these in a label is refused, with the line and the character.
- A box with one cell to a row has no room for a character two cells
  wide. The label is cut there, with `…` in its place, and nothing after
  it shows.
- minidraw tells the terminal not to run a full row on into the next one
  while it is open, and puts that back when it quits.

### Files

A drawing can be saved to a file, which is plain text, and opened again
exactly as it was. Quitting no longer loses work without asking, and no
longer asks when there is nothing to lose.

#### Added

- `minidraw FILE` opens the drawing in a file. If there is no such file,
  it starts a new drawing that will be saved under that name.
- `w` (or `Ctrl+S`) saves. In a drawing with no file yet it asks for a
  name, typed in the status line; `Enter` saves and `Esc` cancels.
- `W` saves under another name, starting from the name the drawing has
  (`Ctrl+U` clears it). That file is the drawing's from then on.
- `o` (or `Ctrl+O`) opens another drawing by name.
- The file format: text, one line for each shape in the order they were
  drawn, such as `box 1 at 2,1 size 12x5 style double label "api"` and
  `line 4 from 13,3 on box 1 to 24,3 on box 2 arrow`. README.md describes
  it. It keeps every shape with its place and size, border styles, labels
  and texts as they were typed, the route of each line, arrow heads, what
  each line end is attached to, and the size of the canvas.
- A drawing comes back from its file the same: the same picture, lines
  still attached to their boxes and following them, and the same file,
  byte for byte, if it is saved again without a change. The numbers of the
  shapes do not change from save to save, so a change to one shape changes
  one line of the file.
- The status line shows the name of the drawing's file after the position,
  with a `*` while there are changes that are not saved. A change that is
  taken back, such as a move ended with `Esc`, takes the star away again.
- `o` asks first if the drawing has changes that are not saved. At that
  question and at the one before quitting, `y` goes ahead without them, `w`
  saves first and then goes ahead, and any other key stays.
- Saving under the name of a file that is already there, other than the one
  the drawing was opened from, asks before it replaces that file.
- A file that is not a whole drawing is refused, with the line that is
  wrong and what was expected there: a file cut short (every file ends in
  the line `end`, and one that does not was not written out in full), a
  line that makes no sense, a shape that does not fit the canvas, a line
  end on a box that is not there or not where the end is, a file that is
  not a drawing, an empty file, a file from a newer version. From the
  command line minidraw prints the reason and exits with status 1 without
  taking over the screen. With `o` the reason is in the status line and the
  drawing that was open stays as it was, unsaved changes included.
- Saving never leaves half a file: the drawing is written to a new file
  beside the old one, which is then renamed into its place. If that fails
  the status line says `Not saved` and why, the old file is untouched, and
  a quit or an open that the save was part of does not go ahead. The file
  keeps the permissions it had, and a name that is a link saves to the
  file it points to.
- A drawing that is opened is in view, wherever on the canvas it is, with
  the cursor on its top left corner.
- What was copied in one drawing can be pasted into the one opened next.
- `-play` takes a file name too, so a script can be run on a saved drawing
  and can save one: `minidraw -play 'b<Right*5><Down*2><Enter>hi<Esc>w' a.mdr`.

#### Changed

- `q` asks only when there are changes that are not saved. It used to ask
  whenever anything was drawn. The question now offers `w` to save first.
- The reminder of the keys in NORMAL mode lists `w save` and, from 87
  columns, `o open`. At 80 columns it shows what it did and `w save`; on
  narrower screens `w save` takes the place of the reminder that used to
  go next, and `p paste` and the note about Shift need 115 columns where
  they needed 99.
- `-canvas` only sizes a new drawing. With a file that is there, which has
  its own canvas size, it is an error.
- Started without a terminal, minidraw says so before it looks at the file
  it was given.

### Arrows and connectors

Lines can have arrow heads. A line that ends on a box is attached to it and
follows it when the box is moved or resized, round the other boxes and clear
of the other lines. Lines that only cross no longer look joined.

#### Added

- Arrow heads: `>` puts one on the end of a line and `<` on its start, while
  the line is being placed or on the selected lines afterwards. The same key
  takes it off again. With nothing selected the keys take the line under the
  cursor.
- A head is drawn on the last cell of its line. Where the line ends on a
  box that is the cell before the border, which stays whole: `──►│`.
- Connectors: a line that ends on a box is attached to it, on the side it
  meets. It makes no difference whether it was drawn to the edge of the box,
  to the cell before it, or on into the box. The status line says which
  boxes a new line is attached to.
- A line across the inside of a box from edge to edge, such as a divider, is
  attached to that box too.
- Line ends are attached whenever a change leaves them on a box: when a box
  is placed, moved, resized or pasted onto the end of a line as well as when
  the line is drawn.
- Moving or resizing a box takes the lines attached to it along. Each is
  routed again with right-angle corners, as few as it takes, and where there
  is room it goes a cell clear of a box before it runs along it. `Esc` puts
  the lines back with the box.
- A line keeps a route it was given by hand for as long as that route is as
  good as any, and a box that is taken away and brought back in one move has
  its lines exactly as they were.
- A connector stays on the side of its box that it was drawn to while that
  side faces the other end of the line. When its box goes past the box at
  the other end, both ends go to the sides that face each other now,
  between the corners, and where the two sides are level the line is
  straight. An end that finds another line on its cell takes the next one.
  A line with a free end turns to face that end, and a line that was drawn
  to the far side of a box is left there.
- Resizing a box leaves a line on the cell it is on while that cell is still
  on the side, so a straight connector stays straight while a box grows.
- A line with one end on a box and the other free keeps the free end where
  it is, and its arrow pointing the way it did where one more corner allows.
- Connectors go round the boxes in their way. A route counts as better with
  nothing behind a box before it counts for having few corners, so a line
  takes the corners it needs to stay in sight. The way round a box is a
  short one: a line leaves its course just before the box and is back on it
  just after.
- A line that boxes leave no way round passes behind one of them, by the
  way that hides the fewest cells. It stays attached and the move is not
  stopped; the status line says `No way round: a line passes behind a box`.
- A box moved or resized onto a line that it has nothing to do with pushes
  the line aside, and the line is back on its own route if the box moves on
  in the same move. So is a line taken across a box along with its two
  boxes. A new box drawn on a line is gone round as well.
- A box inside a container is joined to one outside across the container's
  border; the other boxes in the container are gone round.
- A line between two boxes that are pushed together until they touch or
  overlap stays between them, out of sight, and is as it was when they are
  apart again. No arrow head is drawn on the border of a box that hides its
  line.
- Connectors keep apart from each other. They may cross, but one does not
  run along another, none turns in the cell where another meets its box and
  has its arrow head, and none crosses another in the cell right behind
  that head, which would leave the head cut off from its line. Lines that
  were drawn to share cells, like two that leave a box together, may go on
  sharing them.
- A connector does not pass through the cell where another line has a free
  end, which would make the two look joined.
- A line comes to its arrow head straight: it turns in the head's own cell
  only where there is no second cell to turn in.
- A junction stays where it is. A connector that another line ends on
  still passes through that cell when it is routed again: only the parts
  between its boxes and the junctions nearest to them change. It leaves a
  junction behind if a box comes to lie on it, if it could only come back
  to it over itself, or if keeping it would take it behind a box.
- `r` on a line slides an attached end along its side. Moved off the side,
  the end comes off the box; put on a box, or one cell short of one, it is
  attached again when the change is finished.
- Shapes copied or duplicated together are attached to each other like the
  originals. Deleting a box leaves its lines where they are, with free ends.

#### Changed

- Where two lines only cross, the one going down is drawn unbroken and the
  one going across has a gap: `──│──` where there used to be `──┼──`. A `┼`
  between lines is now always a junction: two lines that end on a third
  from either side, a line that ends where others cross, two lines that
  turn in one cell. Tees are as they were. A line across the border of a
  box still shows `┼` on the border.
- The cell where lines cross is highlighted with the line going down, which
  is the one that shows there, and `s` picks that line first.
- A line that ends inside a box now ends on the border where it goes in. It
  looked like that before, since the rest was hidden; an arrow head on such
  an end shows where it used to be hidden with the rest.
- Lines with ends on boxes that are moved or resized no longer stay behind.
  A line selected along with a box now stays attached to the box at its
  other end, where it used to be carried off whole.
- Resizing several boxes moves the ends of the lines attached to them, where
  lines used to be left as they were.
- Moving a line by itself takes it off its boxes; it is attached again where
  it is put down, if that is on a box.
- A line end left one cell short of a box by a move, a resize or a paste is
  now brought onto the box, as it already was when a line or box was placed.
- Placing a line that is attached to a box says so in the status line.
- A box with a line on one side stops one cell short of the canvas edge on
  that side, since the line needs the cell.

### Selecting, changing and styling shapes; editing labels

What is drawn can now be selected, moved, resized, deleted, copied and given
a border style, and a label can be changed after it is drawn and wraps to fit
its box.

#### Added

- Selecting: `s` selects the shape under the cursor, `a` adds one or takes it
  out, `v` marks an area and adds every shape wholly inside it, `Esc` lets go.
  Selected shapes are highlighted and carry `◆` marks (in the middle of each
  side of a box and each part of a line, and either side of a text), which
  show in a plain text screen and leave the box's style in view. The status
  line counts them.
- Where shapes overlap, `s` picks the one showing in the cell (a text, then
  the box if the cursor is on its border, then a line, then the box the
  cursor is inside) and steps to the ones underneath when pressed again.
- `m` moves the selection with the arrow keys. It stops at the canvas edge as
  one, and `Esc` puts it back.
- `r` resizes: the arrow keys move a corner of the selected box, or an end or
  corner of the selected line with the rest of the line following; `Tab` takes
  the next corner or point, `Esc` puts everything back. Several selected boxes
  change by the same amount.
- `d` or the Delete key deletes the selection.
- `c` copies the selection, `x` cuts it, `p` pastes with the top left corner
  at the cursor, and `+` duplicates the selection a step down and right. What
  is pasted or duplicated is selected, ready to be moved. Shapes keep their
  places relative to each other, so a line copied with the boxes it joins
  joins the copies.
- A paste that would land exactly on a shape just like it steps aside, so
  pasting twice in one place gives a row of copies, not a pile. Pasting with
  nothing copied only says so.
- `m`, `r`, `c`, `+` and the style keys take the shape under the cursor when
  nothing is selected. `x` and `d` never do.
- Box styles: `1` to `5` give the selected boxes a single, double, rounded,
  heavy or dashed border. The style stays with the box when it is moved,
  resized, duplicated, copied or cut and pasted, and lines join every style.
- A caret in texts and labels: the arrow keys, `Home` and `End` (or Ctrl+A
  and Ctrl+E) move it, characters and pasted text go in where it is, and
  `Backspace` and `Delete` take characters out there. `e` opens a label or
  text with the caret at its end.
- Labels wrap: a label too long for one row is broken at the spaces to fit
  its box, every row centred, and broken again when the box is resized. A
  word wider than the box is broken where the row is full.
- A label with more rows than its box has room for is cut, never drawn over
  the border: the rows that fit show and the last ends in `…`. The status
  line says which part is cut while the label is typed, while the box is
  resized, and when the box is selected. The label is kept whole, so a larger
  box shows all of it again. While such a label is edited, the box scrolls to
  the row the caret is on.
- The status line shows the size of a box being resized or an area being
  marked, and how far a move has gone.
- The Delete, Home and End keys are read from the terminal, and `<Del>`,
  `<Home>` and `<End>` can be written in key scripts.

#### Changed

- Typing a text or label ends with `Esc`, which keeps what was typed.
  `Enter` now starts a new line instead of ending the typing, and `Ctrl+C`
  is what puts the old content back, which `Esc` used to do. Alt+Enter and
  Ctrl+J still start a new line.
- A label wider than its box wraps onto the next row instead of being cut at
  the width of the box. It is cut only when it has more rows than the box.
- A container's title wraps too and keeps to the rows above the first box
  inside it. A title of several lines is no longer drawn over the boxes
  inside; what has no room above them is cut.

### First working editor

A canvas to draw on.

#### Added

- Full-screen canvas of 400x200 cells (`-canvas WxH`), larger than the window.
  The view scrolls to follow the cursor and stops at the canvas edges.
- Arrow keys move the cursor; with Shift, Ctrl or Alt they jump 8 columns or
  4 rows.
- Boxes: `b` marks a corner, `Enter` or `b` marks the other, then the label is
  typed. Labels are centred, can have several lines (Alt+Enter), and are cut
  with `…` on screen when they do not fit.
- Lines: `l`, move, `Enter` or `l`. Straight, or with one corner; `Tab` picks
  which way it bends. Corners, tees and crosses are drawn wherever lines and
  box edges share a cell.
- Free text anywhere with `t`.
- `e` or `Enter` on a box or text types into it again; `Esc` puts back what
  was there.
- Opaque boxes: a line passing through a box is hidden inside it and joins
  both edges, and a later box covers an earlier one. Lines and boxes that stay
  inside a box still show, and text is never hidden.
- Snapping: a line end one cell short of a box edge moves onto the edge and
  joins it with `├ ┤ ┬ ┴`, both when the line is placed and when a box is
  placed next to an existing line.
- Container titles: a box with boxes inside shows its label top left, just
  under its top edge, where the inner boxes never cover it. The label takes
  that place by itself whichever was drawn first, and `e` still edits it.
- Status line with the mode, the cursor position and the keys that apply. On a
  narrow window it shortens in steps and keeps the mode to the last.
- Terminal resize handled down to a single cell; growing the window again
  brings back the same view.
- Quit with `q` or Ctrl-C, asking first when there is a drawing to lose. The
  terminal is restored on quit, on a kill signal and on a crash.
- Pasted text is typed into a text or label and never run as commands.
- Shapes are kept as objects with stable IDs, not as painted characters.
- Testing without a keyboard: key scripts such as `b<Right*12><Enter>`, a
  terminal emulator that reads the screen back as text, and
  `minidraw -play SCRIPT -size WxH [-cursor]` to print the final screen.
- DESIGN.md, FEATURES.md and a key table in README.md.

### Known limits

As things stand after all of the above.

- The text language has boxes and arrows and nothing else: no styles,
  no boxes inside boxes, no text. Anything else in a description is an
  error.
- An arrow is `->` between two different boxes, once: there is no line
  without a head, no head at both ends, no label on an arrow, no
  `a -> b -> c`, and no arrow from a box to itself.
- A box has to have a line of its own before an arrow can name it; an
  arrow does not make boxes.
- The layout of a description is its layers and no more. The boxes of
  a layer are in the order of the file, whatever they are joined to, so
  lines cross that need not, and a box is above the middle of the next
  layer and not above the boxes it points at.
- There are four rows between two layers and four columns between two
  boxes however many lines pass there, and an arrow that passes a layer
  has no place kept for it between the boxes of that layer. A few
  arrows to a box come out clean. With more arrows than boxes, or many
  on one box, lines share cells, run through the cell of another
  line's arrow head or close along a box, and cross each other beside
  the box they leave together. Where the boxes should be then is for
  the editor.
- A layer is as wide as its boxes: five boxes with labels of a dozen
  letters are wider than a screen of 80 columns, and a picture exported
  from such a description is as wide.
- Diagrams go from the top down only.
- Which way an arrow goes depends on the arrows written before it: the
  first has the pick of the ways. Changing the order of two arrows can
  change both, and if they are arrows of one circle, which of its boxes
  is at the top.
- Opening a description takes longer the more arrows it has, and the
  more crowded the drawing is: an eighth of a second for a hundred boxes
  with a hundred and twenty arrows, and two thirds of a second for two
  hundred boxes with three hundred arrows, or one second on a machine
  with one processor.
- A description is only read. What is changed in the drawing made from
  it does not go back into the description, and opening the description
  again makes the drawing anew, without those changes; they are kept by
  saving the drawing under a name of its own.
- The first save of a drawing made from a description has its name typed
  in full; none is offered. The status line shows no name and no star
  until then, as in any drawing with no file.
- A name in a description takes letters, digits, `_` and `-` only, so
  `api.server` and `api/v2` are not names. The label can say anything.
- Any file that does not begin with `minidraw` is read as a
  description, so a drawing whose first line is damaged is told that it
  is neither, or what is wrong with it as a description.
- A drawing made from a description is 400 columns wide whatever
  `-canvas` says, which is refused with one.
- An inner box placed in a container's title row has its top edge overwritten
  by the title; leave that row free.
- Terminals do not agree on how wide every emoji is. minidraw measures as
  current terminals do and cannot ask the terminal it is in; where they
  differ, that emoji is drawn wrong, though nothing around it is.
- Marks that take a cell of their own, which Devanagari, Tamil and other
  scripts of India are written with, are still refused in text and labels.
- Text written from right to left is shown in the order it is kept, which
  a terminal that reorders it will show differently.
- `Esc` ends typing and keeps what was typed, where in the other modes it
  puts things back; there it is `Enter` that keeps. `Ctrl+C` is what puts a
  text or label back.
- Free text does not wrap; only labels do, since only they have a box to fit.
- Moving up or down in a text or label goes by the column the caret is in
  now, so a short row on the way pulls it left.
- A title that gets cut because a box was put, moved or pasted inside its
  container shows the `…` but the status line does not say so until the
  container is selected or edited.
- A group is always picked whole. To move, restyle or delete one shape of
  it, ungroup it first; `e` still edits a label or a text inside a group.
- Resizing a group goes by whole cells: a text stays as long as it is, two
  boxes of one size can come out a cell different, and made small enough
  the shapes share rows and columns and labels are cut. A selection of
  boxes that are in no group is still resized the old way, each box by the
  same amount.
- Tidying goes by the outermost edge and the largest size; there is no
  way to line shapes up with one that is picked, or to type a gap or a
  size. Boxes that grow to one size can come to overlap their
  neighbours, and are spread again with `T` `a`.
- Tidying takes no notice of what is locked or not selected: a shape can
  be put on top of one.
- A line that is bent keeps its ends where they are when its boxes are
  put in line, so it may keep a step that it no longer needs; `r` on the
  line moves an end.
- When a group is made the size of another shape, the lines between its
  boxes are routed again from where they ran, not scaled with it as when
  `r` resizes it, and a group with a text at its right or bottom edge may
  end a cell short of the size.
- The grid is for what is drawn, moved and resized while it is on.
  Shapes that were there before stay where they are until they are moved,
  a text is typed and a copy is pasted where the cursor is, and tidying
  goes by the shapes, not by the grid.
- A move on the grid goes by the left edge and the top of the selection,
  which are those of its boxes and texts: a line on one of the boxes
  does not count, even where it reaches further out. The right edge and
  the bottom are on the grid only if the size fits, as it does for boxes
  drawn on the grid. When several boxes are resized
  together, it is the corner of the one the cursor is on that lands.
- One switch turns landing on and off for the grid and the guides
  together. For guides alone, set the spacing to 1x1.
- A step on the grid that cannot reach the next line is refused even
  where a shorter one would be possible: a box cannot be made smaller
  than the distance to the next line, for one. Turn the grid off for
  that.
- Boxes that go to the grid by different amounts leave a straight line
  between them with a step in it, since each end keeps its place on the
  side of its box; `r` on the line slides an end, and `T` puts the boxes
  in line.
- The edge of the canvas is not a line to land on: with the grid on, the
  last column and the last row are reached only if a grid line or a
  guide is on them.
- A guide cannot be moved, only taken away and put down again, one at a
  time. The edges of other shapes are not lines to land on.
- Turning the grid on or off, its spacing and the rulers are steps for
  undo, so `u` after one of them takes that back, not the last change to
  a shape.
- An older minidraw does not open a format 3 file; it says that the file
  was written by a newer one.
- A group of lines held by a box outside it cannot be moved towards
  that box by a step on the grid that would take a free end into the
  box. Turn the grid off for that move.
- A skin tone typed after an arrow, a box-drawing character or another
  symbol from U+2190 to U+2BFF is measured as part of that character,
  with no cells of its own, though only a few of those symbols can take
  one; a terminal draws it as an emoji of two cells. Such a character
  followed by the selector for emoji style is measured as two cells in
  the same way.
- Some of what the tests of random cases count still depends on the
  seed. On the seeds of the list, the fewest changes undone in the test
  with groups were 150, where it wants 100; the fewest steps that went
  further than asked in the test of a step taken back were 4, where it
  wants 2; and the fewest straight lines kept straight by sliding in
  random tidying were 40, where it wants 25. A seed that is not in the
  list may fall short of one of those.
- Nothing on the canvas shows what is locked, and `K` unlocks one shape
  or group at a time, with the cursor on it.
- A lock is against picking a shape, not against everything that can
  happen to it: a locked line still follows the boxes it is attached to,
  makes way for a box put on it, and has an end that stops next to a new
  box pulled onto that box.
- Undo and redo work between changes, not inside one: while a text or a
  label is typed, `u` is a letter and `Ctrl+C` is what puts back what was
  there, and what `Ctrl+C` throws away cannot be brought back.
- Undo keeps the last 1000 changes (fewer in a drawing of more than 4000
  shapes), in memory: they are gone when minidraw quits.
- Undo takes back changes to the drawing only. A save stays saved, an
  export stays written, and the clipboard keeps what was last copied.
- A connector changes sides only when its side stops facing the other end
  altogether. While the other box is still beyond that side, however far
  up or down, it stays, and the line may take two corners where another
  side would take one. To put an end on a side of your choosing, take it
  off with `r` and put it there.
- With one row or column between two boxes and ends that are not level, an
  arrow head sits on the corner of its line: there is no other cell.
- A box that is pasted or duplicated onto a line does not push the line
  aside until it is moved. A line drawn by hand through a box stays as it
  was drawn until that box or one of its own is moved or resized.
- Lines keep apart only as far as corners allow: two lines whose only way
  is the same row of cells share it. The lines of one move are routed in the
  order they were drawn, so the first has the pick of the ways.
- A line that ends on another is not attached to it. If the other line is
  moved as a whole, by itself or along with both its boxes, or has to leave
  the junction, the end stays where it is.
- It is always the line going across that has the gap where two lines
  cross, also where an arrow head or a corner of that line is right beside
  the crossing and there was no room to cross further on.
- A line across the border of a box, such as one out of a container, shows
  `┼` on the border, like a junction.
- A drawing with some sixty boxes and a dozen lines on the box being moved
  takes about 40 ms a key; many more than that is slow.
- Nothing on the canvas shows whether a line end is attached; the status
  line says so when the line is placed or changed.
- An end that runs along the border of a box instead of meeting it is not
  attached, and neither is an end more than one cell short of a box.
- With one cell between two boxes only one arrow head has room, the one at
  the line's end, and with no cell between them none.
- A new line has no arrow heads until they are asked for.
- Only boxes have a style. Lines are always single, and a new box is single
  until it is given another style.
- Some joins between styles have no character of their own and are drawn in
  the nearest one: a line running into a double corner makes that corner's
  row double, and dashed boxes have solid corners.
- A mark on a selected box covers a line's join if the line meets the box in
  the middle of a side.
- Unsaved work is lost if minidraw is killed, the terminal is closed or the
  machine goes down: there is no recovery file. Save with `w`.
- A file changed by another program while it is open in minidraw is
  replaced by the next save without a question.
- A drawing with no file yet shows nothing in the status line for its
  unsaved changes; the star needs a name to stand after. Quitting still
  asks.
- A file name is used as it is typed: `.mdr` is not added, and `Tab` does
  not complete it.
- File names typed in the editor take single-width characters only. A file
  whose name has others can be named on the command line; such characters
  show as `?` in the status line.
- An error in a file is one line in the status line, cut to the width of
  the screen; `minidraw FILE` in a shell shows all of it.
- Comments in a file are not allowed, since they would be lost at the next
  save.
- An export in ASCII keeps what was typed, and is meant to: it is only all
  ASCII if the labels and texts are. Box styles all look the same in it.
- From the command line the whole drawing is exported; the selection can
  only be exported in the editor.
- No SVG export yet.
- The mouse only selects, moves and resizes boxes, and only from NORMAL
  mode: there is no drawing or marking an area with it, no wheel, no
  click to add to the selection, and a click while a shape is placed or
  a text is typed does nothing.
- Only the corner cell itself resizes a box; the cells next to it move
  it. A box of 2 by 2 is all corners, so the mouse cannot move it; `m`
  does.
- The mouse does not move the end or a corner of a line: a line is
  dragged whole, and `r` moves one of its points.
- While a corner is dragged, the cursor is under the mouse and not on
  the corner, which is beside it when the corner has stopped short or
  has landed on a grid line.
- A group can be resized with the mouse only where a box of it has a
  corner on a corner of the area the group takes up; `r` resizes any
  group.
- A drag does not scroll, so a shape can only be dragged to a place that
  is on screen; `m` and the arrow keys take it further.
- If the terminal does not report that the button was let go, as when
  that happens outside its window, the move or resize stays on until
  `Enter`, `Esc` or the next time the button is let go.
- On the grid, where there is no room to go to the line nearest the
  mouse, what is dragged goes from line to line towards it as far as
  there is room and may stop some lines short.
- While minidraw runs, text on screen cannot be selected with the mouse
  the way the terminal usually lets it; most terminals do it with Shift
  held. There is no option to leave the mouse to the terminal.
