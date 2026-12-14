package app

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
)

// Heading is one outline entry: its level (1..6), plain text title, and
// the document position of the heading block so a click can jump to it.
type Heading struct {
	Level int
	Text  string
	Pos   int
}

// DocFile is one open Markdown file: its path ("" for a new, unsaved
// document) and its live editor session.
type DocFile struct {
	Path    string
	Name    string
	Session *richeditor.Session
	// rev bumps on every editor transaction; drives outline + status.
	rev *core.Signal[int]
	// dirty is true when the in-memory Markdown differs from disk.
	dirty *core.Signal[bool]
	// source is the source-mode text (base/editor Value), kept in sync
	// with the rich session's Markdown() when switching modes.
	sourceText *core.Signal[string]
	savedMD    *core.Signal[string] // last Markdown written to disk
}

func newExtensions(cx *core.Scope) []richeditor.Extension {
	exts := richeditor.StarterKit(richeditor.StarterOptions{
		Link: richeditor.LinkOptions{Open: func(href string) { cx.OpenURL(href, nil) }},
	})
	exts = append(exts, richeditor.TableKit(richeditor.TableOptions{}))
	return exts
}

// NewDocSession builds an editor session from markdown text.
func NewDocSession(cx *core.Scope, markdown string) (*richeditor.Session, error) {
	return richeditor.NewSession(richeditor.SessionConfig{
		Extensions: newExtensions(cx),
		Markdown:   markdown,
	})
}

// Outline extracts headings from a document, in order. Positions are
// ProseMirror positions (the heading node's start + 1, its textblock
// content), which is where TextSelectionAt places the caret.
func Outline(doc *richeditor.Node) []Heading {
	var out []Heading
	if doc == nil {
		return out
	}
	doc.Descendants(func(n *richeditor.Node, pos int, _ *richeditor.Node, _ int) bool {
		if n.Type != nil && n.Type.Name == "heading" {
			level := 1
			if v := n.AttrNum("level"); v >= 1 && v <= 6 {
				level = int(v)
			}
			title := strings.TrimSpace(n.TextContent())
			if title == "" {
				title = "Untitled"
			}
			out = append(out, Heading{Level: level, Text: title, Pos: pos + 1})
		}
		return true
	})
	return out
}

// CharCount counts words and runes for the status bar.
func CharCount(md string) (words, runes int) {
	runes = len([]rune(md))
	words = len(strings.Fields(md))
	return
}

// welcomeMarkdown is the first-run document.
const welcomeMarkdown = `# Welcome to MarkNSGo

A **Typora-style** Markdown editor built with [NSGo](https://nsgo.dev), in Go.

- Write in **rich mode** — headings, lists, tables and code render as you type.
- Switch to **source mode** (the code icon in the toolbar) to edit raw Markdown.
- Open a folder on the left to browse your notes; the outline follows your headings.

## Getting started

1. **Open file** or **Open folder** from the file pane.
2. Pick a font and size in Settings (the gear, top right); dark mode follows your system.
3. Everything saves beside the app in a portable build — no cloud, no account.

> Tip: `#` + space makes a heading, `-` a list, `> ` a quote. Paste Markdown and it parses.

| Key | Action |
| --- | --- |
| Ctrl/Cmd+S | Save |
| Ctrl/Cmd+O | Open file |

```go
session, _ := richeditor.NewSession(richeditor.SessionConfig{Markdown: text})
```

- [x] Rich editing
- [ ] Your turn — open a .md file
`
