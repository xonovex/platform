// Package plugin installs, lists and removes the plugins and the marketplaces of
// a plugin store. It reaches the store through the store library and the sources
// through the origin axis, so a unit test runs on in-memory doubles.
package plugin

import (
	"errors"
	"fmt"
	"path"
	"reflect"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/artifact/source"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	origin "github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/origin/shared"
)

// Service installs, lists and removes plugins and marketplaces of one store.
type Service struct {
	Store   store.Store
	Files   source.Files
	Origins origin.Registry
}

// Fetched is a plugin fetched from its source and not yet installed. The caller
// shows it to the user, who then approves its digest.
type Fetched struct {
	Manifest          plugin.Manifest
	Capabilities      []plugin.Capability
	Digest            string
	FileCount         int
	Source            string
	Marketplace       string
	Resolved          string
	tree              artifact.Tree
	marketplaceSource string
}

// splitListed separates name@marketplace. A spec whose parts are not both
// kebab-case names, such as user@host:path, is a source and not a listing.
func splitListed(spec string) (name, marketplace string, ok bool) {
	name, marketplace, found := strings.Cut(spec, "@")
	if !found || !artifact.ValidName(name) || !artifact.ValidName(marketplace) {
		return "", "", false
	}
	return name, marketplace, true
}

// Fetch reads the plugin named by spec: name@marketplace for a plugin a
// registered marketplace lists, otherwise a directory or a repository that is the
// plugin itself. Nothing is installed.
func (s Service) Fetch(spec string) (Fetched, error) {
	if name, marketplace, ok := splitListed(spec); ok {
		return s.fetchListed(name, marketplace)
	}
	checkout, err := s.checkout(spec)
	if err != nil {
		return Fetched{}, err
	}
	defer checkout.Release()
	tree, err := source.ReadTree(s.Files, checkout.Dir)
	if err != nil {
		return Fetched{}, err
	}
	return describe(tree, checkout, "")
}

func (s Service) fetchListed(name, marketplace string) (Fetched, error) {
	registry, err := s.Store.Registry()
	if err != nil {
		return Fetched{}, err
	}
	registered, ok := registry.Find(marketplace)
	if !ok {
		return Fetched{}, fmt.Errorf("marketplace %q is not registered; add it with `agent-launch marketplace add <source>`", marketplace)
	}
	checkout, listing, err := s.fetchMarketplace(registered.Source)
	if err != nil {
		return Fetched{}, err
	}
	defer checkout.Release()
	entry, ok := listing.Find(name)
	if !ok {
		return Fetched{}, fmt.Errorf("marketplace %q lists no plugin %q", marketplace, name)
	}
	relative, err := entry.Path()
	if err != nil {
		return Fetched{}, err
	}
	if err := source.CheckNoSymlinks(s.Files, checkout.Dir, relative); err != nil {
		return Fetched{}, err
	}
	tree, err := source.ReadTree(s.Files, path.Join(checkout.Dir, relative))
	if err != nil {
		return Fetched{}, err
	}
	fetched, err := describe(tree, checkout, marketplace)
	if err != nil {
		return Fetched{}, err
	}
	if fetched.Manifest.Name != name {
		return Fetched{}, fmt.Errorf("marketplace %q lists %q, but the plugin names itself %q", marketplace, name, fetched.Manifest.Name)
	}
	fetched.marketplaceSource = registered.Source
	return fetched, nil
}

// checkout makes the source named by spec available through its origin.
func (s Service) checkout(spec string) (origin.Checkout, error) {
	selected, err := s.Origins.Select(spec)
	if err != nil {
		return origin.Checkout{}, err
	}
	return selected.Fetch(spec)
}

// fetchMarketplace fetches a marketplace and reads its listing. The caller
// releases the checkout.
func (s Service) fetchMarketplace(spec string) (origin.Checkout, plugin.Marketplace, error) {
	checkout, err := s.checkout(spec)
	if err != nil {
		return origin.Checkout{}, plugin.Marketplace{}, err
	}
	files, err := source.ReadFiles(s.Files, checkout.Dir, plugin.MarketplacePaths())
	if err == nil {
		var listing plugin.Marketplace
		if listing, err = plugin.ReadMarketplace(files); err == nil {
			return checkout, listing, nil
		}
	}
	checkout.Release()
	return origin.Checkout{}, plugin.Marketplace{}, err
}

func describe(tree artifact.Tree, checkout origin.Checkout, marketplace string) (Fetched, error) {
	manifest, err := plugin.ReadManifest(tree)
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{
		Manifest:     manifest,
		Capabilities: plugin.Detect(tree, manifest),
		Digest:       tree.Digest(),
		FileCount:    len(tree),
		Source:       checkout.Source,
		Marketplace:  marketplace,
		Resolved:     checkout.Resolved,
		tree:         tree,
	}, nil
}

// Commit installs a fetched plugin whose digest the user approved through the
// trust gate. It fails closed unless the user granted every capability the
// plugin carries and installed every dependency before. A plugin of the same name is replaced, and the files of the
// old version are removed when no other plugin uses them.
func (s Service) Commit(fetched Fetched, allow []plugin.Capability) (plugin.Locked, error) {
	if err := plugin.Authorize(fetched.Capabilities, allow); err != nil {
		return plugin.Locked{}, err
	}
	var installed plugin.Locked
	err := s.Store.Update(func(edit store.Edit) error {
		var err error
		installed, err = installFetched(edit, fetched)
		return err
	})
	return installed, err
}

func installFetched(edit store.Edit, fetched Fetched) (plugin.Locked, error) {
	if fetched.Marketplace != "" {
		registry, err := edit.Registry()
		if err != nil {
			return plugin.Locked{}, err
		}
		registered, ok := registry.Find(fetched.Marketplace)
		if !ok || registered.Source != fetched.marketplaceSource {
			return plugin.Locked{}, fmt.Errorf("marketplace %q changed since the plugin was fetched", fetched.Marketplace)
		}
	}
	lock, err := edit.Lock()
	if err != nil {
		return plugin.Locked{}, err
	}
	for _, dependency := range fetched.Manifest.Dependencies {
		if _, ok := lock.Find(dependency); !ok {
			return plugin.Locked{}, fmt.Errorf("plugin %q depends on %q, which is not installed; install it first", fetched.Manifest.Name, dependency)
		}
	}
	record := plugin.Locked{
		Name:         fetched.Manifest.Name,
		Version:      fetched.Manifest.Version,
		Source:       fetched.Source,
		Marketplace:  fetched.Marketplace,
		Resolved:     fetched.Resolved,
		Digest:       fetched.Digest,
		Grants:       capabilityNames(fetched.Capabilities),
		Dependencies: fetched.Manifest.Dependencies,
	}
	previous, replaced := lock.Find(record.Name)
	next := lock.With(record)
	if _, err := next.Closure([]string{record.Name}); err != nil {
		return plugin.Locked{}, err
	}
	if err := edit.Put(fetched.tree); err != nil {
		return plugin.Locked{}, err
	}
	if err := edit.SaveLock(next); err != nil {
		return plugin.Locked{}, err
	}
	if replaced && previous.Digest != record.Digest {
		return record, collect(edit, next, previous.Digest)
	}
	return record, nil
}

// collect removes the stored files of digest when no plugin of lock uses them.
func collect(edit store.Edit, lock plugin.Lock, digest string) error {
	for _, record := range lock.Plugins {
		if record.Digest == digest {
			return nil
		}
	}
	return edit.Delete(digest)
}

// List returns the installed plugins.
func (s Service) List() ([]plugin.Locked, error) {
	lock, err := s.Store.Lock()
	if err != nil {
		return nil, err
	}
	return lock.Plugins, nil
}

// Remove uninstalls a plugin. It fails closed while another plugin depends on it.
func (s Service) Remove(name string) error {
	return s.Store.Update(func(edit store.Edit) error {
		lock, err := edit.Lock()
		if err != nil {
			return err
		}
		record, ok := lock.Find(name)
		if !ok {
			return fmt.Errorf("plugin %q is not installed", name)
		}
		if dependents := lock.Dependents(name); len(dependents) > 0 {
			return fmt.Errorf("plugin %q is a dependency of %s; remove those first", name, strings.Join(dependents, ", "))
		}
		next, _ := lock.Without(name)
		if err := edit.SaveLock(next); err != nil {
			return err
		}
		return collect(edit, next, record.Digest)
	})
}

// Loaded pairs the artifacts of installed plugins with the records verified
// while reading them.
type Loaded struct {
	Artifacts artifact.Set
	Plugins   []plugin.Locked
}

// Load verifies the artifacts of the named plugins and their dependencies
// against records from one read of the lock.
func (s Service) Load(names []string) (Loaded, error) {
	lock, err := s.Store.Lock()
	if err != nil {
		return Loaded{}, err
	}
	loaded, err := s.load(lock, names)
	if err == nil {
		return loaded, nil
	}
	// A writer can replace the lock and remove the old tree during load.
	next, readErr := s.Store.Lock()
	if readErr != nil {
		return Loaded{}, errors.Join(err, readErr)
	}
	if reflect.DeepEqual(next, lock) {
		return Loaded{}, err
	}
	return s.load(next, names)
}

func (s Service) load(lock plugin.Lock, names []string) (Loaded, error) {
	closure, err := lock.Closure(names)
	if err != nil {
		return Loaded{}, err
	}
	sets := make([]artifact.Set, 0, len(closure))
	for _, record := range closure {
		set, err := s.loadPlugin(record)
		if err != nil {
			return Loaded{}, fmt.Errorf("plugin %q: %w", record.Name, err)
		}
		sets = append(sets, set)
	}
	merged, err := artifact.Merge(sets...)
	if err != nil {
		return Loaded{}, err
	}
	return Loaded{Artifacts: merged, Plugins: closure}, nil
}

func (s Service) loadPlugin(record plugin.Locked) (artifact.Set, error) {
	tree, err := s.Store.Get(record.Digest)
	if err != nil {
		return artifact.Set{}, err
	}
	manifest, err := plugin.ReadManifest(tree)
	if err != nil {
		return artifact.Set{}, err
	}
	if manifest.Name != record.Name {
		return artifact.Set{}, fmt.Errorf("the stored files name the plugin %q", manifest.Name)
	}
	// DecodeLock already validated every grant.
	granted := make([]plugin.Capability, len(record.Grants))
	for index, grant := range record.Grants {
		granted[index] = plugin.Capability(grant)
	}
	if err := plugin.Authorize(plugin.Detect(tree, manifest), granted); err != nil {
		return artifact.Set{}, err
	}
	return artifact.FromTree(record.Name, tree)
}

// AddMarketplace registers the marketplace at spec under the name its listing
// gives it, and returns the listing.
func (s Service) AddMarketplace(spec string) (plugin.Source, plugin.Marketplace, error) {
	checkout, listing, err := s.fetchMarketplace(spec)
	if err != nil {
		return plugin.Source{}, plugin.Marketplace{}, err
	}
	defer checkout.Release()
	registered := plugin.Source{Name: listing.Name, Source: checkout.Source}
	if err := s.Store.Update(func(edit store.Edit) error {
		registry, err := edit.Registry()
		if err != nil {
			return err
		}
		return edit.SaveRegistry(registry.With(registered))
	}); err != nil {
		return plugin.Source{}, plugin.Marketplace{}, err
	}
	return registered, listing, nil
}

// Marketplaces returns the registered marketplaces.
func (s Service) Marketplaces() ([]plugin.Source, error) {
	registry, err := s.Store.Registry()
	if err != nil {
		return nil, err
	}
	return registry.Marketplaces, nil
}

// Browse fetches a registered marketplace and returns its listing.
func (s Service) Browse(name string) (plugin.Marketplace, error) {
	registry, err := s.Store.Registry()
	if err != nil {
		return plugin.Marketplace{}, err
	}
	registered, ok := registry.Find(name)
	if !ok {
		return plugin.Marketplace{}, fmt.Errorf("marketplace %q is not registered", name)
	}
	checkout, listing, err := s.fetchMarketplace(registered.Source)
	if err != nil {
		return plugin.Marketplace{}, err
	}
	checkout.Release()
	return listing, nil
}

// RemoveMarketplace unregisters a marketplace. It fails closed while an installed
// plugin came from it.
func (s Service) RemoveMarketplace(name string) error {
	return s.Store.Update(func(edit store.Edit) error {
		registry, err := edit.Registry()
		if err != nil {
			return err
		}
		next, ok := registry.Without(name)
		if !ok {
			return fmt.Errorf("marketplace %q is not registered", name)
		}
		lock, err := edit.Lock()
		if err != nil {
			return err
		}
		var installed []string
		for _, record := range lock.Plugins {
			if record.Marketplace == name {
				installed = append(installed, record.Name)
			}
		}
		if len(installed) > 0 {
			return fmt.Errorf("marketplace %q is the source of %s; remove those plugins first", name, strings.Join(installed, ", "))
		}
		return edit.SaveRegistry(next)
	})
}

func capabilityNames(capabilities []plugin.Capability) []string {
	names := make([]string, len(capabilities))
	for index, capability := range capabilities {
		names[index] = string(capability)
	}
	return names
}
