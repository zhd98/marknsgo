// Command marknsgo is a Typora-style Markdown editor: three panes
// (files | outline | rich edit), built on NSGo's native rich editor.
// Data is portable by default — see app/storage.go.
package main

import (
	"github.com/nsgo-dev/nsgo"

	"marknsgo/app"
)

func main() {
	nsgo.Run(app.Root,
		nsgo.WindowSize(1280, 800),
		nsgo.WindowMaximized(),
	)
}

