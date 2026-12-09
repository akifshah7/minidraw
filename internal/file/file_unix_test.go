//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package file

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"minidraw/internal/diagram"
)

func mode(t *testing.T, name string) os.FileMode {
	t.Helper()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// A new file gets the permissions any new file gets, and a file that is
// replaced keeps the ones it had.
func TestWriteKeepsPermissions(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "a.mdr")
	doc := drawing(t)
	var disk Disk

	mask := syscall.Umask(0o027)
	defer syscall.Umask(mask)
	if err := disk.Write(name, doc); err != nil {
		t.Fatal(err)
	}
	if got := mode(t, name); got != 0o640 {
		t.Errorf("a new file has mode %o, want 640 with a umask of 027", got)
	}

	if err := os.Chmod(name, 0o604); err != nil {
		t.Fatal(err)
	}
	if err := disk.Write(name, doc); err != nil {
		t.Fatal(err)
	}
	if got := mode(t, name); got != 0o604 {
		t.Errorf("after writing again the file has mode %o, want 604 as before", got)
	}
}

// A name that is a link saves to the file it points to and stays a link.
func TestWriteFollowsALink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "real.mdr"), filepath.Join(dir, "link.mdr")
	doc := drawing(t)
	var disk Disk
	if err := disk.Write(target, diagram.New(10, 5)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real.mdr", link); err != nil {
		t.Fatal(err)
	}
	if err := disk.Write(link, doc); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link is no longer a link: %v, %v", info, err)
	}
	if got, _ := os.ReadFile(target); string(got) != string(doc.Encode()) {
		t.Errorf("the file the link points to holds:\n%s", got)
	}
	// The link and its file are one file, so an export to one of them
	// would be an export over the other.
	if !disk.Same(link, target) || disk.Same(link, filepath.Join(dir, "other.mdr")) {
		t.Errorf("Same(link, file) = %v and Same(link, other) = %v, want true and false",
			disk.Same(link, target), disk.Same(link, filepath.Join(dir, "other.mdr")))
	}
}

// When the new file cannot be put in place, the old one is as it was and
// nothing is left lying about.
func TestFailedWriteLeavesTheOldFile(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write anywhere")
	}
	dir := t.TempDir()
	name := filepath.Join(dir, "a.mdr")
	var disk Disk
	if err := disk.Write(name, diagram.New(10, 5)); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(name)

	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	err := disk.Write(name, drawing(t))
	if err == nil || err.Error() != "permission denied" {
		t.Errorf("Write in a folder that cannot be written to = %v, want permission denied", err)
	}
	if now, _ := os.ReadFile(name); string(now) != string(good) {
		t.Errorf("the file was changed:\n%s", now)
	}
	if got := names(t, dir); got != "a.mdr" {
		t.Errorf("the folder holds %q, want only the file", got)
	}
}
