package configtest_test

import (
	"errors"
	"io"
	iofs "io/fs"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-config-go/pkg/configtest"
)

func TestFiles(t *testing.T) {
	files := configtest.NewFiles(map[string]string{"/a/b/c.json": "x", "/empty": ""})
	lock, err := files.LockFile("/a/lock")
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	if data, err := files.ReadFile("/a/b/c.json"); err != nil || string(data) != "x" {
		t.Fatalf("ReadFile = %q, %v", data, err)
	}
	if _, err := files.ReadFile("/a/b"); !errors.Is(err, iofs.ErrNotExist) {
		t.Fatalf("ReadFile of a directory = %v", err)
	}
	if info, err := files.Stat("/a/b/c.json"); err != nil || !info.Mode.IsRegular() {
		t.Fatalf("Stat file = %v, %v", info, err)
	}
	files.Chmod("/a/b/c.json", 0o600)
	if info, err := files.Stat("/a/b/c.json"); err != nil || info.Mode != 0o600 {
		t.Fatalf("Stat after Chmod = %v, %v", info, err)
	}
	if info, err := files.Stat("/empty"); err != nil || !info.Mode.IsRegular() {
		t.Fatalf("Stat empty file = %v, %v", info, err)
	}
	if info, err := files.Stat("/a"); err != nil || !info.Mode.IsDir() {
		t.Fatalf("Stat dir = %v, %v", info, err)
	}
	if _, err := files.Stat("/z"); !errors.Is(err, iofs.ErrNotExist) {
		t.Fatalf("Stat missing = %v", err)
	}
	if err := files.WriteFile("/s/t.json", []byte("y")); err != nil {
		t.Fatal(err)
	}
	if data, _ := files.ReadFile("/s/t.json"); string(data) != "y" {
		t.Fatalf("written = %q", data)
	}
	if err := files.WriteFile("/a", []byte("y")); err == nil {
		t.Fatal("writing over a directory must fail")
	}
	if names, err := files.ReadDir("/a"); err != nil || len(names) != 1 || names[0] != "b" {
		t.Fatalf("ReadDir of a directory = %v, %v", names, err)
	}
	if names, err := files.ReadDir("/a/b"); err != nil || len(names) != 1 || names[0] != "c.json" {
		t.Fatalf("ReadDir of files = %v, %v", names, err)
	}
	if _, err := files.ReadDir("/a/b/c.json"); !errors.Is(err, iofs.ErrNotExist) {
		t.Fatalf("ReadDir of a file = %v", err)
	}
}

func TestPlaces(t *testing.T) {
	errBoom := errors.New("boom")
	places := configtest.Places{Managed: "/m", User: "/u", State: "/s", Wd: "/w", Err: errBoom}
	if places.ManagedDir() != "/m" {
		t.Fatal("ManagedDir")
	}
	if dir, err := places.UserDir(); dir != "/u" || err != errBoom {
		t.Fatal("UserDir")
	}
	if dir, err := places.StateDir(); dir != "/s" || err != errBoom {
		t.Fatal("StateDir")
	}
	if dir, err := places.Getwd(); dir != "/w" || err != errBoom {
		t.Fatal("Getwd")
	}
}

func TestPrompter(t *testing.T) {
	prompter := &configtest.Prompter{Terminal: true, Answers: []string{"y"}}
	if !prompter.IsTerminal() {
		t.Fatal("IsTerminal")
	}
	if answer, err := prompter.ReadLine(); answer != "y" || err != nil {
		t.Fatalf("ReadLine = %q, %v", answer, err)
	}
	if _, err := prompter.ReadLine(); err != io.EOF {
		t.Fatalf("ReadLine after the answers = %v", err)
	}
}
