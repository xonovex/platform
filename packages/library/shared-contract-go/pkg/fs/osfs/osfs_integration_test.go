//go:build integration

package osfs_test

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"
	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs/osfs"
)

func TestRoundTripOnDisk(t *testing.T) {
	root := t.TempDir()
	fsys := osfs.New()

	file := root + "/a/b/c.txt"
	if err := fsys.WriteFile(file, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	got, err := fsys.ReadFile(file)
	if err != nil || string(got) != "hello" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
	if err := fsys.WriteFile(root+"/a/z.txt", nil); err != nil {
		t.Fatal(err)
	}

	entries, err := fsys.ReadDir(root + "/a")
	if err != nil {
		t.Fatal(err)
	}
	want := []fs.Entry{{Name: "b", IsDir: true}, {Name: "z.txt"}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("ReadDir = %+v; want %+v", entries, want)
	}

	info, err := fsys.Stat(file)
	if err != nil || info.Size != 5 || info.IsDir {
		t.Fatalf("Stat = %+v, %v", info, err)
	}
	if err := fsys.MkdirAll(root + "/m/n"); err != nil {
		t.Fatal(err)
	}
	if info, err := fsys.Stat(root + "/m/n"); err != nil || !info.IsDir {
		t.Fatalf("Stat dir = %+v, %v", info, err)
	}
	if err := fsys.Remove(file); err != nil {
		t.Fatal(err)
	}
	if _, err := fsys.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("after remove err = %v", err)
	}
}

func TestReadDirReportsLinksWithoutFollowingThem(t *testing.T) {
	root := t.TempDir()
	fsys := osfs.New()
	if err := fsys.WriteFile(root+"/target/f.md", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root+"/target", root+"/dir-link"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(root+"/target/f.md", root+"/file-link.md"); err != nil {
		t.Fatal(err)
	}
	entries, err := fsys.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []fs.Entry{
		{Name: "dir-link", IsLink: true},
		{Name: "file-link.md", IsLink: true},
		{Name: "target", IsDir: true},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("ReadDir = %+v; want %+v", entries, want)
	}
}
