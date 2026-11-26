package serve

import (
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/snapshot"
)

// filePolicy makes a file inert even when a browser opens it as a document in
// the viewer's origin: no script runs in a sandbox without allow-scripts, and
// nothing loads.
const filePolicy = "default-src 'none'; sandbox"

// fileTypes are the media types of the diagram files a page shows or links;
// any other file is served as bytes.
var fileTypes = map[string]string{
	".svg":  "image/svg+xml",
	".png":  "image/png",
	".puml": "text/plain; charset=utf-8",
	".dot":  "text/plain; charset=utf-8",
}

// FileURL is the URL path of the file name in the diagrams directory of the
// bundle.
func FileURL(b snapshot.Bundle, name string) string {
	return FilesPath + path.Join(url.PathEscape(b.Name), snapshot.DiagramsDirectory, url.PathEscape(name))
}

// Image reports whether the server serves the file name with the media type
// of an image, so that a page can show it in an img element; any other file
// is only a download.
func Image(name string) bool {
	return strings.HasPrefix(fileTypes[strings.ToLower(path.Ext(name))], "image/")
}

// file serves a regular file directly inside the diagrams directory of a
// bundle of the latest Snapshot, the bundle by its member name in a family,
// and refuses any other file and every link on the way to it.
func (h handler) file(w http.ResponseWriter, rest string) {
	latest, _ := h.live.current()
	name, member := rest, ""
	if latest.snapshot.Family != nil {
		member, name, _ = strings.Cut(rest, "/")
	}
	name, inDiagrams := strings.CutPrefix(name, snapshot.DiagramsDirectory+"/")
	b, found := latest.bundle(member)
	if !inDiagrams || !found || !plainName(name) {
		refuse(w, http.StatusNotFound)
		return
	}
	data, ok := h.read(latest.snapshot.Family != nil, filepath.FromSlash(b.Path), name)
	if !ok {
		refuse(w, http.StatusNotFound)
		return
	}
	header := w.Header()
	header.Set("Content-Security-Policy", filePolicy)
	header.Set("Content-Disposition", "attachment")
	if media, known := fileTypes[strings.ToLower(path.Ext(name))]; known {
		header.Set("Content-Type", media)
	} else {
		header.Set("Content-Type", "application/octet-stream")
	}
	_, _ = w.Write(data)
}

// read returns the file name of the diagrams directory of the bundle at root
// when no directory below the served directory on the way to it is a link,
// and the file is regular. The member directory of a family is checked too,
// because the family, not the member, is the directory the person named.
func (h handler) read(member bool, root, name string) ([]byte, bool) {
	directories := []string{filepath.Join(root, snapshot.DiagramsDirectory)}
	if member {
		directories = append([]string{root}, directories...)
	}
	for _, directory := range directories {
		info, err := h.host.Lstat(directory)
		if err != nil || !info.IsDir() {
			return nil, false
		}
	}
	file := filepath.Join(root, snapshot.DiagramsDirectory, name)
	info, err := h.host.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	data, err := h.host.ReadFile(file)
	return data, err == nil
}

// plainName reports a name of one path element that names no directory, no
// device and, on Windows, no alternate data stream.
func plainName(name string) bool {
	return filepath.IsLocal(name) && name != "." && !strings.ContainsAny(name, "/\\:\x00")
}
