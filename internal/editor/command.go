package editor

import (
	"errors"
	"fmt"
	"strings"
)

// runCommand does what was typed after the colon. The commands so far are
// w, which saves as the w key does, or with a name after it under that
// name, as W does with the name typed, q, which quits as the q key does,
// asking first if that would lose changes, q!, which quits without asking
// and loses them, as y does at that question, and wq, which saves and then
// quits, as w does there: a save that fails or is backed out of leaves the
// editor open, and export, which exports to the file named after it as E
// and then t do, or as E and then a do if the name comes after the word
// ascii, and find, which puts the cursor on the first shape with what
// follows it in its label. Anything else is named in the status line and
// changes nothing.
//
// Colons at the start are passed over, as vim passes them over, so that a
// colon typed twice out of habit does no harm.
func (e *Editor) runCommand(typed string) {
	cmd := strings.TrimSpace(strings.TrimLeft(typed, ": "))
	name, rest, _ := strings.Cut(cmd, " ")
	switch {
	case cmd == "":
		// Nothing was asked for.
	case cmd == "w":
		e.save()
	case name == "export":
		// The kind is said as it is to -export in the shell, and txt is
		// the one meant when neither is: the first word is the kind if
		// it is one, and all that follows it is the name.
		file := strings.TrimSpace(rest)
		kind, named, _ := strings.Cut(file, " ")
		switch {
		case strings.EqualFold(kind, "ascii"):
			e.exportAs(true, strings.TrimSpace(named))
		case strings.EqualFold(kind, "txt"):
			e.exportAs(false, strings.TrimSpace(named))
		default:
			e.exportAs(false, file)
		}
	case name == "find":
		e.find(strings.TrimSpace(rest))
	case cmd == "q":
		e.askToQuit()
	case cmd == "q!":
		e.quit = true
	case cmd == "wq":
		e.after = thenQuit
		e.save()
	case name == "w":
		// The name is all that follows, as it is typed, like a name
		// typed after W: spaces inside it are part of it.
		e.saveUnder(strings.TrimSpace(rest))
	default:
		// The start of a long one is enough to know it by.
		if rs := []rune(cmd); len(rs) > maxCommandShown {
			cmd = string(rs[:maxCommandShown-1]) + "…"
		}
		e.refuse("Not a command: :%s. There are :w, :q, :q!, :wq, :export and :find", cmd)
	}
}

// refuse says in the status line that what was asked for was not done. It
// is for the messages that a command of the command line can end in, so
// that a script of commands can tell them from the others and stop.
func (e *Editor) refuse(format string, a ...any) {
	e.msg, e.refused = fmt.Sprintf(format, a...), true
}

// Command runs one command of the command line with nobody at the keys, as
// one line of a script. It does what typing the command after a colon and
// pressing Enter does, and returns what the status line says then.
//
// The error is that message if the command was not carried out. It is one
// too if the command went on to ask something, the name of a file or
// whether to write over one: nobody is there to answer, so the question is
// taken back and nothing is done. Only to writing over a file can the
// answer be given beforehand, as overwrite, which is yes.
func (e *Editor) Command(line string, overwrite bool) (said string, err error) {
	if e.quit || e.mode != Normal {
		return "", errors.New("the editor is not waiting for a command")
	}
	// What HandleKey does around a key in Normal mode.
	e.msg, e.refused = "", false
	e.record("", false)
	e.hist.before, e.hist.doing = e.place(), ""
	e.runCommand(strings.TrimSpace(line))
	if e.mode == ConfirmOverwrite && overwrite {
		if e.exp.active {
			e.writeExport(e.target)
		} else {
			e.write(e.target)
		}
	}
	if e.mode != Normal {
		why := e.unanswered()
		e.leaveFiles()
		return "", errors.New(why)
	}
	e.record(e.hist.doing, false)
	if view := e.follow(e.view); view != e.view {
		e.view, e.home = view, view
	}
	e.regain()
	if e.refused {
		return "", errors.New(e.msg)
	}
	return e.msg, nil
}

// unanswered says why a command that has gone on to ask something is not
// carried out in a script.
func (e *Editor) unanswered() string {
	switch e.mode {
	case SaveAs:
		return "Not saved: the drawing has no file yet, and a script cannot be asked for a name. Give one, as in w NAME"
	case ExportTo:
		return "Not exported: a script cannot be asked for the name of the file. Give one, as in export NAME"
	case ConfirmOverwrite:
		what := "Not saved"
		if e.exp.active {
			what = "Not exported"
		}
		return fmt.Sprintf("%s: %s is already there, and a script cannot be asked whether to write over it. With -overwrite it is written over", what, shownName(e.target))
	case ConfirmQuit:
		return "Not quit: there are changes that are not saved. w saves them first, and q! quits without them"
	}
	return "Not done: the command asks something, and a script cannot answer"
}

// maxCommandShown is how much of a command that is not one the status line
// quotes.
const maxCommandShown = 20
