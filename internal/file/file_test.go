package file

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"minidraw/internal/diagram"
)

// drawing returns two boxes joined by a line with an arrow head.
func drawing(t *testing.T) *diagram.Document {
	t.Helper()
	d := diagram.New(60, 20)
	for _, r := range []diagram.Rect{{X: 2, Y: 1, W: 11, H: 5}, {X: 20, Y: 1, W: 11, H: 5}} {
		b, err := d.AddBox(r)
		if err != nil {
			t.Fatal(err)
		}
		b.Label = "box"
	}
	l, err := d.AddLine(diagram.Point{X: 12, Y: 3}, diagram.Point{X: 20, Y: 3})
	if err != nil {
		t.Fatal(err)
	}
	l.Ends[1].Arrow = true
	if n := d.AttachLines(); n != 2 {
		t.Fatalf("attached %d ends, want 2", n)
	}
	return d
}

// names lists what is in a folder.
func names(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

func TestWriteThenRead(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "a.mdr")
	doc := drawing(t)
	var disk Disk
	if disk.Exists(name) {
		t.Fatal("Exists before anything was written")
	}
	if err := disk.Write(name, doc); err != nil {
		t.Fatal(err)
	}
	if !disk.Exists(name) {
		t.Error("not Exists after Write")
	}
	got, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(doc.Encode()) {
		t.Errorf("the file holds:\n%s\nwant:\n%s", got, doc.Encode())
	}
	if got := names(t, dir); got != "a.mdr" {
		t.Errorf("the folder holds %q, want only the file", got)
	}

	back, err := disk.Read(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(back.Encode()) != string(doc.Encode()) {
		t.Errorf("read back:\n%s\nwant:\n%s", back.Encode(), doc.Encode())
	}

	// Written again with less in it, the file holds the new drawing and
	// nothing of the old.
	doc.Remove(doc.Shapes()[2].ID())
	if err := disk.Write(name, doc); err != nil {
		t.Fatal(err)
	}
	if back, err = disk.Read(name); err != nil || len(back.Shapes()) != 2 {
		t.Errorf("after writing again: %v, %v", back, err)
	}
	if got := names(t, dir); got != "a.mdr" {
		t.Errorf("the folder holds %q, want only the file", got)
	}
}

func TestReadSaysWhatIsWrong(t *testing.T) {
	dir := t.TempDir()
	var disk Disk

	_, err := disk.Read(filepath.Join(dir, "none.mdr"))
	if !errors.Is(err, fs.ErrNotExist) || strings.Contains(err.Error(), dir) {
		t.Errorf("a file that is not there: %v; want fs.ErrNotExist without the path", err)
	}
	if _, err := disk.Read(dir); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Errorf("a folder: %v", err)
	}

	broken := filepath.Join(dir, "broken.mdr")
	whole := drawing(t).Encode()
	if err := os.WriteFile(broken, whole[:len(whole)-20], 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := disk.Read(broken)
	var fe *diagram.FormatError
	if doc != nil || !errors.As(err, &fe) || fe.Line != 6 || !strings.Contains(err.Error(), "not written out in full") {
		t.Errorf("a file cut short: %v, %v; want a FormatError on line 6", doc, err)
	}

	huge := filepath.Join(dir, "huge.mdr")
	f, err := os.Create(huge)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(whole)
	if err := f.Truncate(MaxSize + 1); err != nil { // a hole, not 16 MB of disk
		t.Fatal(err)
	}
	f.Close()
	if _, err := disk.Read(huge); err == nil || !strings.Contains(err.Error(), "larger than 16 MB") {
		t.Errorf("a huge file: %v", err)
	}
	os.Remove(huge)
}

func TestWriteSaysWhatIsWrong(t *testing.T) {
	dir := t.TempDir()
	doc := drawing(t)
	var disk Disk

	err := disk.Write(filepath.Join(dir, "no", "such", "a.mdr"), doc)
	if err == nil || !strings.Contains(err.Error(), "there is no folder") {
		t.Errorf("into a folder that is not there: %v", err)
	}
	if err := disk.Write(dir, doc); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Errorf("onto a folder: %v", err)
	}
	if got := names(t, dir); got != "" {
		t.Errorf("the failed writes left %q behind", got)
	}
}

// A drawing that would not read back is not written at all, least of all
// over a file that does.
func TestWriteRefusesWhatWouldNotOpenAgain(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "a.mdr")
	doc := drawing(t)
	var disk Disk
	if err := disk.Write(name, doc); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(name)

	doc.Boxes()[0].Label = "a\tb" // a tab is not a character a cell can hold
	err := disk.Write(name, doc)
	if err == nil || !strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("Write = %v, want it to refuse", err)
	}
	if now, _ := os.ReadFile(name); string(now) != string(good) {
		t.Errorf("the file was changed:\n%s", now)
	}
	if got := names(t, dir); got != "a.mdr" {
		t.Errorf("the folder holds %q, want only the file", got)
	}
}

func TestHomeFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if got, _ := os.UserHomeDir(); got != home {
		t.Skip("the home folder does not come from HOME here")
	}
	var disk Disk
	if err := disk.Write("~/a.mdr", drawing(t)); err != nil {
		t.Fatal(err)
	}
	if got := names(t, home); got != "a.mdr" {
		t.Errorf("the home folder holds %q, want a.mdr", got)
	}
	if doc, err := disk.Read("~/a.mdr"); err != nil || len(doc.Shapes()) != 3 || !disk.Exists("~/a.mdr") {
		t.Errorf("Read(~/a.mdr) = %v, %v", doc, err)
	}
}

// Text that a drawing is exported as is written like a drawing: whole or
// not at all, in place of what was there, with nothing left beside it.
func TestWriteText(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "out.txt")
	var disk Disk
	const text = "┌──┐\n│日│\n└──┘\n"
	if err := disk.WriteText(name, []byte(text)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name); err != nil || string(got) != text {
		t.Errorf("the file holds %q (%v), want %q", got, err, text)
	}
	if err := disk.WriteText(name, []byte("+--+\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(name); string(got) != "+--+\n" {
		t.Errorf("written again the file holds %q", got)
	}
	if err := disk.WriteText(name, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name); err != nil || len(got) != 0 {
		t.Errorf("written with nothing the file holds %q (%v)", got, err)
	}
	if got := names(t, dir); got != "out.txt" {
		t.Errorf("the folder holds %q, want only out.txt", got)
	}

	for _, tt := range []struct{ name, target, want string }{
		{"a folder", dir, "it is a folder"},
		{"in a folder that is not there", filepath.Join(dir, "no", "out.txt"), "there is no folder"},
	} {
		err := disk.WriteText(tt.target, []byte("x"))
		if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), dir+string(filepath.Separator)+"out") {
			t.Errorf("%s: %v, want an error with %q", tt.name, err, tt.want)
		}
	}
}

func TestSame(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.mdr"), filepath.Join(dir, "b.mdr")
	var disk Disk
	for _, name := range []string{a, b} {
		if err := disk.Write(name, drawing(t)); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name string
		x, y string
		want bool
	}{
		{"one name", a, a, true},
		{"two files", a, b, false},
		{"one file by two paths", a, filepath.Join(dir, "sub", "..", "a.mdr"), true},
		{"neither is there, spelled the same", filepath.Join(dir, "c"), filepath.Join(dir, ".", "c"), true},
		{"neither is there, spelled differently", filepath.Join(dir, "c"), filepath.Join(dir, "d"), false},
		{"one is there and one is not", a, filepath.Join(dir, "c"), false},
	}
	for _, tt := range tests {
		if got := disk.Same(tt.x, tt.y); got != tt.want {
			t.Errorf("%s: Same(%q, %q) = %v, want %v", tt.name, tt.x, tt.y, got, tt.want)
		}
	}
}
