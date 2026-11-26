// Package loader reads bundles, families and schema directories through the
// file-system port into the values the core takes. It skips hidden entries and
// lists symbolic links instead of following them, so a result depends only on
// the files inside the directory it reads.
package loader

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/fs"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
)

// The tiers of a schema source.
const (
	// Added holds the schema directories a caller names; they win over the
	// defaults.
	Added = 0
	// Default holds the schema directories that ship with the skills.
	Default = 1
)

// RoadmapFile is the name of the roadmap of a family.
const RoadmapFile = "roadmap.md"

// text decodes bytes as UTF-8, replacing each invalid byte with U+FFFD.
func text(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}
	var b strings.Builder
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.Write(data[:size])
		}
		data = data[size:]
	}
	return b.String()
}

// Bundle reads every markdown file of the bundle at root.
func Bundle(fsys fs.Reader, root string) (okf.Source, error) {
	var source okf.Source
	pending := []string{""}
	for len(pending) > 0 {
		directory := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		source.Directories = append(source.Directories, directory)
		entries, err := fsys.ReadDir(path.Join(root, directory))
		if err != nil {
			return okf.Source{}, fmt.Errorf("read bundle directory %s: %w", path.Join(root, directory), err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name, ".") {
				continue
			}
			relative := path.Join(directory, entry.Name)
			switch {
			case entry.IsLink:
				source.Links = append(source.Links, relative)
			case entry.IsDir:
				pending = append(pending, relative)
			case strings.HasSuffix(entry.Name, ".md"):
				data, err := fsys.ReadFile(path.Join(root, relative))
				if err != nil {
					return okf.Source{}, fmt.Errorf("read bundle file %s: %w", path.Join(root, relative), err)
				}
				source.Files = append(source.Files, okf.File{Path: relative, Text: text(data)})
			}
		}
	}
	return source, nil
}

// Roadmap reads the roadmap.md file of the family at root.
func Roadmap(fsys fs.Reader, root string) (okf.File, error) {
	data, err := fsys.ReadFile(path.Join(root, RoadmapFile))
	if err != nil {
		return okf.File{}, fmt.Errorf("read roadmap %s: %w", path.Join(root, RoadmapFile), err)
	}
	return okf.File{Path: RoadmapFile, Text: text(data)}, nil
}

// Family returns the bundles of the family at root in name order, and false
// when root is no family. A family holds roadmap.md, no plan.md and no log/
// directory; its bundles are the child directories that hold log/, because
// every bundle starts with an Initialization entry there.
func Family(fsys fs.Reader, root string) ([]string, bool, error) {
	entries, err := fsys.ReadDir(root)
	if err != nil {
		return nil, false, fmt.Errorf("read directory %s: %w", root, err)
	}
	names := map[string]fs.Entry{}
	for _, entry := range entries {
		names[entry.Name] = entry
	}
	roadmap, hasRoadmap := names[RoadmapFile]
	_, hasPlan := names["plan.md"]
	log, hasLog := names["log"]
	if !hasRoadmap || roadmap.IsDir || roadmap.IsLink || hasPlan || (hasLog && log.IsDir) {
		return nil, false, nil
	}
	var members []string
	for _, entry := range entries {
		if !entry.IsDir || strings.HasPrefix(entry.Name, ".") {
			continue
		}
		inner, err := fsys.ReadDir(path.Join(root, entry.Name))
		if err != nil {
			return nil, false, fmt.Errorf("read directory %s: %w", path.Join(root, entry.Name), err)
		}
		for _, child := range inner {
			if child.Name == "log" && child.IsDir {
				members = append(members, entry.Name)
				break
			}
		}
	}
	sort.Slice(members, func(i, j int) bool { return ecma.Less(members[i], members[j]) })
	return members, true, nil
}

// SkillSchemaDirectories returns the assets/schemas directory of every skill
// in a skills directory, so the schema of an owner skill needs no
// registration.
func SkillSchemaDirectories(fsys fs.Reader, skills string) ([]string, error) {
	entries, err := fsys.ReadDir(skills)
	if err != nil {
		return nil, fmt.Errorf("read skills directory %s: %w", skills, err)
	}
	var found []string
	for _, entry := range entries {
		if !entry.IsDir || strings.HasPrefix(entry.Name, ".") {
			continue
		}
		directory := path.Join(skills, entry.Name, "assets", "schemas")
		info, err := fsys.Stat(directory)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return nil, fmt.Errorf("stat %s: %w", directory, err)
		case info.IsDir:
			found = append(found, directory)
		}
	}
	sort.Slice(found, func(i, j int) bool { return ecma.Less(found[i], found[j]) })
	return found, nil
}

// Schemas reads the *.schema.json files of each directory at a tier, in name
// order within a directory. A link counts when it leads to a file.
func Schemas(fsys fs.Reader, directories []string, tier int) ([]schema.Source, error) {
	var sources []schema.Source
	for _, directory := range directories {
		entries, err := fsys.ReadDir(directory)
		if err != nil {
			return nil, fmt.Errorf("read schema directory %s: %w", directory, err)
		}
		sort.Slice(entries, func(i, j int) bool { return ecma.Less(entries[i].Name, entries[j].Name) })
		for _, entry := range entries {
			if entry.IsDir || !strings.HasSuffix(entry.Name, ".schema.json") {
				continue
			}
			file := path.Join(directory, entry.Name)
			if entry.IsLink {
				if info, err := fsys.Stat(file); err != nil || info.IsDir {
					continue
				}
			}
			data, err := fsys.ReadFile(file)
			if err != nil {
				return nil, fmt.Errorf("read schema %s: %w", file, err)
			}
			sources = append(sources, schema.Source{File: file, Text: text(data), Tier: tier})
		}
	}
	return sources, nil
}
