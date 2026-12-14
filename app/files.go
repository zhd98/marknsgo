package app

import (
	"io/fs"
	"sort"
	"strings"
)

// FileEntry is one row in the file pane tree.
type FileEntry struct {
	Name  string // display name
	Path  string // absolute path (desktop) or slash path inside the picked folder (mobile/web)
	Dir   bool
	Depth int
}

// IsMarkdownName reports whether name looks like a Markdown/text file.
func IsMarkdownName(name string) bool {
	lower := strings.ToLower(name)
	for _, ext := range []string{".md", ".markdown", ".mdown", ".mkd", ".txt"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// WalkMarkdown collects Markdown files under root (via fsys), depth
// first, directories before files, skipping hidden entries. The walk
// is bounded so a huge folder cannot wedge the pane.
func WalkMarkdown(fsys fs.FS, root string) []FileEntry {
	const maxEntries = 5000
	var out []FileEntry
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if len(out) >= maxEntries {
			return
		}
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			return
		}
		// Directories first, then files, each alphabetical.
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].IsDir() != entries[j].IsDir() {
				return entries[i].IsDir()
			}
			return entries[i].Name() < entries[j].Name()
		})
		for _, e := range entries {
			if len(out) >= maxEntries {
				return
			}
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			rel := name
			if dir != "." && dir != "" {
				rel = dir + "/" + name
			}
			if e.IsDir() {
				out = append(out, FileEntry{Name: name, Path: rel, Dir: true, Depth: depth})
				walk(rel, depth+1)
			} else if IsMarkdownName(name) {
				out = append(out, FileEntry{Name: name, Path: rel, Depth: depth})
			}
		}
	}
	walk(root, 0)
	return out
}

// DisplayName returns the base name of a slash path.
func DisplayName(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}
