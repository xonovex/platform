package store

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
)

func TestDefaultDirPrefersAnAbsoluteXDGDataHome(t *testing.T) {
	env := map[string]string{"XDG_DATA_HOME": "/data"}
	if got := DefaultDir(func(k string) string { return env[k] }, "/home/u"); got != "/data/agentic/plugins" {
		t.Errorf("DefaultDir = %s", got)
	}
	for _, value := range []string{"", "relative"} {
		env["XDG_DATA_HOME"] = value
		if got := DefaultDir(func(k string) string { return env[k] }, "/home/u"); got != "/home/u/.local/share/agentic/plugins" {
			t.Errorf("DefaultDir(%q) = %s", value, got)
		}
	}
}

func TestNewNeedsACleanAbsoluteDirectory(t *testing.T) {
	for _, dir := range []string{"", "rel", "/a/../b", "/a//b", "/a/"} {
		if _, err := New(oshosttest.New(), dir); err == nil {
			t.Errorf("New(%q) passed", dir)
		}
	}
	store, err := New(oshosttest.New(), "/s")
	if err != nil || store.Dir() != "/s" {
		t.Errorf("NewStore = %v, %v", store, err)
	}
}

func TestAnEmptyStoreHasAnEmptyLockAndRegistry(t *testing.T) {
	store, _ := New(oshosttest.New(), "/s")
	if lock, err := store.Lock(); err != nil || len(lock.Plugins) != 0 || lock.Version != plugin.LockVersion {
		t.Errorf("Lock = %+v, %v", lock, err)
	}
	if registry, err := store.Registry(); err != nil || len(registry.Marketplaces) != 0 {
		t.Errorf("Registry = %+v, %v", registry, err)
	}
}

func TestUpdateRequiresTheWriterLock(t *testing.T) {
	s, _ := New(oshosttest.Faulty{Fake: oshosttest.New(), Fail: oshosttest.FailOn("lock")}, "/s")
	err := s.Update(func(Edit) error {
		t.Fatal("update entered without the writer lock")
		return nil
	})
	if !errors.Is(err, oshosttest.ErrInjected) {
		t.Fatalf("Update error = %v", err)
	}
}

func TestLockAndRegistryRoundTripThroughTheDisk(t *testing.T) {
	host := oshosttest.New()
	store, _ := New(host, "/s")
	digest := artifact.Tree{{Path: "a"}}.Digest()
	lock := plugin.EmptyLock().With(plugin.Locked{Name: "a", Version: "1", Source: "/x", Digest: digest})
	if err := store.Update(func(edit Edit) error { return edit.SaveLock(lock) }); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(edit Edit) error {
		return edit.SaveRegistry(plugin.EmptyRegistry().With(plugin.Source{Name: "m", Source: "/m"}))
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.Lock()
	if err != nil || len(got.Plugins) != 1 || got.Plugins[0].Name != "a" {
		t.Errorf("Lock = %+v, %v", got, err)
	}
	registry, err := store.Registry()
	if err != nil || len(registry.Marketplaces) != 1 {
		t.Errorf("Registry = %+v, %v", registry, err)
	}
	if host.Exists("/s/lock.json.tmp") {
		t.Error("the staging file stayed behind")
	}
}

func TestACorruptLockOrRegistryFailsClosed(t *testing.T) {
	host := oshosttest.New().AddFile("/s/lock.json", "{", 0o600).AddFile("/s/marketplaces.json", "{", 0o600)
	store, _ := New(host, "/s")
	if _, err := store.Lock(); err == nil {
		t.Error("a corrupt lock passed")
	}
	if _, err := store.Registry(); err == nil {
		t.Error("a corrupt registry passed")
	}
	bad := plugin.Lock{Version: 9}
	if err := store.Update(func(edit Edit) error { return edit.SaveLock(bad) }); err == nil {
		t.Error("an invalid lock was saved")
	}
	if err := store.Update(func(edit Edit) error { return edit.SaveRegistry(plugin.Registry{Version: 9}) }); err == nil {
		t.Error("an invalid registry was saved")
	}
}

func TestUnreadableLockAndRegistryFilesFailClosed(t *testing.T) {
	host := oshosttest.New().AddFile("/s/lock.json", "x", 0o600).AddFile("/s/marketplaces.json", "x", 0o600)
	store, _ := New(oshosttest.Faulty{Fake: host, Fail: oshosttest.FailOn("read")}, "/s")
	if _, err := store.Lock(); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Lock: %v", err)
	}
	if _, err := store.Registry(); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Registry: %v", err)
	}
}

func TestWritesFailClosedOnEveryOperation(t *testing.T) {
	tree := artifact.Tree{{Path: "a/run.sh", Executable: true, Content: []byte("x")}}
	for _, op := range []string{"mkdir", "write", "rename"} {
		store, _ := New(oshosttest.Faulty{Fake: oshosttest.New(), Fail: oshosttest.FailOn(op)}, "/s")
		if err := store.Update(func(edit Edit) error { return edit.SaveLock(plugin.EmptyLock()) }); !errors.Is(err, oshosttest.ErrInjected) {
			t.Errorf("SaveLock with %s failing: %v", op, err)
		}
		if err := store.Update(func(edit Edit) error { return edit.Put(tree) }); !errors.Is(err, oshosttest.ErrInjected) {
			t.Errorf("Put with %s failing: %v", op, err)
		}
	}
	store, _ := New(oshosttest.Faulty{Fake: oshosttest.New(), Fail: oshosttest.FailOn("removeall")}, "/s")
	if err := store.Update(func(edit Edit) error { return edit.Put(tree) }); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Put with removeall failing: %v", err)
	}
	if err := store.Update(func(edit Edit) error { return edit.Delete(tree.Digest()) }); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Delete: %v", err)
	}
	staging := "/s/content/" + stagingPrefix + strings.TrimPrefix(tree.Digest(), artifact.DigestPrefix)
	for _, directory := range []string{staging, staging + "/a"} {
		faulty := oshosttest.Faulty{Fake: oshosttest.New(), Fail: func(op, p string) error {
			if op == "mkdir" && p == directory {
				return oshosttest.ErrInjected
			}
			return nil
		}}
		store, _ = New(faulty, "/s")
		if err := store.Update(func(edit Edit) error { return edit.Put(tree) }); !errors.Is(err, oshosttest.ErrInjected) {
			t.Errorf("Put with mkdir failing for %s: %v", directory, err)
		}
	}
}

func TestPutKeepsAnExistingTreeAndGetVerifiesTheDigest(t *testing.T) {
	host := oshosttest.New()
	store, _ := New(host, "/s")
	tree, err := artifact.NewTree([]artifact.File{{Path: "skills/a/SKILL.md", Content: []byte("x")}, {Path: "run.sh", Executable: true, Content: []byte("y")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(edit Edit) error { return edit.Put(tree) }); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(edit Edit) error { return edit.Put(tree) }); err != nil {
		t.Fatalf("second Put: %v", err)
	}
	got, err := store.Get(tree.Digest())
	if err != nil || got.Digest() != tree.Digest() {
		t.Fatalf("Get = %v, %v", got, err)
	}
	if file, _ := got.Get("run.sh"); !file.Executable {
		t.Error("the executable bit was lost")
	}

	hex := strings.TrimPrefix(tree.Digest(), artifact.DigestPrefix)
	if err := host.WriteFile("/s/content/"+hex+"/skills/a/SKILL.md", []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(tree.Digest()); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Errorf("tampered Get: %v", err)
	}
	if err := store.Update(func(edit Edit) error { return edit.Delete(tree.Digest()) }); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(tree.Digest()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("deleted Get: %v", err)
	}
}

// unplacedHost fails to name the working or the home directory.
type unplacedHost struct {
	*oshosttest.Fake
	noCwd, noHome bool
}

func (h unplacedHost) Getwd() (string, error) {
	if h.noCwd {
		return "", errors.New("no cwd")
	}
	return h.Fake.Getwd()
}

func (h unplacedHost) UserHomeDir() (string, error) {
	if h.noHome {
		return "", errors.New("no home")
	}
	return h.Fake.UserHomeDir()
}

func TestLocateChoosesTheStore(t *testing.T) {
	host := oshosttest.New()
	host.WorkingDir = "/work"
	for dir, want := range map[string]string{
		"":              "/home/user/.local/share/agentic/plugins",
		"relative/s":    "/work/relative/s",
		"/abs/../store": "/store",
	} {
		if got, err := Locate(host, dir); err != nil || got != want {
			t.Errorf("Locate(%q) = %q, %v, want %q", dir, got, err, want)
		}
	}
	host.Env["XDG_DATA_HOME"] = "/data"
	if got, err := Locate(host, ""); err != nil || got != "/data/agentic/plugins" {
		t.Errorf("Locate() under XDG_DATA_HOME = %q, %v", got, err)
	}
}

func TestLocateFailsWithoutTheDirectoriesItNeeds(t *testing.T) {
	for name, host := range map[string]unplacedHost{
		"no working directory": {Fake: oshosttest.New(), noCwd: true},
		"no home directory":    {Fake: oshosttest.New(), noHome: true},
	} {
		if _, err := Locate(host, ""); err == nil {
			t.Errorf("%s: Locate() error = nil", name)
		}
	}
	if _, err := Locate(unplacedHost{Fake: oshosttest.New(), noHome: true}, "s"); err != nil {
		t.Errorf("a relative store needs no home directory: %v", err)
	}
}

// installed is a host whose store at /s holds the plugin hello.
func installed(t *testing.T) (*oshosttest.Fake, plugin.Locked) {
	t.Helper()
	host := oshosttest.New()
	s, err := New(host, "/s")
	if err != nil {
		t.Fatal(err)
	}
	tree, err := artifact.NewTree([]artifact.File{{Path: "skills/greet/SKILL.md", Content: []byte("greet")}})
	if err != nil {
		t.Fatal(err)
	}
	record := plugin.Locked{Name: "hello", Version: "1", Source: "/x", Digest: tree.Digest()}
	if err := s.Update(func(edit Edit) error { return edit.Put(tree) }); err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(edit Edit) error { return edit.SaveLock(plugin.EmptyLock().With(record)) }); err != nil {
		t.Fatal(err)
	}
	return host, record
}

func TestReaderReturnsTheVerifiedFilesOfAnInstalledPlugin(t *testing.T) {
	host, record := installed(t)
	reader := Reader{Host: host}
	tree, err := reader.Tree("/s", "hello")
	if err != nil || tree.Digest() != record.Digest {
		t.Fatalf("Tree = %d files, %v; want the digest %s", len(tree), err, record.Digest)
	}
	if _, err := reader.Tree("/s", "absent"); err == nil || err.Error() != `plugin "absent" is not installed in /s` {
		t.Errorf("Tree(absent) error = %v", err)
	}
	hex := strings.TrimPrefix(record.Digest, artifact.DigestPrefix)
	if err := host.WriteFile("/s/content/"+hex+"/skills/greet/SKILL.md", []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Tree("/s", "hello"); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Errorf("Tree of tampered files error = %v", err)
	}
	if err := host.WriteFile("/s/lock.json", []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.Tree("/s", "hello"); err == nil {
		t.Error("Tree with a corrupt lock error = nil")
	}
}

func TestReaderFailsWithoutAUsableStore(t *testing.T) {
	if _, err := (Reader{Host: unplacedHost{Fake: oshosttest.New(), noCwd: true}}).Tree("", "hello"); err == nil {
		t.Error("Tree without a working directory error = nil")
	}
	relative := oshosttest.New()
	relative.WorkingDir = "relative"
	if _, err := (Reader{Host: relative}).Tree("s", "hello"); err == nil {
		t.Error("Tree under a relative working directory error = nil")
	}
}
