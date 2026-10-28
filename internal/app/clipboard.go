package app

import (
	"fmt"

	"github.com/atotto/clipboard"
	"github.com/brohd11/bubblestack/components"
	"github.com/brohd11/bubblestack/core"

	tea "charm.land/bubbletea/v2"
)

// Keep clipboard IO replaceable in tests so they never touch the system clipboard.
var writeClipboard = clipboard.WriteAll

// copyPath writes off the UI thread: platform clipboard backends may launch a process.
func copyPath(path string) core.Action {
	return core.Async(func() tea.Msg {
		if err := writeClipboard(path); err != nil {
			return core.StatusErr(fmt.Errorf("copy path: %w", err)).Msg
		}
		return core.SetStatus("path copied to clipboard").Msg
	})
}

func copyPathMenuItem(e components.FileEntry) components.MenuItem {
	return components.MenuItem{
		Label: "Copy path",
		Key:   'c',
		Pick: func(*core.Shared) core.Action {
			return core.Seq(core.Pop(), copyPath(e.Path))
		},
	}
}
