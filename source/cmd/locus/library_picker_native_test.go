package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-dev/locus/internal/preferences"
)

func TestNativeLibraryPicker(t *testing.T) {
	if os.Getenv("LOCUS_NATIVE_SMOKE") != "1" {
		t.Skip("requires a native desktop session")
	}
	a := &application{cfg: preferences.Default(), cursor: -1, historyIndex: -1}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		a.start(cx, "")
		return a.root(cx)
	}, nsgotest.Size(980, 820))

	app.Find("id:library-picker")
	app.Post(func() { a.toggleSettings() })
	app.Settle()
	app.Find("id:settings-view")
	app.Post(func() {
		a.toggleSettings()
		a.sidebarWidth.Set(280)
		a.sidebarOpen.Set(false)
	})
	app.Settle()
	if a.model.Root != "" || a.settingsOpen {
		t.Error("closing settings changed the empty workspace")
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app.Post(func() { a.openLibrary(root) })
	app.WaitUntil(5*time.Second, func() bool { return !a.model.Loading })
	if a.model.Error != nil {
		t.Error(a.model.Error)
	}
	if a.model.Root != root || a.sidebarOpen.GetUntracked() || a.sidebarWidth.GetUntracked() != 280 {
		t.Error("opening a library lost sidebar presentation")
	}
	app.Find("id:workspace-shell")
}
