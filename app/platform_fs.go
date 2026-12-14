package app

import (
	"io/fs"
	"os"

	"github.com/nsgo-dev/nsgo/core"
)

// FSOrDir returns the fs.FS to read a picked directory through: its own
// FS when the platform gave one (Android, web), else the folder on disk.
func FSOrDir(d core.Directory, path string) fs.FS {
	if d.FS != nil {
		return d.FS
	}
	if d.Path != "" {
		return os.DirFS(d.Path)
	}
	if path != "" {
		return os.DirFS(path)
	}
	return os.DirFS(".")
}
