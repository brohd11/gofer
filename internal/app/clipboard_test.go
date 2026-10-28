package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brohd11/bubblestack/components"
	"github.com/brohd11/bubblestack/core"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

func stubPathClipboard(t *testing.T, err error) *[]string {
	t.Helper()
	previous := writeClipboard
	t.Cleanup(func() { writeClipboard = previous })
	var writes []string
	writeClipboard = func(text string) error {
		writes = append(writes, text)
		return err
	}
	return &writes
}

func TestCopyPathThroughRouter(t *testing.T) {
	for _, folder := range []bool{false, true} {
		for _, method := range []string{"shortcut", "menu accelerator", "menu enter"} {
			kind := "file"
			if folder {
				kind = "folder"
			}
			t.Run(kind+"/"+method, func(t *testing.T) {
				writes := stubPathClipboard(t, nil)
				root := t.TempDir()
				name := "café notes.txt"
				path := filepath.Join(root, name)
				row := name
				if folder {
					if err := os.Mkdir(path, 0o755); err != nil {
						t.Fatal(err)
					}
					row += "/"
				} else if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				model, browser, sh := newBrowseRouter(t, root)
				status := components.NewStatusLine()
				sh.Chrome = &core.Chrome{Status: status}
				selectRow(t, browser.panel.List(), row)

				key := "c"
				if method != "shortcut" {
					model, _ = model.Update(keyMsg("enter"))
					menu, ok := model.(core.Router).Top().(*components.MenuScreen)
					if !ok {
						t.Fatalf("enter should open an item menu, got %T", model.(core.Router).Top())
					}
					items := menu.Items()
					last := len(items) - 1
					if items[last].Label != "Copy path" || items[last].Key != 'c' {
						t.Fatalf("last menu item should be Copy path with accelerator c, got %+v", items[last])
					}
					if method == "menu enter" {
						menu.Select(last)
						key = "enter"
					}
				}

				var cmd tea.Cmd
				model, cmd = model.Update(keyMsg(key))
				if model.(core.Router).Top() != browser {
					t.Fatal("copy should return to the browser")
				}
				if len(*writes) != 0 {
					t.Fatal("clipboard IO must wait for the async command")
				}
				if cmd == nil {
					t.Fatal("copy should schedule a clipboard write")
				}
				model, _ = model.Update(cmd())
				if len(*writes) != 1 || (*writes)[0] != path {
					t.Fatalf("clipboard writes = %q, want [%q]", *writes, path)
				}
				if !strings.Contains(status.View(), "path copied to clipboard") {
					t.Fatalf("missing success status: %q", status.View())
				}
				selected, ok := browser.panel.Selected()
				if !ok || selected.Path != path || Of(sh).Dir != root {
					t.Fatal("copy must preserve the directory and selected entry")
				}
			})
		}
	}
}

func TestCopyPathFailureReportsStatus(t *testing.T) {
	writes := stubPathClipboard(t, errors.New("clipboard unavailable"))
	root := tree(t)
	model, browser, sh := newBrowseRouter(t, root)
	status := components.NewStatusLine()
	sh.Chrome = &core.Chrome{Status: status}
	selectRow(t, browser.panel.List(), "notes.txt")
	model, cmd := model.Update(keyMsg("c"))
	if cmd == nil {
		t.Fatal("copy should schedule a clipboard write")
	}
	model, _ = model.Update(cmd())
	if len(*writes) != 1 || !strings.Contains(status.View(), "error: copy path: clipboard unavailable") {
		t.Fatalf("failed write should report its error: writes=%q status=%q", *writes, status.View())
	}
	if strings.Contains(status.View(), "path copied") || model.(core.Router).Top() != browser {
		t.Fatal("a failed copy should leave the browser open without claiming success")
	}
}

func TestCopyPathKeyWhileFiltering(t *testing.T) {
	writes := stubPathClipboard(t, nil)
	model, browser, _ := newBrowseRouter(t, tree(t))
	browser.panel.List().SetFilterState(list.Filtering)
	model, _ = model.Update(keyMsg("c"))
	if got := browser.panel.List().FilterValue(); got != "c" {
		t.Fatalf("c should be entered in the filter, got %q", got)
	}
	if len(*writes) != 0 || model.(core.Router).Top() != browser {
		t.Fatal("typing into the filter must not copy or navigate")
	}
}

func TestCopyParentPath(t *testing.T) {
	writes := stubPathClipboard(t, nil)
	root := tree(t)
	model, browser, sh := newBrowseRouter(t, root)
	selectRow(t, browser.panel.List(), "..")
	_, cmd := model.Update(keyMsg("c"))
	if cmd == nil {
		t.Fatal("c on .. should schedule a clipboard write")
	}
	cmd()
	if len(*writes) != 1 || (*writes)[0] != filepath.Dir(root) || Of(sh).Dir != root {
		t.Fatalf("c on .. should copy its parent without navigating, writes=%q dir=%q", *writes, Of(sh).Dir)
	}
}

func TestCopyPathWithoutSelection(t *testing.T) {
	s, sh := newBrowse(t, tree(t), false)
	s.panel.List().SetItems(nil)
	_, act := s.Update(sh, keyMsg("c"))
	if act.Msg != nil || act.Cmd != nil {
		t.Fatal("copy without a selected entry should do nothing")
	}
}

func TestCopySymlinkPath(t *testing.T) {
	writes := stubPathClipboard(t, nil)
	root := tree(t)
	path := filepath.Join(root, "link.txt")
	if err := os.Symlink(filepath.Join(root, "notes.txt"), path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	model, browser, _ := newBrowseRouter(t, root)
	selectRow(t, browser.panel.List(), "link.txt")
	_, cmd := model.Update(keyMsg("c"))
	if cmd == nil {
		t.Fatal("copy should schedule a clipboard write")
	}
	cmd()
	if len(*writes) != 1 || (*writes)[0] != path {
		t.Fatalf("copy should retain the symlink path, got %q", *writes)
	}
}
