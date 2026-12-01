package plugin

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact/source"
	libplugin "github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	origin "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/origin/shared"
)

func install(t *testing.T, f fixture, spec string, allow ...libplugin.Capability) libplugin.Locked {
	t.Helper()
	fetched, err := f.service.Fetch(spec)
	if err != nil {
		t.Fatalf("Fetch(%s): %v", spec, err)
	}
	record, err := f.service.Commit(fetched, allow)
	if err != nil {
		t.Fatalf("Commit(%s): %v", spec, err)
	}
	return record
}

func TestFetchDescribesThePluginAndCommitInstallsIt(t *testing.T) {
	f := newFixture(t, nil)
	fetched, err := f.service.Fetch("/src/hello")
	if err != nil {
		t.Fatal(err)
	}
	if fetched.Manifest.Name != "hello" || fetched.FileCount != 3 || fetched.Source != "/src/hello" || fetched.Marketplace != "" || len(fetched.Capabilities) != 0 {
		t.Errorf("fetched = %+v", fetched)
	}

	if f.host.Exists(storeDir) {
		t.Error("a fetch wrote into the store")
	}

	record, err := f.service.Commit(fetched, nil)
	if err != nil || record.Name != "hello" || record.Digest != fetched.Digest || record.Source != "/src/hello" {
		t.Fatalf("Commit = %+v, %v", record, err)
	}
	list, err := f.service.List()
	if err != nil || len(list) != 1 || list[0].Name != "hello" {
		t.Errorf("List = %+v, %v", list, err)
	}
	loaded, err := f.service.Load([]string{"hello"})
	set := loaded.Artifacts
	if err != nil || len(set.Skills) != 1 || set.Skills[0].Name != "greet" || set.Skills[0].Source != "hello" || len(set.Skills[0].Files) != 1 {
		t.Errorf("Load = %+v, %v", set, err)
	}
	if err := f.service.Remove("hello"); err != nil {
		t.Fatal(err)
	}
	if list, _ := f.service.List(); len(list) != 0 {
		t.Errorf("List after Remove = %+v", list)
	}
	if _, err := f.service.Load([]string{"hello"}); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("Load after Remove: %v", err)
	}
}

func TestRemoveDeletesTheStoredFilesAndFailsClosed(t *testing.T) {
	f := newFixture(t, nil)
	record := install(t, f, "/src/hello")
	content := storeDir + "/content/" + strings.TrimPrefix(record.Digest, "sha256:")
	if !f.host.Exists(content) {
		t.Fatal("the plugin files are not stored")
	}
	if err := f.service.Remove("hello"); err != nil || f.host.Exists(content) {
		t.Errorf("Remove: %v, files kept = %v", err, f.host.Exists(content))
	}
	if err := f.service.Remove("hello"); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("Remove of a missing plugin: %v", err)
	}
}

func TestACapabilityNeedsAGrantAtInstallAndAtLoad(t *testing.T) {
	f := newFixture(t, nil)
	f.host.AddFile("/src/hello/hooks/hooks.json", "{}", 0o644)
	fetched, err := f.service.Fetch("/src/hello")
	if err != nil || len(fetched.Capabilities) != 1 || fetched.Capabilities[0] != libplugin.CapabilityHooks {
		t.Fatalf("Fetch = %+v, %v", fetched, err)
	}
	if _, err := f.service.Commit(fetched, nil); err == nil || !strings.Contains(err.Error(), "hooks") {
		t.Errorf("an ungranted capability passed: %v", err)
	}
	record, err := f.service.Commit(fetched, hooks())
	if err != nil || len(record.Grants) != 1 {
		t.Fatalf("Commit = %+v, %v", record, err)
	}
	if _, err := f.service.Load([]string{"hello"}); err != nil {
		t.Errorf("Load of a granted plugin: %v", err)
	}

	record.Grants = nil
	lock, _ := f.service.Store.Lock()
	if err := f.service.Store.Update(func(edit store.Edit) error { return edit.SaveLock(lock.With(record)) }); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Load([]string{"hello"}); err == nil || !strings.Contains(err.Error(), "carries hooks") {
		t.Errorf("Load without the grant: %v", err)
	}
}

func TestLoadFailsClosedOnTamperedOrMismatchedFiles(t *testing.T) {
	f := newFixture(t, nil)
	record := install(t, f, "/src/hello")
	hex := strings.TrimPrefix(record.Digest, "sha256:")
	if err := f.host.WriteFile(storeDir+"/content/"+hex+"/skills/greet/SKILL.md", []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Load([]string{"hello"}); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Errorf("tampered: %v", err)
	}

	// The lock names a plugin that the stored files do not name.
	g := newFixture(t, nil)
	other := install(t, g, "/src/hello")
	other.Name = "renamed"
	lock, _ := g.service.Store.Lock()
	if err := g.service.Store.Update(func(edit store.Edit) error { return edit.SaveLock(lock.With(other)) }); err != nil {
		t.Fatal(err)
	}
	if _, err := g.service.Load([]string{"renamed"}); err == nil || !strings.Contains(err.Error(), `name the plugin "hello"`) {
		t.Errorf("renamed: %v", err)
	}
}

func TestLoadReportsWhenItCannotRereadTheLockAfterAReadFailure(t *testing.T) {
	readFailed := false
	f := newFixture(t, func(host *oshosttest.Fake) store.Files {
		return oshosttest.Faulty{Fake: host, Fail: func(op, p string) error {
			if op == "readdir" && strings.HasPrefix(p, storeDir+"/content/") {
				readFailed = true
				return fs.ErrPermission
			}
			if readFailed && op == "read" && p == storeDir+"/lock.json" {
				return oshosttest.ErrInjected
			}
			return nil
		}}
	})
	install(t, f, "/src/hello")
	if _, err := f.service.Load([]string{"hello"}); !errors.Is(err, fs.ErrPermission) || !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Load = %v, want the content and lock read errors", err)
	}
}

func TestLoadChecksTheNewLockWhenAPluginIsRemovedDuringRead(t *testing.T) {
	f := newFixture(t, nil)
	install(t, f, "/src/hello")
	files := oshosttest.Faulty{Fake: f.host, Fail: func(op, p string) error {
		if op != "readdir" || !strings.HasPrefix(p, storeDir+"/content/") {
			return nil
		}
		if err := f.service.Remove("hello"); err != nil {
			t.Fatal(err)
		}
		return fs.ErrNotExist
	}}
	reader := f.service
	reader.Store, _ = store.New(files, storeDir)
	if _, err := reader.Load([]string{"hello"}); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("Load = %v, want the plugin to be absent in the new lock", err)
	}
}

func TestLoadFailsClosedOnAnUnreadableManifestAndAnUnknownGrant(t *testing.T) {
	f := newFixture(t, nil)
	record := install(t, f, "/src/hello")
	hex := strings.TrimPrefix(record.Digest, "sha256:")
	// A manifest that is not valid JSON changes the digest, so replace the record too.
	host := f.host
	host.AddFile(storeDir+"/content/"+hex+"/.claude-plugin/plugin.json", "{", 0o644)
	if _, err := f.service.Load([]string{"hello"}); err == nil {
		t.Error("a corrupt stored plugin passed")
	}

	// A plugin whose only manifest is broken is refused before it is stored.
	g := newFixture(t, nil)
	g.host.AddFile("/src/broken/plugin.json", "{", 0o644)
	if _, err := g.service.Fetch("/src/broken"); err == nil {
		t.Error("a broken manifest passed")
	}
}

func TestADependencyMustBeInstalledFirstAndCannotBeRemovedWhileUsed(t *testing.T) {
	f := newFixture(t, nil)
	f.host.AddFile("/src/app/plugin.json", manifest("app", "hello"), 0o644).
		AddFile("/src/app/skills/run/SKILL.md", "---\nname: run\ndescription: Use when running.\n---\n", 0o644)
	app, err := f.service.Fetch("/src/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Commit(app, nil); err == nil || !strings.Contains(err.Error(), "install it first") {
		t.Errorf("missing dependency: %v", err)
	}
	install(t, f, "/src/hello")
	if _, err := f.service.Commit(app, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := f.service.Load([]string{"app"})
	if err != nil || len(loaded.Artifacts.Skills) != 2 || len(loaded.Plugins) != 2 ||
		loaded.Plugins[0].Name != "hello" || loaded.Plugins[1].Name != "app" {
		t.Errorf("Load = %+v, %v", loaded, err)
	}
	if err := f.service.Remove("hello"); err == nil || !strings.Contains(err.Error(), "dependency of app") {
		t.Errorf("Remove of a used dependency: %v", err)
	}
	if err := f.service.Remove("app"); err != nil {
		t.Fatal(err)
	}
	if err := f.service.Remove("hello"); err != nil {
		t.Error(err)
	}
}

func TestReplacingAPluginCannotIntroduceADependencyCycle(t *testing.T) {
	f := newFixture(t, nil)
	original := install(t, f, "/src/hello")
	f.host.AddFile("/src/app/plugin.json", manifest("app", "hello"), 0o644)
	install(t, f, "/src/app")

	f.host.AddFile("/src/hello/.claude-plugin/plugin.json", manifest("hello", "app"), 0o644)
	replacement, err := f.service.Fetch("/src/hello")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Commit(replacement, nil); err == nil || !strings.Contains(err.Error(), "depends on itself") {
		t.Errorf("Commit of a cycle = %v", err)
	}
	if _, err := f.service.Store.Get(replacement.Digest); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("reading the rejected replacement = %v, want not exist", err)
	}
	loaded, err := f.service.Load([]string{"app"})
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Plugins) != 2 || loaded.Plugins[0].Digest != original.Digest {
		t.Errorf("Load after the rejected replacement = %+v, want the original dependency", loaded.Plugins)
	}
}

func TestLoadFailsWhenTwoPluginsDefineOneSkill(t *testing.T) {
	f := newFixture(t, nil)
	install(t, f, "/src/hello")
	f.host.AddFile("/src/twin/plugin.json", manifest("twin"), 0o644).
		AddFile("/src/twin/skills/greet/SKILL.md", "---\nname: greet\ndescription: Use when twinning.\n---\n", 0o644)
	install(t, f, "/src/twin")
	if _, err := f.service.Load([]string{"hello", "twin"}); err == nil || !strings.Contains(err.Error(), "greet") {
		t.Errorf("a name conflict passed: %v", err)
	}
}

func TestReplacingAPluginKeepsFilesAnotherPluginStillUses(t *testing.T) {
	f := newFixture(t, nil)
	old := install(t, f, "/src/hello")
	// Another record shares the old digest.
	lock, _ := f.service.Store.Lock()
	shared := old
	shared.Name = "sibling"
	if err := f.service.Store.Update(func(edit store.Edit) error { return edit.SaveLock(lock.With(shared)) }); err != nil {
		t.Fatal(err)
	}
	f.host.AddFile("/src/hello/skills/greet/extra.md", "new", 0o644)
	updated := install(t, f, "/src/hello")
	if updated.Digest == old.Digest {
		t.Fatal("the digest did not change")
	}
	oldDir := storeDir + "/content/" + strings.TrimPrefix(old.Digest, "sha256:")
	if !f.host.Exists(oldDir) {
		t.Error("files another plugin uses were removed")
	}
	// Reinstalling identical content changes nothing.
	again := install(t, f, "/src/hello")
	if again.Digest != updated.Digest {
		t.Error("an identical reinstall changed the digest")
	}
	// Once nothing uses the old files, a replacement removes them.
	if err := f.service.Remove("sibling"); err != nil {
		t.Fatal(err)
	}
	if f.host.Exists(oldDir) {
		t.Error("the unused files stayed")
	}

	g := newFixture(t, nil)
	first := install(t, g, "/src/hello")
	g.host.AddFile("/src/hello/skills/greet/extra.md", "new", 0o644)
	install(t, g, "/src/hello")
	if g.host.Exists(storeDir + "/content/" + strings.TrimPrefix(first.Digest, "sha256:")) {
		t.Error("the replaced files stayed")
	}
}

func TestMarketplaceLifecycle(t *testing.T) {
	f := newFixture(t, nil)
	source, listing, err := f.service.AddMarketplace("/market")
	if err != nil || source.Name != "main" || source.Source != "/market" || len(listing.Entries) != 3 {
		t.Fatalf("AddMarketplace = %+v, %+v, %v", source, listing, err)
	}
	registered, err := f.service.Marketplaces()
	if err != nil || len(registered) != 1 {
		t.Errorf("Marketplaces = %+v, %v", registered, err)
	}
	browsed, err := f.service.Browse("main")
	if err != nil || browsed.Name != "main" {
		t.Errorf("Browse = %+v, %v", browsed, err)
	}

	fetched, err := f.service.Fetch("hello@main")
	if err != nil || fetched.Marketplace != "main" || fetched.Source != "/market" || fetched.FileCount != 2 {
		t.Fatalf("Fetch = %+v, %v", fetched, err)
	}
	record, err := f.service.Commit(fetched, nil)
	if err != nil || record.Marketplace != "main" {
		t.Fatalf("Commit = %+v, %v", record, err)
	}
	loaded, err := f.service.Load([]string{"hello"})
	if err != nil || len(loaded.Artifacts.Agents) != 1 {
		t.Errorf("Load = %+v, %v", loaded, err)
	}

	if err := f.service.RemoveMarketplace("main"); err == nil || !strings.Contains(err.Error(), "source of hello") {
		t.Errorf("RemoveMarketplace while used: %v", err)
	}
	if err := f.service.Remove("hello"); err != nil {
		t.Fatal(err)
	}
	if err := f.service.RemoveMarketplace("main"); err != nil {
		t.Fatal(err)
	}
	if err := f.service.RemoveMarketplace("main"); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Errorf("RemoveMarketplace twice: %v", err)
	}
	if _, err := f.service.Browse("main"); err == nil {
		t.Error("Browse of a removed marketplace passed")
	}
}

func TestListedInstallFailsClosed(t *testing.T) {
	f := newFixture(t, nil)
	if _, err := f.service.Fetch("hello@main"); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Errorf("unregistered: %v", err)
	}
	if _, _, err := f.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	for spec, want := range map[string]string{
		"missing@main": "lists no plugin",
		"remote@main":  "source that is not a path",
		"escape@main":  "not clean and confined",
	} {
		if _, err := f.service.Fetch(spec); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Fetch(%s) = %v, want %q", spec, err, want)
		}
	}

	f.host.AddFile("/market/plugins/other/plugin.json", manifest("different"), 0o644)
	f.host.AddFile("/market/.claude-plugin/marketplace.json", `{"name":"main","plugins":[{"name":"other","source":"./plugins/other"},{"name":"linked","source":"./plugins/linked"}]}`, 0o644)
	f.host.AddLink("/market/plugins/linked", "/src/hello")
	if _, err := f.service.Fetch("other@main"); err == nil || !strings.Contains(err.Error(), "names itself") {
		t.Errorf("a renamed plugin passed: %v", err)
	}
	if _, err := f.service.Fetch("linked@main"); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("a symlinked plugin passed: %v", err)
	}
}

func TestMarketplaceSourcesFailClosed(t *testing.T) {
	f := newFixture(t, nil)
	f.host.AddDir("/empty")
	if _, _, err := f.service.AddMarketplace("/empty"); err == nil || !strings.Contains(err.Error(), "no marketplace file") {
		t.Errorf("an empty directory: %v", err)
	}
	if _, _, err := f.service.AddMarketplace("nowhere"); err == nil {
		t.Error("a missing source passed")
	}
	if _, err := f.service.Fetch("nowhere"); err == nil {
		t.Error("a missing plugin source passed")
	}
	if _, err := f.service.Browse("none"); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Errorf("Browse: %v", err)
	}
}

func TestSplitListed(t *testing.T) {
	for spec, ok := range map[string]bool{"a@b": true, "git@github.com:o/r": false, "a": false, "A@b": false, "a@": false, "@b": false, "https://x/y@z": false} {
		if _, _, got := splitListed(spec); got != ok {
			t.Errorf("splitListed(%q) = %v", spec, got)
		}
	}
}

func TestAPluginFromAnotherOriginRecordsTheResolvedRevision(t *testing.T) {
	f := newFixture(t, nil)
	f.service.Origins = origin.Registry{"stub": stubOrigin{dir: "/src/hello"}}
	fetched, err := f.service.Fetch("stub:x")
	if err != nil || fetched.Resolved != "abc123" || fetched.Source != "stub:x#main" {
		t.Fatalf("Fetch = %+v, %v", fetched, err)
	}
	record, err := f.service.Commit(fetched, nil)
	if err != nil || record.Resolved != "abc123" {
		t.Errorf("Commit = %+v, %v", record, err)
	}
}

type stubOrigin struct{ dir string }

func (stubOrigin) Accepts(spec string) bool { return strings.HasPrefix(spec, "stub:") }
func (s stubOrigin) Fetch(spec string) (origin.Checkout, error) {
	return origin.Checkout{Dir: s.dir, Source: spec + "#main", Resolved: "abc123", Release: func() {}}, nil
}

func TestEveryFailureOfTheMachineStopsTheCommand(t *testing.T) {
	steps := map[string]func(f fixture) error{
		"install": func(f fixture) error {
			fetched, err := f.service.Fetch("/src/hello")
			if err != nil {
				return err
			}
			_, err = f.service.Commit(fetched, nil)
			return err
		},
		"add marketplace": func(f fixture) error { _, _, err := f.service.AddMarketplace("/market"); return err },
	}
	for name, step := range steps {
		for _, op := range []string{"lstat", "readdir", "read", "write", "mkdir", "lock", "rename", "removeall"} {
			f := newFixture(t, func(host *oshosttest.Fake) store.Files {
				return oshosttest.Faulty{Fake: host, Fail: oshosttest.FailOn(op)}
			})
			err := step(f)
			if err == nil {
				continue // the step never used this operation
			}
			if !errors.Is(err, oshosttest.ErrInjected) {
				t.Errorf("%s with %s failing: %v", name, op, err)
			}
		}
	}
}

func TestInstallRequiresTheMarketplaceItFetchedFrom(t *testing.T) {
	f := newFixture(t, nil)
	if _, _, err := f.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	fetched, err := f.service.Fetch("hello@main")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.service.RemoveMarketplace("main"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Commit(fetched, nil); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("Commit error = %v", err)
	}
	f.host.AddFile(storeDir+"/marketplaces.json", "{", 0o600)
	if _, err := f.service.Commit(fetched, nil); err == nil {
		t.Fatal("installed a plugin with an unreadable marketplace registry")
	}
}

func TestCorruptStoreFilesStopEveryCommand(t *testing.T) {
	f := newFixture(t, nil)
	f.host.AddFile(storeDir+"/lock.json", "{", 0o600).AddFile(storeDir+"/marketplaces.json", "{", 0o600)
	fetched, _ := f.service.Fetch("/src/hello")
	checks := map[string]error{
		"Commit":            func() error { _, err := f.service.Commit(fetched, nil); return err }(),
		"List":              func() error { _, err := f.service.List(); return err }(),
		"Remove":            f.service.Remove("hello"),
		"Load":              func() error { _, err := f.service.Load([]string{"hello"}); return err }(),
		"AddMarketplace":    func() error { _, _, err := f.service.AddMarketplace("/market"); return err }(),
		"Marketplaces":      func() error { _, err := f.service.Marketplaces(); return err }(),
		"Browse":            func() error { _, err := f.service.Browse("main"); return err }(),
		"RemoveMarketplace": f.service.RemoveMarketplace("main"),
		"Fetch listed":      func() error { _, err := f.service.Fetch("hello@main"); return err }(),
	}
	for name, err := range checks {
		if err == nil {
			t.Errorf("%s passed over a corrupt store", name)
		}
	}
}

func TestACorruptLockStopsRemoveMarketplaceAfterTheRegistryLoads(t *testing.T) {
	f := newFixture(t, nil)
	if _, _, err := f.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	f.host.AddFile(storeDir+"/lock.json", "{", 0o600)
	if err := f.service.RemoveMarketplace("main"); err == nil {
		t.Error("a corrupt lock passed")
	}
}

func TestFailuresOfASingleStepStopTheCommand(t *testing.T) {
	// A registered marketplace whose source vanished.
	f := newFixture(t, nil)
	if _, _, err := f.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	f.host.RemoveAll("/market")
	if _, err := f.service.Fetch("hello@main"); err == nil {
		t.Error("Fetch from a vanished marketplace passed")
	}
	if _, err := f.service.Browse("main"); err == nil {
		t.Error("Browse of a vanished marketplace passed")
	}

	// A listed plugin without a directory, and one with a broken manifest.
	g := newFixture(t, nil)
	g.host.AddFile("/market/.claude-plugin/marketplace.json", `{"name":"main","plugins":[{"name":"gone","source":"./plugins/gone"},{"name":"broken","source":"./plugins/broken"}]}`, 0o644).
		AddFile("/market/plugins/broken/plugin.json", "{", 0o644)
	if _, _, err := g.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	for _, spec := range []string{"gone@main", "broken@main"} {
		if _, err := g.service.Fetch(spec); err == nil {
			t.Errorf("Fetch(%s) passed", spec)
		}
	}

	// A lock file that cannot be written after the files were stored.
	h := newFixture(t, func(host *oshosttest.Fake) store.Files {
		return oshosttest.Faulty{Fake: host, Fail: func(op, p string) error {
			if op == "rename" && strings.HasSuffix(p, "lock.json") {
				return oshosttest.ErrInjected
			}
			return nil
		}}
	})
	fetched, _ := h.service.Fetch("/src/hello")
	if _, err := h.service.Commit(fetched, nil); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Commit: %v", err)
	}
	// A stored plugin whose lock record outlives the files of its manifest.
	i := newFixture(t, nil)
	record := install(t, i, "/src/hello")
	if err := i.service.Remove("hello"); err != nil {
		t.Fatal(err)
	}
	i.host.AddFile("/src/bare/skills/x/SKILL.md", "---\nname: x\ndescription: d\n---\n", 0o644)
	tree, err := source.ReadTree(i.host, "/src/bare")
	if err != nil {
		t.Fatal(err)
	}
	if err := i.service.Store.Update(func(edit store.Edit) error { return edit.Put(tree) }); err != nil {
		t.Fatal(err)
	}
	record.Name, record.Digest = "bare", tree.Digest()
	lock, _ := i.service.Store.Lock()
	if err := i.service.Store.Update(func(edit store.Edit) error { return edit.SaveLock(lock.With(record)) }); err != nil {
		t.Fatal(err)
	}
	if _, err := i.service.Load([]string{"bare"}); err == nil {
		t.Error("a stored plugin without a manifest passed")
	}
}

func TestRemoveFailsClosedWhenTheLockCannotBeWritten(t *testing.T) {
	f := newFixture(t, nil)
	install(t, f, "/src/hello")
	readonly, err := store.New(oshosttest.Faulty{Fake: f.host, Fail: oshosttest.FailOn("rename")}, storeDir)
	if err != nil {
		t.Fatal(err)
	}
	failing := Service{Store: readonly, Files: f.service.Files, Origins: f.service.Origins}
	if err := failing.Remove("hello"); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Remove: %v", err)
	}
}

func TestAListedPluginThatCannotBeReadStopsTheInstall(t *testing.T) {
	f := newFixture(t, func(host *oshosttest.Fake) store.Files {
		return oshosttest.Faulty{Fake: host, Fail: func(op, p string) error {
			if op == "readdir" && p == "/market/plugins/hello" {
				return oshosttest.ErrInjected
			}
			return nil
		}}
	})
	if _, _, err := f.service.AddMarketplace("/market"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Fetch("hello@main"); !errors.Is(err, oshosttest.ErrInjected) {
		t.Errorf("Fetch: %v", err)
	}
}
