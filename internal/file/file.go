// Package file keeps drawings in files on disk, in the text format of
// diagram.Encode, reads the descriptions that drawings are made from, in
// the language of package lang, and writes the files that drawings are
// exported to.
package file

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"minidraw/internal/diagram"
	"minidraw/internal/lang"
)

// MaxSize is the largest file that is read as a drawing, in bytes. A
// drawing that fills the largest canvas with shapes is far smaller; a file
// larger than this was opened by mistake.
const MaxSize = 16 << 20

// Disk reads and writes drawings as files, named the way a shell names
// them: relative to the directory the program was started in, and with a
// leading ~ for the home directory.
//
// The errors it returns say what went wrong without naming the file, for
// the caller to put after the name.
type Disk struct{}

// Exists reports whether there is something with this name already.
func (Disk) Exists(name string) bool {
	_, err := os.Lstat(expand(name))
	return err == nil
}

// Read reads the drawing in the named file, or the drawing that the
// description in it is of (see Decode, which says what described is). The
// error is a *diagram.FormatError if the file is there but is neither a
// whole drawing nor a description, and fs.ErrNotExist if it is not there.
func (Disk) Read(name string) (doc *diagram.Document, described bool, err error) {
	path := expand(name)
	info, err := os.Stat(path)
	if err != nil {
		return nil, false, reason(err)
	}
	if err := checkKind(info); err != nil {
		return nil, false, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false, reason(err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, false, reason(err)
	}
	if len(data) > MaxSize {
		return nil, false, fmt.Errorf("it is larger than %d MB, which no drawing is", MaxSize>>20)
	}
	return Decode(data)
}

// Decode reads what a file holds, which is one of two things. A file
// whose first word is "minidraw" is a drawing, as Write left it. Any other
// file is read as a description of a drawing, written by hand in the
// language of package lang, and the drawing is made from it; described
// says that it was. Such a drawing is a new one: the file holds what it
// was made from and not the drawing, which must never be saved over it.
//
// A file with nothing in it is neither, and is refused as a drawing is.
func Decode(data []byte) (doc *diagram.Document, described bool, err error) {
	start := bytes.TrimLeft(bytes.TrimPrefix(data, []byte("\ufeff")), " \t\r\n")
	if len(start) == 0 || bytes.HasPrefix(start, []byte("minidraw")) {
		doc, err = diagram.Decode(data)
		return doc, false, err
	}
	d, err := lang.Parse(data)
	if err != nil {
		return nil, false, err
	}
	if doc, err = d.Drawing(); err != nil {
		return nil, false, err
	}
	return doc, true, nil
}

// Write saves the drawing in the named file, in place of what the file
// held. The file is never left half-written: the drawing goes into a new
// file beside it, which takes its place only once it is whole and on disk.
// If that fails, the old file is as it was.
func (Disk) Write(name string, doc *diagram.Document) error {
	data := doc.Encode()
	// A file that cannot be opened again is worse than no file, and the
	// one it would replace may be the only good copy.
	if back, err := diagram.Decode(data); err != nil {
		return fmt.Errorf("the drawing would not open again (%v), so nothing was written", err)
	} else if !bytes.Equal(back.Encode(), data) {
		return errors.New("the drawing would not open again as it is, so nothing was written")
	}
	return replace(name, data)
}

// WriteText puts text in the named file, in place of what the file held.
// It is for what a drawing is exported as. Like Write it never leaves half
// a file.
func (Disk) WriteText(name string, text []byte) error { return replace(name, text) }

// Same reports whether the two names lead to one file, as "a.mdr" and
// "./a.mdr" do, and a link and the file it points to. Names of files that
// are not there are the same if they are spelled the same.
func (Disk) Same(a, b string) bool {
	a, b = expand(a), expand(b)
	if x, err := os.Stat(a); err == nil {
		if y, err := os.Stat(b); err == nil {
			return os.SameFile(x, y)
		}
	}
	if x, err := filepath.Abs(a); err == nil {
		if y, err := filepath.Abs(b); err == nil {
			return x == y
		}
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// replace makes data the content of the named file. The data goes into a
// new file beside it, which takes its place only once it is whole and on
// disk.
func replace(name string, data []byte) error {
	path := expand(name)
	if info, err := os.Lstat(path); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		// The file the link points to is the one to replace, not the link.
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return reason(err)
		}
	}
	old, err := os.Stat(path)
	exists := err == nil
	if exists {
		if err := checkKind(old); err != nil {
			return err
		}
	}

	dir := filepath.Dir(path)
	var tmp *os.File
	for i := 0; ; i++ {
		// Created like any new file, so that it gets the permissions a
		// new file gets here.
		tmp, err = os.OpenFile(filepath.Join(dir, fmt.Sprintf(".minidraw-%d-%d.tmp", os.Getpid(), i)),
			os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || i >= 100 {
			if _, statErr := os.Stat(dir); errors.Is(statErr, fs.ErrNotExist) {
				return fmt.Errorf("there is no folder %s", dir)
			}
			return reason(err)
		}
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil && exists {
		err = os.Chmod(tmp.Name(), old.Mode().Perm())
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return reason(err)
	}
	// The new name is on disk for good once the folder is. Not every
	// system can do this, and the file is whole either way.
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// checkKind reports whether what a name leads to is a file that can be
// read or replaced.
func checkKind(info fs.FileInfo) error {
	switch {
	case info.IsDir():
		return errors.New("it is a folder")
	case !info.Mode().IsRegular():
		return errors.New("it is not an ordinary file")
	}
	return nil
}

// expand turns a name as it was typed into a path: ~ at the start is the
// home directory.
func expand(name string) string {
	if name == "~" || strings.HasPrefix(name, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, name[1:])
		}
	}
	return name
}

// reason takes the operation and the path off an error from the file
// system, leaving what went wrong: "permission denied".
func reason(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		return le.Err
	}
	return err
}
