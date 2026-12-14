// Package app is the marknsgo application: a three-pane Typora-style
// Markdown editor (files | outline | edit) on the NSGo rich text editor.
package app

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	uirich "github.com/nsgo-dev/nsgo/ui/richeditor"
)

// version is injected at build time by CI (-ldflags -X marknsgo/app.version=...).
var version = "0.1.0-dev"

func settingsEqual(a, b Settings) bool { return reflect.DeepEqual(a, b) }
func entriesEqual(a, b []FileEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// AppState is the whole editor's state, created once per app run.
type AppState struct {
	cx  *core.Scope
	dir string // storage dir (portable-aware)

	settings     *core.Signal[Settings]
	doc          *DocFile
	rev          *core.Signal[int] // bumps on any editor change
	fileQuery    *core.Signal[string]
	folderName   *core.Signal[string]    // opened folder display name
	folderToken  *core.Signal[string]    // persisted directory token, if any
	folderPath   *core.Signal[string]    // absolute path when on disk
	entries      *core.Signal[[]FileEntry]
	activeEntry  *core.Signal[string] // Path of the entry being edited
	status       *core.Signal[string]
	settingsOpen *core.Signal[bool]
}

func newState(cx *core.Scope) *AppState {
	dir := storageDir()
	s := &AppState{
		cx:           cx,
		dir:          dir,
		settings:     core.NewSignalFunc(cx, LoadSettings(dir), settingsEqual),
		rev:          core.NewSignal(cx, 0),
		fileQuery:    core.NewSignal(cx, ""),
		folderName:   core.NewSignal(cx, ""),
		folderToken:  core.NewSignal(cx, ""),
		folderPath:   core.NewSignal(cx, ""),
		entries:      core.NewSignalFunc(cx, []FileEntry{}, entriesEqual),
		activeEntry:  core.NewSignal(cx, ""),
		status:       core.NewSignal(cx, ""),
		settingsOpen: core.NewSignal(cx, false),
	}
	s.openWelcome()
	return s
}

func (s *AppState) openWelcome() {
	sess, err := NewDocSession(s.cx, welcomeMarkdown)
	if err != nil {
		s.status.Set("Failed to start editor: " + err.Error())
		return
	}
	s.doc = &DocFile{
		Name:       "Welcome.md",
		Session:    sess,
		rev:        core.NewSignal(s.cx, 0),
		dirty:      core.NewSignal(s.cx, false),
		sourceText: core.NewSignal(s.cx, sess.Markdown()),
		savedMD:    core.NewSignal(s.cx, sess.Markdown()),
	}
	s.subscribe(sess)
}

func (s *AppState) subscribe(sess *richeditor.Session) {
	stop := sess.Subscribe(func(*richeditor.State, []*richeditor.Transaction) {
		s.rev.Update(func(n int) int { return n + 1 })
		if s.doc != nil && s.doc.dirty != nil && !s.doc.dirty.Get() {
			s.doc.dirty.Set(true)
		}
		// Auto-save after edits when enabled and the doc has a home.
		if s.settings.Get().AutoSave && s.doc != nil && s.doc.Path != "" {
			s.saveDoc(false)
		}
	})
	s.cx.Cleanup(stop)
}

// --- document switching -------------------------------------------------

func (s *AppState) loadMarkdown(name, path, text string) {
	sess, err := NewDocSession(s.cx, text)
	if err != nil {
		s.status.Set("Cannot parse Markdown: " + err.Error())
		return
	}
	s.doc = &DocFile{
		Name:       name,
		Path:       path,
		Session:    sess,
		rev:        core.NewSignal(s.cx, 0),
		dirty:      core.NewSignal(s.cx, false),
		sourceText: core.NewSignal(s.cx, text),
		savedMD:    core.NewSignal(s.cx, text),
	}
	s.subscribe(sess)
	s.activeEntry.Set(path)
	s.status.Set("Opened " + name)
}

func (s *AppState) newDocument() {
	s.loadMarkdown("Untitled.md", "", "")
	s.doc.Name = "Untitled.md"
	s.status.Set("New document — Save to choose a location")
}

// saveDoc writes the current document to its Path, or asks where via the
// system save dialog when ask is true or Path is empty. Errors surface
// in the status bar; the file is left untouched on failure.
func (s *AppState) saveDoc(ask bool) {
	if s.doc == nil || s.doc.Session == nil {
		return
	}
	md := s.doc.Session.Markdown()
	if s.settings.Get().SourceMode {
		md = s.doc.sourceText.Get()
	}
	if s.doc.Path != "" && !ask {
		if err := os.WriteFile(s.doc.Path, []byte(md), 0o644); err != nil {
			s.status.Set("Save failed: " + err.Error())
			return
		}
		s.doc.savedMD.Set(md)
		s.doc.dirty.Set(false)
		s.status.Set("Saved " + s.doc.Name)
		return
	}
	s.cx.SaveFile(core.SaveOptions{
		Name:  s.doc.Name,
		MIME:  "text/markdown",
		Data:  []byte(md),
		Start: s.settings.Get().LastFolder,
	}, func(saved bool, path string, err error) {
		if err != nil {
			s.status.Set("Save failed: " + err.Error())
			return
		}
		if !saved {
			return
		}
		s.doc.Path = path
		s.doc.Name = DisplayName(strings.ReplaceAll(path, "\\", "/"))
		s.doc.savedMD.Set(md)
		s.doc.dirty.Set(false)
		s.rememberRecent()
		s.status.Set("Saved " + s.doc.Name)
	})
}

func (s *AppState) rememberRecent() {
	if s.doc == nil || s.doc.Path == "" {
		return
	}
	st := s.settings.Get()
	rec := RecentFile{Path: s.doc.Path, Name: s.doc.Name}
	out := []RecentFile{rec}
	for _, r := range st.Recent {
		if r.Path != rec.Path {
			out = append(out, r)
		}
	}
	if len(out) > 12 {
		out = out[:12]
	}
	st.Recent = out
	if filepath.IsAbs(s.doc.Path) {
		st.LastFolder = filepath.Dir(s.doc.Path)
	}
	s.settings.Set(st)
	_ = SaveSettings(s.dir, st)
	s.cx.AddRecentFile(s.doc.Path)
}

// --- file opening -------------------------------------------------------

func (s *AppState) openFileDialog() {
	s.cx.PickFiles(core.PickFilesOptions{
		Types:     []string{".md", ".markdown", ".mdown", ".mkd", ".txt"},
		TypesName: "Markdown",
		Title:     "Open Markdown file",
		Button:    "Open",
		Start:     s.settings.Get().LastFolder,
	}, func(files []core.File, err error) {
		if err != nil {
			s.status.Set("Open failed: " + err.Error())
			return
		}
		if len(files) == 0 {
			return
		}
		f := files[0]
		rc, err := f.Open()
		if err != nil {
			s.status.Set("Open failed: " + err.Error())
			return
		}
		defer rc.Close()
		buf := make([]byte, 0, 64<<10)
		tmp := make([]byte, 32<<10)
		for {
			n, rerr := rc.Read(tmp)
			buf = append(buf, tmp[:n]...)
			if rerr != nil {
				break
			}
		}
		name := f.Name
		if name == "" {
			name = DisplayName(strings.ReplaceAll(f.Path, "\\", "/"))
		}
		s.loadMarkdown(name, f.Path, string(buf))
		s.rememberRecent()
	})
}

func (s *AppState) openFolderDialog() {
	s.cx.PickDirectories(core.PickDirectoriesOptions{
		Title:   "Open folder",
		Button:  "Open folder",
		Start:   s.settings.Get().LastFolder,
		Persist: true,
		Write:   true,
	}, func(dirs []core.Directory, err error) {
		if err != nil {
			s.status.Set("Open folder failed: " + err.Error())
			return
		}
		if len(dirs) == 0 {
			return
		}
		s.loadFolder(dirs[0])
	})
}

func (s *AppState) loadFolder(d core.Directory) {
	name := d.Name
	if name == "" {
		name = strings.ReplaceAll(d.Path, "\\", "/")
	}
	s.folderName.Set(name)
	s.folderToken.Set(d.Token)
	s.folderPath.Set(d.Path)
	entries := WalkMarkdown(FSOrDir(d, d.Path), ".")
	s.entries.Set(entries)
	s.status.Set(fmt.Sprintf("Opened folder %s — %d Markdown files", name, len(entries)))
	// Open the first Markdown file when nothing is loaded from disk yet.
	if s.doc.Path == "" {
		for _, e := range entries {
			if !e.Dir {
				s.openEntry(e, d)
				break
			}
		}
	}
}

func (s *AppState) openEntry(e FileEntry, d core.Directory) {
	raw, err := fs.ReadFile(FSOrDir(d, d.Path), e.Path)
	if err != nil {
		s.status.Set("Open failed: " + err.Error())
		return
	}
	path := e.Path
	if d.Path != "" {
		path = filepath.Join(d.Path, filepath.FromSlash(e.Path))
	}
	s.loadMarkdown(e.Name, path, string(raw))
	s.rememberRecent()
}

// jumpTo moves the rich editor's caret to a document position and
// scrolls it into view (best effort via Ref when available).
func (s *AppState) jumpTo(pos int) {
	if s.doc == nil || s.doc.Session == nil {
		return
	}
	st := s.doc.Session.State()
	if st == nil || st.Doc == nil {
		return
	}
	if pos < 0 {
		pos = 0
	}
	if size := st.Doc.NodeSize(); pos > size {
		pos = size
	}
	sel := richeditor.TextSelectionAt(st.Doc, pos, pos)
	tr := st.Tr()
	tr.SetSelection(sel)
	_ = s.doc.Session.Apply(tr)
	s.doc.Session.Focus()
}

// --- root view ----------------------------------------------------------

// Root builds the three-pane editor. It is the view nsgo.Run shows.
func Root(cx *core.Scope) core.Node {
	s := newState(cx)
	return s.rootView(cx)
}

func (s *AppState) rootView(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width: core.Pct(100), Height: core.Pct(100),
				Background: colors.Background(), Color: colors.Text(),
				Direction: core.Column,
			}
		},
		Children: []core.Node{
			s.toolbar(cx),
			core.View{
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Row},
				Children: []core.Node{
					core.Show{When: func() bool { return s.settings.Get().ShowFiles }, Then: func(*core.Scope) core.Node { return s.filePane(cx) }},
					core.Show{When: func() bool { return s.settings.Get().ShowOutline }, Then: func(*core.Scope) core.Node { return s.outlinePane(cx) }},
					s.editorPane(cx),
				},
			},
			s.statusBar(cx),
			core.Show{When: func() bool { return s.settingsOpen.Get() }, Then: func(*core.Scope) core.Node { return s.settingsPanel(cx) }},
		},
	}
}

func (s *AppState) toolbar(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	st := func() core.Style {
		return core.Style{
			Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(),
			Padding: core.Symmetric(6, 8), Gap: 4, Direction: core.Row, AlignItems: core.AlignCenter,
		}
	}
	revButton := func(name string, args richeditor.Attrs, icon func() *core.SVG, label string) core.Node {
		return ui.IconButton{Icon: icon, Label: label, Size: 30,
			Disabled: func() bool {
				s.rev.Get()
				if s.doc == nil || s.doc.Session == nil {
					return true
				}
				return !s.doc.Session.CanNamed(name, args)
			},
			OnPress: func() {
				if s.doc != nil && s.doc.Session != nil {
					s.doc.Session.RunNamed(name, args)
					s.doc.Session.Focus()
				}
			}}
	}
	return core.View{StyleFunc: st, Children: []core.Node{
		ui.IconButton{Icon: lucide.FolderOpen, Label: "Open folder", Size: 30, OnPress: s.openFolderDialog},
		ui.IconButton{Icon: lucide.FileText, Label: "Open Markdown file", Size: 30, OnPress: s.openFileDialog},
		ui.IconButton{Icon: lucide.FilePlus, Label: "New document", Size: 30, OnPress: s.newDocument},
		ui.IconButton{Icon: lucide.Save, Label: "Save", Size: 30, OnPress: func() { s.saveDoc(false) }},
		core.View{Style: core.Style{Width: core.Pt(1), Height: core.Pt(20), Background: colors.Border(), Margin: core.Symmetric(0, 4)}},
		revButton("toggleBold", nil, lucide.Bold, "Bold"),
		revButton("toggleItalic", nil, lucide.Italic, "Italic"),
		revButton("toggleStrike", nil, lucide.Strikethrough, "Strikethrough"),
		revButton("toggleCode", nil, lucide.Code, "Inline code"),
		revButton("toggleHeading", richeditor.Attrs{"level": 1}, lucide.Heading1, "Heading 1"),
		revButton("toggleHeading", richeditor.Attrs{"level": 2}, lucide.Heading2, "Heading 2"),
		revButton("toggleBulletList", nil, lucide.List, "Bullet list"),
		revButton("toggleOrderedList", nil, lucide.ListOrdered, "Numbered list"),
		revButton("toggleTaskList", nil, lucide.ListChecks, "Task list"),
		revButton("toggleBlockquote", nil, lucide.TextQuote, "Quote"),
		revButton("insertTable", richeditor.Attrs{"rows": 3, "cols": 3, "withHeaderRow": true}, lucide.Table, "Insert table"),
		revButton("undo", nil, lucide.Undo2, "Undo"),
		revButton("redo", nil, lucide.Redo2, "Redo"),
		core.View{Style: core.Style{FlexGrow: 1}},
		ui.IconButton{Icon: lucide.PanelLeft, Label: "Toggle file pane", Size: 30,
			Selected: func() bool { return s.settings.Get().ShowFiles },
			OnPress: func() {
				st2 := s.settings.Get()
				st2.ShowFiles = !st2.ShowFiles
				s.settings.Set(st2)
				_ = SaveSettings(s.dir, st2)
			}},
		ui.IconButton{Icon: lucide.ListTree, Label: "Toggle outline", Size: 30,
			Selected: func() bool { return s.settings.Get().ShowOutline },
			OnPress: func() {
				st2 := s.settings.Get()
				st2.ShowOutline = !st2.ShowOutline
				s.settings.Set(st2)
				_ = SaveSettings(s.dir, st2)
			}},
		ui.IconButton{Icon: lucide.CodeXml, Label: "Source mode", Size: 30,
			Selected: func() bool { return s.settings.Get().SourceMode },
			OnPress: func() { s.toggleSourceMode() }},
		ui.IconButton{Icon: lucide.Settings2, Label: "Settings", Size: 30,
			Selected: func() bool { return s.settingsOpen.Get() },
			OnPress: func() { s.settingsOpen.Set(!s.settingsOpen.Get()) }},
	}}
}

func (s *AppState) toggleSourceMode() {
	st := s.settings.Get()
	if s.doc == nil || s.doc.Session == nil {
		return
	}
	if !st.SourceMode {
		// Rich -> source: snapshot the rich Markdown into the source buffer.
		s.doc.sourceText.Set(s.doc.Session.Markdown())
		st.SourceMode = true
	} else {
		// Source -> rich: re-parse the source text into a fresh session,
		// keeping the same file identity and saved marker.
		md := s.doc.sourceText.Get()
		name, path, saved := s.doc.Name, s.doc.Path, s.doc.savedMD.Get()
		s.loadMarkdown(name, path, md)
		s.doc.savedMD.Set(saved)
		s.doc.dirty.Set(md != saved)
		st.SourceMode = false
	}
	s.settings.Set(st)
	_ = SaveSettings(s.dir, st)
}

func (s *AppState) filePane(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width: core.Pt(240), FlexShrink: core.NoShrink,
				Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(),
				Direction: core.Column, Padding: core.All(8), Gap: 6,
			}
		},
		Children: []core.Node{
			core.Text{ContentFunc: func() string {
				if n := s.folderName.Get(); n != "" {
					return n
				}
				return "No folder open"
			}, Style: ui.TypeBody.Merge(core.Style{FontWeight: core.FontWeightSemibold})},
			core.Text{Content: "Open a folder to browse Markdown files.", StyleFunc: ui.Colored(colors.Muted)},
			ui.Button{Text: "Open folder…", Variant: ui.ButtonPrimary, OnPress: s.openFolderDialog},
			ui.Button{Text: "Open file…", Variant: ui.ButtonPrimary, OnPress: s.openFileDialog},
			core.Show{When: func() bool { return len(s.entries.Get()) > 0 }, Then: func(*core.Scope) core.Node {
				return s.folderTree(cx)
			}},
			core.View{Style: core.Style{Height: core.Pt(1), Background: colors.Border(), Margin: core.Symmetric(2, 0)}},
			core.Text{Content: "Recent", Style: ui.TypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold})},
			core.Show{When: func() bool { return len(s.settings.Get().Recent) == 0 }, Then: func(*core.Scope) core.Node {
				return core.Text{Content: "Nothing opened yet.", StyleFunc: ui.Colored(colors.Muted)}
			}},
			core.Each(func() []RecentFile { return s.settings.Get().Recent },
				func(r RecentFile) string { return r.Path },
				func(cx *core.Scope, item func() RecentFile, _ func() int) core.Node {
					return ui.Button{Text: item().Name, Variant: ui.ButtonGhost, OnPress: func() {
						raw, err := os.ReadFile(item().Path)
						if err != nil {
							s.status.Set("Open failed: " + err.Error())
							return
						}
						s.loadMarkdown(item().Name, item().Path, string(raw))
					}}
				}),
		},
	}
}

// folderTree lists the opened folder's Markdown files, indented by
// depth; clicking a file opens it in the editor.
func (s *AppState) folderTree(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	_ = colors
	return core.Scroll{
		Style:     core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
		Children: []core.Node{
			core.Each(func() []FileEntry { return s.entries.Get() },
				func(e FileEntry) string { return e.Path },
				func(cx *core.Scope, item func() FileEntry, _ func() int) core.Node {
					e := item()
					if e.Dir {
						return core.View{
							StyleFunc: func() core.Style {
								return core.Style{
									Padding: core.Symmetric(3, 6),
									Margin:  core.Edges{Left: core.Points(float32(e.Depth) * 12)},
									Direction: core.Row, Gap: 6, AlignItems: core.AlignCenter,
								}
							},
							Children: []core.Node{
								core.Icon{SVGFunc: lucide.Folder, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}},
								core.Text{ContentFunc: func() string { return item().Name },
									Style: ui.TypeBody.Merge(core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold})},
							},
						}
					}
					return core.View{
						Role: core.RoleButton, Label: e.Name,
						StyleFunc: func() core.Style {
							st := core.Style{
								Padding: core.Symmetric(3, 6),
								Margin:  core.Edges{Left: core.Points(float32(e.Depth)*12 + 20)},
								Direction: core.Row, Gap: 6, AlignItems: core.AlignCenter,
							}
							if s.activeEntry.Get() == e.Path {
								st.Background = ui.Alpha(colors.Accent(), 0.15)
							}
							return st
						},
						OnPress: func(core.PressEvent) {
							raw, err := os.ReadFile(filepath.Join(s.folderPath.Get(), filepath.FromSlash(item().Path)))
							if err != nil {
								// Pathless folder (Android/web): read via last picked FS if any.
								s.status.Set("Open failed: " + err.Error())
								return
							}
							s.loadMarkdown(item().Name, filepath.Join(s.folderPath.Get(), filepath.FromSlash(item().Path)), string(raw))
							s.rememberRecent()
						},
						Children: []core.Node{
							core.Icon{SVGFunc: lucide.FileText, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}},
							core.Text{ContentFunc: func() string { return item().Name },
								Style: ui.TypeBody.Merge(core.Style{FontSize: 13})},
						},
					}
				}),
		},
	}
}

func (s *AppState) outlinePane(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	headings := func() []Heading {
		s.rev.Get()
		if s.doc == nil || s.doc.Session == nil || s.doc.Session.State() == nil {
			return nil
		}
		if s.settings.Get().SourceMode {
			return outlineFromMarkdown(s.doc.sourceText.Get())
		}
		return Outline(s.doc.Session.State().Doc)
	}
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width: core.Pt(200), FlexShrink: core.NoShrink,
				Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(),
				Direction: core.Column, Padding: core.All(8), Gap: 4,
			}
		},
		Children: []core.Node{
			core.Text{Content: "Outline", Style: ui.TypeBody.Merge(core.Style{FontWeight: core.FontWeightSemibold})},
			core.Show{When: func() bool { return len(headings()) == 0 }, Then: func(*core.Scope) core.Node {
				return core.Text{Content: "No headings yet.\nUse # Heading to add one.", StyleFunc: ui.Colored(colors.Muted)}
			}},
			core.Scroll{Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.Each(headings, func(h Heading) string { return fmt.Sprintf("%d:%s:%d", h.Level, h.Text, h.Pos) },
						func(cx *core.Scope, item func() Heading, _ func() int) core.Node {
							return core.View{
								Role: core.RoleButton, Label: item().Text,
								StyleFunc: func() core.Style {
									h := item()
									return core.Style{
										Padding: core.Symmetric(3, 6),
										Margin:  core.Edges{Left: core.Points(float32(h.Level-1) * 12)},
									}
								},
								OnPress: func(core.PressEvent) { s.jumpTo(item().Pos) },
								Children: []core.Node{
									core.Text{ContentFunc: func() string { return item().Text },
										Style: ui.TypeBody.Merge(core.Style{FontSize: 13})},
								},
							}
						}),
				}},
		},
	}
}

// outlineFromMarkdown is a lightweight heading scan for source mode.
func outlineFromMarkdown(md string) []Heading {
	var out []Heading
	lineStart := 0
	for i := 0; i <= len(md); i++ {
		if i == len(md) || md[i] == '\n' {
			line := md[lineStart:i]
			trimmed := strings.TrimLeft(line, " ")
			if strings.HasPrefix(trimmed, "#") {
				level := 0
				for level < len(trimmed) && trimmed[level] == '#' {
					level++
				}
				if level >= 1 && level <= 6 && (level == len(trimmed) || trimmed[level] == ' ' || trimmed[level] == '\t') {
					title := strings.TrimSpace(trimmed[level:])
					title = strings.TrimRight(title, "# ")
					if title == "" {
						title = "Untitled"
					}
					out = append(out, Heading{Level: level, Text: title, Pos: lineStart})
				}
			}
			lineStart = i + 1
		}
	}
	return out
}

func (s *AppState) editorPane(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0), MinHeight: core.Pt(0), Direction: core.Column, Background: colors.Background()},
		Children: []core.Node{
			core.Show{When: func() bool { return s.settings.Get().SourceMode }, Then: func(*core.Scope) core.Node {
				return s.sourceEditor(cx)
			}},
			core.Show{When: func() bool { return !s.settings.Get().SourceMode }, Then: func(*core.Scope) core.Node {
				return s.richEditor(cx)
			}},
		},
	}
}

func (s *AppState) richEditor(cx *core.Scope) core.Node {
	if s.doc == nil || s.doc.Session == nil {
		return core.Text{Content: "Loading editor…"}
	}
	fontSize := core.Points(float32(s.settings.Get().FontSize))
	// ui/richeditor carries the look; the app's StylesFunc merges font
	// family/size over it so Settings apply to body text.
	return uirich.View{
		Editor:      s.doc.Session,
		TestID:      "editor",
		Label:       "Markdown editor",
		Placeholder: "Start writing Markdown…",
		AutoFocus:   true,
		Style:       core.Style{FlexGrow: 1, MinHeight: core.Pt(0)},
		StylesFunc: func() richeditor.Styles {
			st := s.settings.Get()
			return richeditor.Styles{
				Content: core.Style{
					FontFamily: st.FontFamily, FontSize: fontSize,
					LineHeight: fontSize * 1.55,
					Padding:    core.Symmetric(24, 40), Gap: 10,
				},
				Nodes: map[string]core.Style{
					"heading[level=1]": {FontFamily: st.FontFamily, FontSize: fontSize * 1.9, LineHeight: fontSize * 2.4},
					"heading[level=2]": {FontFamily: st.FontFamily, FontSize: fontSize * 1.55, LineHeight: fontSize * 2.0},
					"heading[level=3]": {FontFamily: st.FontFamily, FontSize: fontSize * 1.3, LineHeight: fontSize * 1.8},
				},
			}
		},
		BubbleMenuPlacement: core.PlaceTop,
		BubbleMenu: func() core.Node {
			s.rev.Get()
			sel := s.doc.Session.State().Selection
			if _, ok := sel.(*richeditor.TextSelection); !ok || sel.Empty() {
				return nil
			}
			colors := ui.ColorsOf(cx)
			return core.View{StyleFunc: func() core.Style {
				return core.Style{Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(), CornerRadius: 8, Padding: core.All(4), Direction: core.Row, Gap: 2}
			}, Children: []core.Node{
				ui.IconButton{Icon: lucide.Bold, Label: "Bold", Size: 26, OnPress: func() { s.doc.Session.RunNamed("toggleBold", nil) }},
				ui.IconButton{Icon: lucide.Italic, Label: "Italic", Size: 26, OnPress: func() { s.doc.Session.RunNamed("toggleItalic", nil) }},
				ui.IconButton{Icon: lucide.Code, Label: "Code", Size: 26, OnPress: func() { s.doc.Session.RunNamed("toggleCode", nil) }},
				ui.IconButton{Icon: lucide.Link, Label: "Link", Size: 26, OnPress: func() { s.doc.Session.RunNamed("toggleLink", richeditor.Attrs{"href": "https://"}) }},
			}}
		},
	}
}

func (s *AppState) sourceEditor(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	fontSize := core.Points(float32(s.settings.Get().FontSize))
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Background: colors.Surface(), Padding: core.All(16)}
		},
		Children: []core.Node{
			ui.Input{
				Multiline: true,
				Value:     s.doc.sourceText.Get,
				OnChange: func(v string) {
					s.doc.sourceText.Set(v)
					s.doc.dirty.Set(v != s.doc.savedMD.Get())
					s.rev.Update(func(n int) int { return n + 1 })
					if s.settings.Get().AutoSave && s.doc.Path != "" {
						s.saveDoc(false)
					}
				},
				Placeholder: "Raw Markdown source…",
				Style:       core.Style{FontFamily: "Monospace", FontSize: fontSize, LineHeight: fontSize * 1.5, FlexGrow: 1},
				TestID:      "source-editor",
			},
		},
	}
}

func (s *AppState) statusBar(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Background: colors.Surface(), BorderWidth: 1, BorderColor: colors.Border(),
				Padding: core.Symmetric(4, 10), Direction: core.Row, Gap: 16, AlignItems: core.AlignCenter,
			}
		},
		Children: []core.Node{
			core.Text{ContentFunc: func() string {
				if s.doc == nil {
					return "No document"
				}
				mark := ""
				if s.doc.dirty.Get() {
					mark = " ●"
				}
				name := s.doc.Name
				if name == "" {
					name = "Untitled"
				}
				return name + mark
			}, Style: ui.TypeCaption.Merge(core.Style{FontWeight: core.FontWeightSemibold})},
			core.Text{ContentFunc: func() string {
				s.rev.Get()
				md := ""
				if s.doc != nil && s.doc.Session != nil {
					if s.settings.Get().SourceMode {
						md = s.doc.sourceText.Get()
					} else {
						md = s.doc.Session.Markdown()
					}
				}
				w, r := CharCount(md)
				return fmt.Sprintf("%d words · %d chars", w, r)
			}, StyleFunc: ui.Colored(colors.Muted)},
			core.Text{ContentFunc: func() string {
				if s.settings.Get().SourceMode {
					return "Source"
				}
				return "Rich"
			}, StyleFunc: ui.Colored(colors.Muted)},
			core.View{Style: core.Style{FlexGrow: 1}},
			core.Text{ContentFunc: func() string {
				if msg := s.status.Get(); msg != "" {
					return msg
				}
				return version
			}, StyleFunc: ui.Colored(colors.Muted)},
			core.Text{Content: "MarkNSGo " + version, StyleFunc: ui.Colored(colors.Muted)},
		},
	}
}
