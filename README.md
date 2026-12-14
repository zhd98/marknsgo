# MarkNSGo

A Typora-style Markdown editor built on [NSGo](https://nsgo.dev) — Go logic,
native views on every platform. Three panes:

```
┌──────────────┬──────────────┬───────────────────────────────┐
│ Files        │ Outline      │ Edit (rich, WYSIWYG)          │
│ folder tree  │ headings     │ source mode behind the </>   │
│ recent files │ click to jump│ toolbar · bubble menu         │
└──────────────┴──────────────┴───────────────────────────────┘
```

## Platforms

Windows · macOS · Linux · Android · iOS/iPadOS (+ web preview), each in
x86 and ARM variants via GitHub Actions (push a `vX.Y.Z` tag).

## Features

- **Rich editing** on NSGo's ProseMirror-style kernel (`base/richeditor`):
  headings, bold/italic/strike/code, links, images, lists, task lists,
  quotes, code blocks, tables (resize/drag), undo/redo, IME, touch handles.
- **Source mode** (toolbar `</>`): raw Markdown buffer, synced both ways.
- **File pane**: open file / open folder (system pickers), recursive
  Markdown tree, recent files, new/save (Ctrl/Cmd+S semantics via toolbar).
- **Outline pane**: live heading tree from the document; click to jump.
- **Settings**: font family (Serif/Sans/Monospace) and size, theme
  (system follows OS automatically, or force light/dark), auto-save,
  pane visibility. Persisted immediately.
- **Portable by default**: settings, recents and recovery data live in
  `marknsgo-data/` beside the executable when writable (see PORTABLE.txt
  in Releases); falls back to the system config dir otherwise. No
  telemetry, no account, no network permission requested.

## Why NSGo

The editor kernel, layout (Taffy port), text engine and all platform
backends come from NSGo (`github.com/nsgo-dev/nsgo`): AppKit/UIKit,
Android Views via a prebuilt Java runtime, Direct2D/DirectWrite, GTK 4,
and DOM on the web. System APIs are reached through purego/syscall — no
hand-written C, no GTK/Windows toolchains beyond Go + Xcode on macOS.

## Build

```sh
go tool nsgo dev                 # run on this machine (hot reload)
go tool nsgo check               # vet all packages
go tool nsgo build -target macos_arm64
go tool nsgo build -target windows_x64,windows_arm64,linux_x64,linux_arm64
go tool nsgo build -target android_arm64
go tool nsgo build -target ios_simulator   # needs Xcode on macOS
```

`go.mod` pins an NSGo version; bump it (or add a `replace` to a local
checkout) before building. `gofmt` is applied by `nsgo check`.

## Release

Push a tag and Actions builds everything, names artifacts
`marknsgo-<version>-<platform>-<arch>`, and publishes the GitHub Release:

```sh
git tag v0.1.0 && git push origin v0.1.0
```

Version is stamped into the binary (`-X marknsgo/app.version=…`) and
shown in the status bar. Desktop/iOS artifacts are unsigned until you
add signing secrets (Apple Developer ID, Authenticode, Android keystore)
to `.github/workflows/release.yml`.

## Layout

```
main.go              entry: nsgo.Run(app.Root)
app/app.go           three panes, toolbar, status bar, sessions
app/doc.go           document model, outline extraction, welcome doc
app/files.go         folder tree walk (.md filter, depth-first)
app/settings.go      settings popover (font/theme/auto-save)
app/storage.go       portable data dir + settings.json
app/platform_fs.go   Directory FS adapter (disk vs SAF/web)
nsgo.yaml            app identity, file types, build targets
.github/workflows/   release.yml (tag -> 12 builds), check.yml (vet)
```

## License

Apache-2.0 (see NSGo's LICENSE; this app's code follows the same terms).
Icons: Lucide (ISC) via `github.com/nsgo-dev/nsgo/icons/lucide`.
